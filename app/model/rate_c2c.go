package model

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"time"

	"github.com/spf13/cast"
	"github.com/tidwall/gjson"
)

// ============================ C2C 汇率源 ============================
//
// 从欧意(OKX)、币安(Binance)、火币(HTX) 的 C2C 市场抓取 USDT/CNY 报价，
// 按“信誉商家”筛选后，取后台配置的第 N 档价格，作为系统汇率来源。
//
// 后台可配置项（bep_conf 表）：
//   rate_c2c_enabled_exchanges : 启用的交易所，逗号分隔，如 "okx,binance,htx"
//   rate_c2c_pay_enabled       : 启用的支付方式，逗号分隔，如 "wechat,alipay,bank"
//   rate_c2c_rank_<ex>_<pay>   : 某交易所某支付方式取第几档，从 1 开始
//   rate_c2c_min_finish_rate   : 信誉商家最低完成率（0~1），如 0.95
//   rate_c2c_min_orders        : 信誉商家最低成交笔数，如 100
//   rate_c2c_combine           : 多源汇总方式：min / max / avg / first
//   rate_c2c_exchange          : combine=first 时指定优先交易所

// PayMethod 支付方式
type PayMethod string

const (
	PayWechat PayMethod = "wechat" // 微信
	PayAlipay PayMethod = "alipay" // 支付宝
	PayBank   PayMethod = "bank"   // 银行卡
)

// Exchange 交易所
type Exchange string

const (
	ExOKX     Exchange = "okx"
	ExBinance Exchange = "binance"
	ExHTX     Exchange = "htx"
)

var AllExchanges = []Exchange{ExOKX, ExBinance, ExHTX}
var AllPayMethods = []PayMethod{PayWechat, PayAlipay, PayBank}

// ExchangeName 交易所显示名
func (e Exchange) Name() string {
	switch e {
	case ExOKX:
		return "欧意 OKX"
	case ExBinance:
		return "币安 Binance"
	case ExHTX:
		return "火币 HTX"
	}

	return string(e)
}

// PayMethodName 支付方式显示名
func (p PayMethod) Name() string {
	switch p {
	case PayWechat:
		return "微信"
	case PayAlipay:
		return "支付宝"
	case PayBank:
		return "银行卡"
	}

	return string(p)
}

// C2CQuote C2C 单条报价
type C2CQuote struct {
	Exchange   Exchange  `json:"exchange"`
	PayMethod  PayMethod `json:"pay_method"`
	Price      float64   `json:"price"`
	Merchant   string    `json:"merchant"`
	FinishRate float64   `json:"finish_rate"`
	OrderCount int64     `json:"order_count"`
	MinAmount  float64   `json:"min_amount"`
	MaxAmount  float64   `json:"max_amount"`
	Rank       int       `json:"rank"`
}

// C2CResult 某交易所某支付方式的抓取结果
type C2CResult struct {
	Exchange  Exchange   `json:"exchange"`
	PayMethod PayMethod  `json:"pay_method"`
	Ok        bool       `json:"ok"`
	Error     string     `json:"error"`
	Total     int        `json:"total"`
	Filtered  int        `json:"filtered"`
	Quotes    []C2CQuote `json:"quotes"`
	Price     float64    `json:"price"` // 按档位取到的价
	RankUsed  int        `json:"rank_used"`
}

// 使用默认 Transport，保留正常的 TLS 证书校验，避免中间人篡改 C2C 报价。
var c2cHTTPClient = &http.Client{Timeout: 15 * time.Second}

var c2cUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36"

// ---------- 配置读取 ----------

// c2cEnabledExchanges 已启用的交易所
func c2cEnabledExchanges() []Exchange {
	raw := strings.TrimSpace(GetK(RateC2CEnabledExchanges))
	if raw == "" {

		return []Exchange{ExOKX, ExBinance}
	}

	var out []Exchange
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(strings.ToLower(s))
		for _, e := range AllExchanges {
			if string(e) == s {
				out = append(out, e)
			}
		}
	}

	return out
}

