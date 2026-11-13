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

func UnifiedOrder(params map[string]any, req UnifiedOrderReq) (UnifiedOrderResp, error) {
	var out UnifiedOrderResp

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

	// 【核心修复】调用系统真实的入库方法
	order, err := model.StartBuildOrder(model.OrderParams{
		MerchantId:  merchant.ID,
		OrderId:     req.MchOrderNo,
		Money:       decimal.NewFromInt(req.Amount).Div(decimal.NewFromInt(100)),
		Fiat:        model.CNY,
		NotifyUrl:   notifyUrl,
		RedirectUrl: req.ReturnUrl,
		ApiType:     "epusdt",
		Name:        "充值",
		Timeout:     900,
	})
	if err != nil {
		return out, fmt.Errorf("创建订单失败: %v", err)
	}

	out.PayOrderId = order.TradeId
	out.MchOrderNo = req.MchOrderNo
	out.OrderState = 1
	out.PayDataType = "payUrl"
	out.PayData = fmt.Sprintf("/pay/checkout/%s", order.TradeId)

	return out, nil
}

type QueryOrderReq struct {
	MchNo      string `json:"mchNo"`
	PayOrderId string `json:"payOrderId"`
	MchOrderNo string `json:"mchOrderNo"`
	Sign       string `json:"sign"`
}

func QueryUpstreamOrder(params map[string]any, req QueryOrderReq) (json.RawMessage, error) {
	return nil, errors.New("纯 U 模式无需外部查单")
}
