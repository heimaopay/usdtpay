package task

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/shopspring/decimal"
	"github.com/v03413/bepusdt/app/model"
)

// C-H6 修复点：扫块任务重复处理同一笔确认交易时，第二次必须在数据库层被挡下，
// 不得对商户发起第二次成功回调
func TestMarkFinalConfirmedDoesNotNotifyTwice(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	initTaskTestEnv(t, nil)

	order := createTestOrder(t, model.Order{
		OrderId:   "merchant-order-1",
		TradeId:   "trade-order-1",
		TradeType: model.UsdtTrc20,
		Rate:      "7.00",
		Amount:    "1.00",
		Money:     "7.00",
		Address:   "TTestAddress1234567890",
		Status:    model.OrderStatusConfirming,
		ApiType:   model.OrderApiTypeEpusdt,
		NotifyUrl: srv.URL,
		RefHash:   "HASH1",
		ExpiredAt: time.Now().Add(10 * time.Minute),
	}, time.Now().Add(-time.Minute))

	// 第一次确认成功，回调一次
	markFinalConfirmed(order)
	waitOrderNotified(t, order.TradeId)

	got := getTestOrder(t, order.TradeId)
	if got.Status != model.OrderStatusSuccess {
		t.Fatalf("status = %d, want success", got.Status)
	}
	if got.NotifyNum != 1 {
		t.Fatalf("notify_num = %d, want 1", got.NotifyNum)
	}

	// 扫块重复处理同一笔交易：状态冲突，不得再次回调
	markFinalConfirmed(got)
	time.Sleep(800 * time.Millisecond)

	got = getTestOrder(t, order.TradeId)
	if got.Status != model.OrderStatusSuccess {
		t.Fatalf("status after duplicate confirm = %d, want success", got.Status)
	}
	if got.NotifyNum != 1 {
		t.Fatalf("notify_num after duplicate confirm = %d, want 1", got.NotifyNum)
	}
}

// 过期任务与链上确认并发推进：订单绑定交易后，过期标记必须失败且不触发过期回调
func TestExpireWaitingOrdersSkipsBoundOrder(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("ok"))
	}))
	defer srv.Close()

	initTaskTestEnv(t, nil)

	// 订单已过期但刚好绑定了交易
	order := createTestOrder(t, model.Order{
		OrderId:   "merchant-order-2",
		TradeId:   "trade-order-2",
		TradeType: model.UsdtTrc20,
		Rate:      "7.00",
		Amount:    "1.00",
		Money:     "7.00",
		Address:   "TTestAddress1234567890",
		Status:    model.OrderStatusWaiting,
		ApiType:   model.OrderApiTypeEpusdt,
		NotifyUrl: srv.URL,
		ExpiredAt: time.Now().Add(-time.Second),
	}, time.Now().Add(-30*time.Minute))

	if err := order.MarkConfirming(100, "FROM1", "HASH1", time.Now().Add(-time.Second), decimal.Zero); err != nil {
		t.Fatalf("MarkConfirming: %v", err)
	}

	expireWaitingOrders()

	got := getTestOrder(t, order.TradeId)
	if got.Status != model.OrderStatusConfirming {
		t.Fatalf("status = %d, want confirming (must not expire a bound order)", got.Status)
	}
	if got.NotifyNum != 0 {
		t.Fatalf("notify_num = %d, want 0 (no expired callback for bound order)", got.NotifyNum)
	}
}