// c2cEnabledPays 已启用的支付方式
func c2cEnabledPays() []PayMethod {
	raw := strings.TrimSpace(GetK(RateC2CPayEnabled))
	if raw == "" {

		return []PayMethod{PayAlipay}
	}

	var out []PayMethod
	for _, s := range strings.Split(raw, ",") {
		s = strings.TrimSpace(strings.ToLower(s))
		for _, p := range AllPayMethods {
			if string(p) == s {
				out = append(out, p)
			}
		}
	}

	return out
}

// C2CRankKey 某交易所某支付方式的档位配置键
func C2CRankKey(ex Exchange, pay PayMethod) ConfKey {
	return ConfKey(fmt.Sprintf("rate_c2c_rank_%s_%s", ex, pay))
}

// c2cRank ex+pay 组合取第几档，未配置默认 1
func c2cRank(ex Exchange, pay PayMethod) int {
	n := cast.ToInt(GetK(C2CRankKey(ex, pay)))
	if n < 1 {
		n = 1
	}

	return n
}

func c2cMinFinishRate() float64 {
	v := cast.ToFloat64(GetK(RateC2CMinFinishRate))
	if v <= 0 {
		v = 0.90
	}
	if v > 1 {
		v = v / 100
	}

	return v
}

func c2cMinOrders() int64 {
	return cast.ToInt64(GetK(RateC2CMinOrders))
}

// ---------- 各交易所抓取 ----------

// fetchOKX 欧意 C2C
// side=sell 取商家卖 USDT 的挂单价（用户买入价）
func fetchOKX(pay PayMethod) ([]C2CQuote, error) {
	pm := "aliPay"
	switch pay {
	case PayWechat:
		pm = "wxPay"
	case PayBank:
		pm = "bank"
	}

	url := fmt.Sprintf("https://www.okx.com/v3/c2c/tradingOrders/books"+
		"?t=%d&quoteCurrency=cny&baseCurrency=usdt&side=sell&paymentMethod=%s"+
		"&userType=all&showTrade=false&showFollow=false&showAlreadyTraded=false&isAbleFilter=false",
		time.Now().UnixMilli(), pm)

	body, err := c2cGet(url)
	if err != nil {

		return nil, err
	}

	var out []C2CQuote
	for _, it := range gjson.GetBytes(body, "data.sell").Array() {
		q := C2CQuote{
			Exchange:   ExOKX,
			PayMethod:  pay,
			Price:      cast.ToFloat64(it.Get("price").String()),
			Merchant:   it.Get("nickName").String(),
			FinishRate: cast.ToFloat64(it.Get("completedRate").String()),
			OrderCount: cast.ToInt64(it.Get("completedOrderQuantity").String()),
			MinAmount:  cast.ToFloat64(it.Get("quoteMinAmountPerOrder").String()),
			MaxAmount:  cast.ToFloat64(it.Get("availableAmount").String()),
		}
		if q.Price <= 0 {

			continue
		}
		out = append(out, q)
	}

	if len(out) == 0 {

		return nil, errors.New("OKX 无数据")
	}

	return out, nil
}

// fetchBinance 币安 C2C
func fetchBinance(pay PayMethod) ([]C2CQuote, error) {
	var payTypes []string
	switch pay {
	case PayWechat:
		payTypes = []string{"WECHAT"}
	case PayAlipay:
		payTypes = []string{"ALIPAY"}
	case PayBank:
		payTypes = []string{"BANK"}
	}

	reqBody := map[string]any{
		"page":          1,
		"rows":          50,
		"payTypes":      payTypes,
		"countries":     []string{},
		"publisherType": nil,
		"asset":         "USDT",
		"fiat":          "CNY",
		"tradeType":     "SELL",
	}
	jb, _ := json.Marshal(reqBody)

	body, err := c2cPost("https://p2p.binance.com/bapi/c2c/v2/friendly/c2c/adv/search", jb)
	if err != nil {

		return nil, err
	}

	var out []C2CQuote
	for _, it := range gjson.GetBytes(body, "data").Array() {
		adv := it.Get("adv")
		advs := it.Get("advertiser")
		q := C2CQuote{
			Exchange:   ExBinance,
			PayMethod:  pay,
			Price:      cast.ToFloat64(adv.Get("price").String()),
			Merchant:   advs.Get("nickName").String(),
			FinishRate: cast.ToFloat64(advs.Get("monthFinishRate").String()),
			OrderCount: cast.ToInt64(advs.Get("monthOrderCount").Int()),
			MinAmount:  cast.ToFloat64(adv.Get("minSingleTransAmount").String()),
			MaxAmount:  cast.ToFloat64(adv.Get("maxSingleTransAmount").String()),
		}
		if q.Price <= 0 {

			continue
		}
		out = append(out, q)
	}

	if len(out) == 0 {

		return nil, errors.New("Binance 无数据")
	}

	return out, nil
}

