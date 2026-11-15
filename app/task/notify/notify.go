package notify

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/shopspring/decimal"
	"github.com/spf13/cast"
	"github.com/v03413/bepusdt/app"
	"github.com/v03413/bepusdt/app/log"
	"github.com/v03413/bepusdt/app/model"
	"github.com/v03413/bepusdt/app/notifier"
	"github.com/v03413/bepusdt/app/service"
	"github.com/v03413/bepusdt/app/utils"

	"github.com/v03413/go-cache"
	"gorm.io/gorm"
)

type EpNotify struct {
	TradeId            string  `json:"trade_id"`             //  本地订单号
	OrderId            string  `json:"order_id"`             //  客户交易id
	Amount             float64 `json:"amount"`               //  订单金额 CNY
	ActualAmount       string  `json:"actual_amount"`        //  USDT 交易数额
	Token              string  `json:"token"`                //  收款钱包地址
	BlockTransactionId string  `json:"block_transaction_id"` // 区块id
	Signature          string  `json:"signature"`            // 签名
	Status             int     `json:"status"`               //  1：等待支付，2：支付成功，3：订单超时
}

func Handle(order model.Order) error {
	if order.Status != model.OrderStatusSuccess {

		return errors.New("订单未支付 无法回调")
	}

	var ctx, cancel = context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	var err error
	if order.ApiType == model.OrderApiTypeHeimaopay {
		err = heimaopay(ctx, order)
	} else if order.ApiType == model.OrderApiTypeEpay {
		err = epay(ctx, order)
	} else {
		err = epusdt(ctx, order)
	}

	if err != nil {
		return err
	}

	log.Info("订单回调成功：", order.TradeId)

	return nil
}

func epay(ctx context.Context, order model.Order) error {
	var client = utils.NewSafeHTTPClient(time.Second * 5)
	if err := utils.ValidateOutboundURL(order.NotifyUrl); err != nil {
		markNotifyFail(order, "回调地址校验失败："+err.Error())

		return err
	}

	var notifyUrl = fmt.Sprintf("%s?%s", order.NotifyUrl, order.BuildNotifyParams())

	postReq, err2 := http.NewRequestWithContext(ctx, "GET", notifyUrl, nil)
	if err2 != nil {
		return err2
	}

	resp, err := client.Do(postReq)
	if err != nil {
		return err
	}

	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		markNotifyFail(order, fmt.Sprintf("resp.StatusCode != 200"))

		return fmt.Errorf("商户系统返回状态码错误：%d（必须是200）", resp.StatusCode)
	}

	all, err := io.ReadAll(resp.Body)
	if err != nil {
		markNotifyFail(order, fmt.Sprintf("io.ReadAll(resp.Body) Error: %v", err))

		return err
	}

	var bodyStr = strings.ToLower(strings.TrimSpace(string(all)))

	// 判断是否包含 success 或 ok
	if !strings.Contains(bodyStr, "success") && !strings.Contains(bodyStr, "ok") {
		markNotifyFail(order, "商户系统必须响应 success 或 ok 才会认定回调成功")

		return fmt.Errorf("商户系统必须响应 success 或 ok 才会认定回调成功，实际响应：%s", string(all))
	}

	if err = order.SetNotifyState(model.OrderNotifyStateSucc); err != nil {
		return err
	}

	return nil
}

// heimaopay 按《商户后台及对接操作手册》回调商户：
// POST JSON {mchNo, payOrderId, mchOrderNo, amount, orderState, sign}，商户响应 SUCCESS（区分大小写）视为送达成功。
func heimaopay(ctx context.Context, order model.Order) error {
	merchant, err := model.GetMerchantByID(order.MerchantId)
	if err != nil {
		markNotifyFail(order, "回调商户信息获取失败："+err.Error())
		return err
	}

	money, err := decimal.NewFromString(order.Money)
	if err != nil {
		markNotifyFail(order, "订单金额解析失败："+err.Error())
		return err
	}

	body := map[string]any{
		"mchNo":      merchant.MchNo,
		"payOrderId": order.TradeId,
		"mchOrderNo": order.OrderId,
		"amount":     money.Mul(decimal.NewFromInt(100)).IntPart(), // 单位：分，与下单时的 amount 一致
		"orderState": order.Status,
	}
	body["sign"] = service.JeepaySign(body, merchant.ApiKey)

	jsonBody, err := json.Marshal(body)
	if err != nil {
		markNotifyFail(order, err.Error())
		return err
	}

	var client = utils.NewSafeHTTPClient(time.Second * 5)
	if err := utils.ValidateOutboundURL(order.NotifyUrl); err != nil {
		markNotifyFail(order, "回调地址校验失败："+err.Error())

		return err
	}

	postReq, err := http.NewRequestWithContext(ctx, "POST", order.NotifyUrl, bytes.NewReader(jsonBody))
	if err != nil {
		markNotifyFail(order, err.Error())
		return err
	}
	postReq.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(postReq)
	if err != nil {
		markNotifyFail(order, err.Error())
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		markNotifyFail(order, fmt.Sprintf("商户系统返回状态码错误：%d（必须是200）", resp.StatusCode))
		return fmt.Errorf("商户系统返回状态码错误：%d（必须是200）", resp.StatusCode)
	}

	all, err := io.ReadAll(resp.Body)
	if err != nil {
		markNotifyFail(order, err.Error())
		return err
	}
	if strings.TrimSpace(string(all)) != "SUCCESS" {
		markNotifyFail(order, "商户系统必须响应 SUCCESS，实际响应："+string(all))
		return fmt.Errorf("商户系统必须响应 SUCCESS，实际响应：%s", string(all))
	}

	return order.SetNotifyState(model.OrderNotifyStateSucc)
}

