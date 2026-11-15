package service

import (
	"bytes"
	"crypto/md5"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/v03413/bepusdt/app/model"
)

func JeepaySign(params map[string]any, key string) string {
	keys := make([]string, 0, len(params))
	for k, v := range params {
		if k == "sign" || isEmptySignValue(v) {
			continue
		}
		keys = append(keys, k)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, k := range keys {
		parts = append(parts, k+"="+signValueString(params[k]))
	}
	raw := strings.Join(parts, "&") + "&key=" + key
	sum := md5.Sum([]byte(raw))
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func VerifyJeepaySign(params map[string]any, sign, key string) bool {
	if strings.TrimSpace(sign) == "" || key == "" {
		return false
	}
	expected := JeepaySign(params, key)
	return subtle.ConstantTimeCompare([]byte(expected), []byte(strings.ToUpper(strings.TrimSpace(sign)))) == 1
}

func isEmptySignValue(v any) bool {
	switch x := v.(type) {
	case nil:
		return true
	case string:
		return x == ""
	case json.Number:
		f, err := strconv.ParseFloat(x.String(), 64)
		return err == nil && f == 0
	case float64:
		return x == 0
	case float32:
		return x == 0
	case int:
		return x == 0
	case int64:
		return x == 0
	default:
		return false
	}
}

func signValueString(v any) string {
	switch x := v.(type) {
	case json.Number:
		return x.String()
	case string:
		return x
	case bool:
		return strconv.FormatBool(x)
	case float64:
		return strconv.FormatFloat(x, 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", v)
	}
}

func DecodeSignedRequest(raw []byte, out any) (map[string]any, error) {
	params := make(map[string]any)
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	if err := dec.Decode(&params); err != nil {
		return nil, errors.New("JSON fail")
	}
	if err := json.Unmarshal(raw, out); err != nil {
		return nil, errors.New("params fail")
	}
	return params, nil
}

func ValidateSafeURL(rawURL string) error {
	if rawURL == "" {
		return nil
	}
	u, err := url.Parse(rawURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") {
		return errors.New("回调地址格式错误")
	}
	ip := net.ParseIP(u.Hostname())
	if ip != nil && (ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast()) {
		return errors.New("禁止内网地址")
	}
	return nil
}

type UnifiedOrderReq struct {
	MchNo      string `json:"mchNo"`
	MchOrderNo string `json:"mchOrderNo"`
	ProductId  string `json:"productId"`
	Amount     int64  `json:"amount"`
	NotifyUrl  string `json:"notifyUrl"`
	ReturnUrl  string `json:"returnUrl"`
	ClientIp   string `json:"clientIp"`
	ReqTime    int64  `json:"reqTime"`
	Sign       string `json:"sign"`
}

type UnifiedOrderResp struct {
	PayOrderId  string `json:"payOrderId"`
	MchOrderNo  string `json:"mchOrderNo"`
	OrderState  int    `json:"orderState"`
	PayDataType string `json:"payDataType"`
	PayData     string `json:"payData"`
}

func UnifiedOrder(params map[string]any, req UnifiedOrderReq, host string) (UnifiedOrderResp, error) {
	var out UnifiedOrderResp

	if strings.TrimSpace(req.MchOrderNo) == "" {
		return out, errors.New("商户订单号不能为空")
	}
	if req.Amount <= 0 {
		return out, errors.New("金额必须大于 0")
	}
	// reqTime 时效校验（未传则跳过），防止签名请求被重放
	if req.ReqTime > 0 {
		diff := time.Now().Unix() - req.ReqTime
		if diff < -300 || diff > 300 {
			return out, errors.New("请求已过期或时间偏差过大")
		}
	}

	merchant, err := model.GetEnabledMerchantByMchNo(req.MchNo)
	if err != nil {
		return out, err
	}

	if !VerifyJeepaySign(params, req.Sign, merchant.ApiKey) {
		return out, errors.New("签名错误")
	}

	notifyUrl := strings.TrimSpace(req.NotifyUrl)
	if notifyUrl == "" {
		notifyUrl = merchant.NotifyUrl
	}
	if err := ValidateSafeURL(notifyUrl); err != nil {
		return out, err
	}

	// 调用系统真实的入库方法，纯U直连固定 USDT-TRC20
	order, err := model.StartBuildOrder(model.OrderParams{
		MerchantId:  merchant.ID,
		OrderId:     req.MchOrderNo,
		Money:       decimal.NewFromInt(req.Amount).Div(decimal.NewFromInt(100)),
		Fiat:        model.CNY,
		TradeType:   model.UsdtTrc20,             // 缺失会导致"不支持的交易类型"
		NotifyUrl:   notifyUrl,
		RedirectUrl: req.ReturnUrl,
		ApiType:     model.OrderApiTypeHeimaopay, // 走 heimaopay 专用回调，报文与手册一致
		Name:        strings.TrimSpace(req.ProductId),
		Timeout:     900,
		ClientIp:    req.ClientIp,
	})
	if err != nil {
		return out, fmt.Errorf("创建订单失败: %v", err)
	}

	out.PayOrderId = order.TradeId
	out.MchOrderNo = req.MchOrderNo
	out.OrderState = 1
	out.PayDataType = "payUrl"
	out.PayData = model.CheckoutUrl(host, order.TradeId) // 完整收银台 URL，与手册承诺一致

	return out, nil
}

type QueryOrderReq struct {
	MchNo      string `json:"mchNo"`
	PayOrderId string `json:"payOrderId"`
	MchOrderNo string `json:"mchOrderNo"`
	Sign       string `json:"sign"`
}

func QueryUpstreamOrder(params map[string]any, req QueryOrderReq) (json.RawMessage, error) {
	merchant, err := model.GetEnabledMerchantByMchNo(req.MchNo)
	if err != nil {
		return nil, err
	}

	if !VerifyJeepaySign(params, req.Sign, merchant.ApiKey) {
		return nil, errors.New("签名错误")
	}

	var order model.Order
	if payOrderId := strings.TrimSpace(req.PayOrderId); payOrderId != "" {
		if err := model.Db.Where("trade_id = ?", payOrderId).Limit(1).Find(&order).Error; err != nil {
			return nil, errors.New("订单不存在")
		}
	} else if mchOrderNo := strings.TrimSpace(req.MchOrderNo); mchOrderNo != "" {
		if err := model.Db.Where("order_id = ? AND merchant_id = ?", mchOrderNo, merchant.ID).
			Order("id desc").Limit(1).Find(&order).Error; err != nil {
			return nil, errors.New("订单不存在")
		}
	} else {
		return nil, errors.New("payOrderId 与 mchOrderNo 至少填一个")
	}

	// 订单归属隔离：不允许查询其他商户的订单
	if order.ID == 0 || order.MerchantId != merchant.ID {
		return nil, errors.New("订单不存在")
	}

	orderState := 3 // 3: 失败/关闭/过期
	switch order.Status {
	case model.OrderStatusWaiting, model.OrderStatusConfirming:
		orderState = 1
	case model.OrderStatusSuccess:
		orderState = 2
	}

	return json.Marshal(map[string]any{
		"payOrderId": order.TradeId,
		"mchOrderNo": order.OrderId,
		"orderState": orderState,
	})
}