// fetchHTX 火币 C2C
// payMethod: 0=全部 1=银行卡 2=微信 3=支付宝
func fetchHTX(pay PayMethod) ([]C2CQuote, error) {
	pm := 0
	switch pay {
	case PayWechat:
		pm = 2
	case PayAlipay:
		pm = 3
	case PayBank:
		pm = 1
	}

	url := fmt.Sprintf("https://www.htx.com/-/x/otc/v1/data/trade-market"+
		"?coinId=2&currency=1&tradeType=sell&currPage=1&payMethod=%d"+
		"&acceptOrder=0&country=&blockType=general&online=1&range=0&amount=", pm)

	body, err := c2cGet(url)
	if err != nil {

		return nil, err
	}

	if cast.ToInt(gjson.GetBytes(body, "code").Int()) != 200 {

		return nil, fmt.Errorf("HTX 返回异常: %s", gjson.GetBytes(body, "message").String())
	}

	var out []C2CQuote
	for _, it := range gjson.GetBytes(body, "data").Array() {
		q := C2CQuote{
			Exchange:   ExHTX,
			PayMethod:  pay,
			Price:      cast.ToFloat64(it.Get("price").String()),
			Merchant:   it.Get("merchantName").String(),
			FinishRate: cast.ToFloat64(it.Get("merchantAuthInfo.merchantLevel").String()) / 100,
			OrderCount: cast.ToInt64(it.Get("tradeCount").String()),
			MinAmount:  cast.ToFloat64(it.Get("minTradeLimit").String()),
			MaxAmount:  cast.ToFloat64(it.Get("maxTradeLimit").String()),
		}
		if q.Price <= 0 {

			continue
		}
		out = append(out, q)
	}

	if len(out) == 0 {

		return nil, errors.New("HTX 无数据（可能被风控）")
	}

	return out, nil
}

// fetchByExchange 按交易所分发
func fetchByExchange(ex Exchange, pay PayMethod) ([]C2CQuote, error) {
	switch ex {
	case ExOKX:
		return fetchOKX(pay)
	case ExBinance:
		return fetchBinance(pay)
	case ExHTX:
		return fetchHTX(pay)
	}

	return nil, fmt.Errorf("不支持的交易所: %s", ex)
}

// ---------- 抓取 + 筛选 + 档位 ----------

// FetchC2C 抓取单个组合，返回筛选排序后的结果
func FetchC2C(ex Exchange, pay PayMethod) C2CResult {
	res := C2CResult{Exchange: ex, PayMethod: pay}

	quotes, err := fetchByExchange(ex, pay)
	if err != nil {
		res.Error = err.Error()

		return res
	}

	res.Ok = true
	res.Total = len(quotes)

	minRate := c2cMinFinishRate()
	minOrders := c2cMinOrders()

	filtered := make([]C2CQuote, 0, len(quotes))
	for _, q := range quotes {
		if q.FinishRate < minRate {

			continue
		}
		if minOrders > 0 && q.OrderCount < minOrders {

			continue
		}
		filtered = append(filtered, q)
	}

	// 若筛选后为空，则放宽（保留全部，仅按价格排序）
	if len(filtered) == 0 {
		filtered = quotes
	}

	// 按价格升序排序（低价优先）
	sort.SliceStable(filtered, func(i, j int) bool {
		return filtered[i].Price < filtered[j].Price
	})

	for i := range filtered {
		filtered[i].Rank = i + 1
	}

	res.Filtered = len(filtered)
	res.Quotes = filtered

	rank := c2cRank(ex, pay)
	res.RankUsed = rank
	if rank > len(filtered) {
		rank = len(filtered)
	}
	if rank > 0 && len(filtered) > 0 {
		res.Price = filtered[rank-1].Price
	}

	return res
}