func epusdt(ctx context.Context, order model.Order) error {
	var data = make(map[string]interface{})
	var body = EpNotify{
		TradeId:            order.TradeId,
		OrderId:            order.OrderId,
		Amount:             cast.ToFloat64(order.Money),
		ActualAmount:       order.Amount,
		Token:              order.Address,
		BlockTransactionId: order.RefHash,
		Status:             order.Status,
	}
	var jsonBody, err = json.Marshal(body)
	if err != nil {
		return err
	}

	if err = json.Unmarshal(jsonBody, &data); err != nil {
		return err
	}

	// 签名
	body.Signature = utils.EpusdtSign(data, model.AuthToken())

	// 再次序列化
	jsonBody, err = json.Marshal(body)
	var client = utils.NewSafeHTTPClient(time.Second * 5)
	if err = utils.ValidateOutboundURL(order.NotifyUrl); err != nil {
		markNotifyFail(order, "回调地址校验失败："+err.Error())

		return err
	}

	var postReq, err2 = http.NewRequestWithContext(ctx, "POST", order.NotifyUrl, strings.NewReader(string(jsonBody)))
	if err2 != nil {
		markNotifyFail(order, err2.Error())

		return err2
	}

	postReq.Header.Set("Content-Type", "application/json")
	postReq.Header.Set("User-Agent", "BEpusdt/"+app.Version)
	resp, err := client.Do(postReq)
	if err != nil {
		markNotifyFail(order, err.Error())

		return err
	}

	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		markNotifyFail(order, fmt.Sprintf("商户系统返回状态码错误：%d（必须是200）", resp.StatusCode))

		return fmt.Errorf("商户系统返回状态码错误：%d（必须是200）", resp.StatusCode)
	}

	if err = order.SetNotifyState(model.OrderNotifyStateSucc); err != nil {

		return err
	}

	return nil
}

func Bepusdt(o model.Order) {
	if o.ApiType != model.OrderApiTypeEpusdt && o.ApiType != model.OrderApiTypeEpusdtOrder {

		return
	}

	var authToken = model.AuthToken()
	var client = utils.NewSafeHTTPClient(time.Second * 5)
	go func() {
		// 兜底 panic：回调协程不允许拖垮进程（本包被 task 依赖，不能引用 task.safeGo，内联实现）
		defer func() {
			if r := recover(); r != nil {
				log.Warn("notify BEpusdt panic recovered:", r, "\n", string(debug.Stack()))
			}
		}()

		if err := deliverBepusdtStatusUpdate(model.Db, client, authToken, o); err != nil {
			log.Warn("notify BEpusdt Error:", err.Error())
		}
	}()
}

func deliverBepusdtStatusUpdate(db *gorm.DB, client *http.Client, authToken string, o model.Order) error {
	if client == nil {
		client = &http.Client{Timeout: time.Second * 5}
	}

	var current model.Order
	tx := db.Where("trade_id = ? and status = ?", o.TradeId, o.Status).Limit(1).Find(&current)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return nil
	}

	var key = fmt.Sprintf("bepusdt_notify_%d_%s", current.Status, current.TradeId)
	if _, ok := cache.Get(key); ok {
		return nil
	}

	cache.Set(key, true, time.Minute)

	var data = make(map[string]interface{})
	var body = EpNotify{
		TradeId:            current.TradeId,
		OrderId:            current.OrderId,
		Amount:             cast.ToFloat64(current.Money),
		ActualAmount:       current.Amount,
		Token:              current.Address,
		BlockTransactionId: current.RefHash,
		Status:             current.Status,
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	if err = json.Unmarshal(jsonBody, &data); err != nil {
		return err
	}

	body.Signature = utils.EpusdtSign(data, authToken)

	jsonBody, _ = json.Marshal(body)
	if err := utils.ValidateOutboundURL(current.NotifyUrl); err != nil {
		return fmt.Errorf("回调地址校验失败：%v", err)
	}

	req, err := http.NewRequest("POST", current.NotifyUrl, strings.NewReader(string(jsonBody)))
	if err != nil {
		return err
	}

	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		return fmt.Errorf("resp.StatusCode != 200")
	}

	all, _ := io.ReadAll(resp.Body)
	log.Info(fmt.Sprintf("订单回调成功[%d]：%s %s", current.Status, current.TradeId, string(all)))

	return nil
}

func markNotifyFail(o model.Order, reason string) {
	log.Warn(fmt.Sprintf("订单回调失败(%v)：%s %v", o.TradeId, reason, o.SetNotifyState(model.OrderNotifyStateFail)))

	notifier.NotifyFail(o, reason)
}