// FetchC2CAll 抓取全部启用的组合
func FetchC2CAll() []C2CResult {
	var out []C2CResult
	exs := c2cEnabledExchanges()
	pays := c2cEnabledPays()

	for _, ex := range exs {
		for _, pay := range pays {
			out = append(out, FetchC2C(ex, pay))
		}
	}

	return out
}

// CombineC2CPrice 多源汇总，返回价格与来源说明
func CombineC2CPrice(results []C2CResult) (float64, string) {
	var valid []C2CResult
	for _, r := range results {
		if r.Ok && r.Price > 0 {
			valid = append(valid, r)
		}
	}
	if len(valid) == 0 {

		return 0, ""
	}

	mode := strings.ToLower(strings.TrimSpace(GetK(RateC2CCombine)))
	if mode == "" {
		mode = "min"
	}

	switch mode {
	case "max":
		best := valid[0]
		for _, r := range valid {
			if r.Price > best.Price {
				best = r
			}
		}

		return best.Price, fmt.Sprintf("%s/%s", best.Exchange, best.PayMethod)
	case "avg":
		var sum float64
		for _, r := range valid {
			sum += r.Price
		}

		return sum / float64(len(valid)), "avg"
	case "first":
		want := strings.ToLower(strings.TrimSpace(GetK(RateC2CExchange)))
		for _, r := range valid {
			if strings.ToLower(string(r.Exchange)) == want {

				return r.Price, fmt.Sprintf("%s/%s", r.Exchange, r.PayMethod)
			}
		}

		return valid[0].Price, fmt.Sprintf("%s/%s", valid[0].Exchange, valid[0].PayMethod)
	default: // min
		best := valid[0]
		for _, r := range valid {
			if r.Price < best.Price {
				best = r
			}
		}

		return best.Price, fmt.Sprintf("%s/%s", best.Exchange, best.PayMethod)
	}
}

// SyncC2CRate 抓取 C2C 汇率并写入 bep_rate 表
// 写入后 GetOrderRate 会自动使用该汇率
func SyncC2CRate() (float64, string, error) {
	results := FetchC2CAll()
	price, src := CombineC2CPrice(results)
	if price <= 0 {

		return 0, "", errors.New("所有 C2C 数据源均无有效报价")
	}

	row := Rate{
		Rate:    cast.ToString(price),
		Fiat:    string(CNY),
		Crypto:  string(USDT),
		RawRate: price,
	}

	if err := Db.Create(&row).Error; err != nil {

		return 0, "", err
	}

	return price, src, nil
}

// ---------- HTTP 辅助 ----------

func c2cGet(url string) ([]byte, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {

		return nil, err
	}
	req.Header.Set("User-Agent", c2cUA)
	req.Header.Set("Accept", "application/json, text/plain, */*")
	req.Header.Set("Accept-Language", "zh-CN,zh;q=0.9")

	return c2cDo(req)
}

func c2cPost(url string, body []byte) ([]byte, error) {
	req, err := http.NewRequest("POST", url, strings.NewReader(string(body)))
	if err != nil {

		return nil, err
	}
	req.Header.Set("User-Agent", c2cUA)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	return c2cDo(req)
}

func c2cDo(req *http.Request) ([]byte, error) {
	resp, err := c2cHTTPClient.Do(req)
	if err != nil {

		return nil, err
	}
	defer resp.Body.Close()

	b, err := io.ReadAll(resp.Body)
	if err != nil {

		return nil, err
	}

	if resp.StatusCode != http.StatusOK {

		return nil, fmt.Errorf("HTTP %d", resp.StatusCode)
	}

	return b, nil
}
