package model

import (
	"errors"
	"fmt"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

func newStateTestDB(t *testing.T) *gorm.DB {
	t.Helper()

	dbPath := filepath.Join(t.TempDir(), "order-state-test.db")
	db, err := gorm.Open(sqlite.Open(dbPath+"?_pragma=busy_timeout(1000)"), &gorm.Config{})
	if err != nil {
		t.Fatalf("open test db: %v", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		t.Fatalf("get sql db: %v", err)
	}
	sqlDB.SetMaxOpenConns(1)
	sqlDB.SetMaxIdleConns(1)

	if err = db.AutoMigrate(&Order{}); err != nil {
		t.Fatalf("auto migrate order: %v", err)
	}

	orig := Db
	Db = db
	t.Cleanup(func() {
		Db = orig
		// Windows 下必须先关库，否则 TempDir 清理时文件被占用导致测试失败
		_ = sqlDB.Close()
	})

	return db
}

var stateTestSeq int64

func newStateOrder(t *testing.T, mutate func(*Order)) Order {
	t.Helper()

	stateTestSeq++
	now := time.Now()
	at := Datetime(now)
	o := Order{
		OrderId:     fmt.Sprintf("merchant-order-%d", stateTestSeq),
		TradeId:     fmt.Sprintf("trade-order-%d", stateTestSeq),
		TradeType:   UsdtTrc20,
		Fiat:        "CNY",
		Crypto:      "USDT",
		Rate:        "7.00",
		Amount:      "1.00",
		Money:       "7.00",
		Address:     "TTestAddress1234567890",
		Status:      OrderStatusWaiting,
		ApiType:     OrderApiTypeEpusdt,
		ExpiredAt:   now.Add(10 * time.Minute),
		ConfirmedAt: &now,
		AutoTimeAt:  AutoTimeAt{CreatedAt: &at, UpdatedAt: &at},
	}
	if mutate != nil {
		mutate(&o)
	}
	if err := Db.Create(&o).Error; err != nil {
		t.Fatalf("seed order: %v", err)
	}

	return o
}

func getStateOrderRow(t *testing.T, id int64) Order {
	t.Helper()

	var o Order
	if err := Db.Where("id = ?", id).First(&o).Error; err != nil {
		t.Fatalf("get order: %v", err)
	}

	return o
}

func mustConflict(t *testing.T, name string, err error) {
	t.Helper()

	if !errors.Is(err, ErrOrderStatusConflict) {
		t.Fatalf("%s = %v, want ErrOrderStatusConflict", name, err)
	}
}

// 正常链路：Waiting -> Confirming -> Success，且终态不可再推进
func TestOrderStateTransitionHappyPath(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, nil)

	at := time.Now()
	if err := o.MarkConfirming(100, "FROM1", "HASH1", at, decimal.NewFromFloat(1)); err != nil {
		t.Fatalf("MarkConfirming: %v", err)
	}
	if o.Status != OrderStatusConfirming || o.RefHash != "HASH1" {
		t.Fatalf("in-memory order not synced: status %d ref %s", o.Status, o.RefHash)
	}

	row := getStateOrderRow(t, o.ID)
	if row.Status != OrderStatusConfirming || row.RefHash != "HASH1" ||
		row.FromAddress != "FROM1" || row.RefBlockNum != 100 || row.ConfirmedAt.Unix() != at.Unix() {
		t.Fatalf("db row mismatch: %+v", row)
	}

	if err := o.SetSuccess(); err != nil {
		t.Fatalf("SetSuccess: %v", err)
	}
	if getStateOrderRow(t, o.ID).Status != OrderStatusSuccess {
		t.Fatalf("want success")
	}

	// 成功是终态：重复确认必须被拒绝（防重复回调商户的数据库层保障）
	mustConflict(t, "second SetSuccess", o.SetSuccess())
	mustConflict(t, "SetFailed on success", o.SetFailed())
	mustConflict(t, "SetExpired on success", o.SetExpired())
	mustConflict(t, "SetCanceled on success", o.SetCanceled())
}

// C-H6 核心：一笔订单只能绑定一次交易，第二笔（不同或相同哈希）都不得覆盖任何字段
func TestMarkConfirmingBindsOnlyOnce(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, nil)

	if err := o.MarkConfirming(100, "FROM1", "HASH1", time.Now(), decimal.NewFromFloat(1)); err != nil {
		t.Fatalf("first MarkConfirming: %v", err)
	}

	// 另一笔转账尝试绑定同一订单
	mustConflict(t, "second MarkConfirming", o.MarkConfirming(200, "FROM2", "HASH2", time.Now(), decimal.NewFromFloat(9)))
	// 同一笔交易重复出现（回溯重扫重放）同样被拒绝，走 ref_hash 查重路径
	mustConflict(t, "duplicate MarkConfirming", o.MarkConfirming(100, "FROM1", "HASH1", time.Now(), decimal.NewFromFloat(1)))

	row := getStateOrderRow(t, o.ID)
	if row.RefHash != "HASH1" || row.FromAddress != "FROM1" || row.RefBlockNum != 100 || row.Status != OrderStatusConfirming {
		t.Fatalf("order was rebound: %s %s %d %d", row.RefHash, row.FromAddress, row.RefBlockNum, row.Status)
	}
	if row.Amount != "1.00" || row.Money != "7.00" {
		t.Fatalf("amount/money overwritten: %s %s", row.Amount, row.Money)
	}

	if !IsRefHashBound("HASH1") {
		t.Fatal("IsRefHashBound(HASH1) = false, want true")
	}
	if IsRefHashBound("HASH2") {
		t.Fatal("IsRefHashBound(HASH2) = true, want false")
	}
}

// 独占地址订单：金额仅在首次绑定时按实付重算，二次绑定不得改写
func TestMarkConfirmingLockedAddressComputesMoneyOnce(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, func(o *Order) {
		o.AddressLocked = true
		o.Amount = "0.00"
		o.Money = "0.00"
	})

	if err := o.MarkConfirming(100, "FROM1", "HASH1", time.Now(), decimal.NewFromFloat(2)); err != nil {
		t.Fatalf("MarkConfirming: %v", err)
	}

	row := getStateOrderRow(t, o.ID)
	if got, _ := decimal.NewFromString(row.Amount); !got.Equal(decimal.NewFromInt(2)) {
		t.Fatalf("locked amount = %s, want 2", row.Amount)
	}
	if got, _ := decimal.NewFromString(row.Money); !got.Equal(decimal.NewFromInt(14)) {
		t.Fatalf("locked money = %s, want 14", row.Money)
	}

	mustConflict(t, "second MarkConfirming", o.MarkConfirming(200, "FROM2", "HASH2", time.Now(), decimal.NewFromFloat(99)))

	row = getStateOrderRow(t, o.ID)
	if got, _ := decimal.NewFromString(row.Amount); !got.Equal(decimal.NewFromInt(2)) {
		t.Fatalf("locked amount changed on rebind: %s", row.Amount)
	}
	if got, _ := decimal.NewFromString(row.Money); !got.Equal(decimal.NewFromInt(14)) {
		t.Fatalf("locked money changed on rebind: %s", row.Money)
	}
	if row.RefHash != "HASH1" {
		t.Fatalf("locked order ref_hash rebound: %s", row.RefHash)
	}
}

// 选项 A：过期订单仍可被有效期内的付款补记账；但绑定后不可再过期/取消（C-H3 竞态方向一）
func TestExpiredOrderBindableButNotExpirableAfterBind(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, nil)

	// 超时任务先赢：Waiting -> Expired
	if err := o.SetExpired(); err != nil {
		t.Fatalf("SetExpired: %v", err)
	}

	// 有效期内的付款晚到：Expired 仍可绑定
	if err := o.MarkConfirming(100, "FROM1", "HASH1", time.Now(), decimal.NewFromFloat(1)); err != nil {
		t.Fatalf("MarkConfirming on expired order: %v", err)
	}

	// 已绑定后，过期/取消都必须失败，不得覆盖资金字段
	mustConflict(t, "SetExpired after bind", o.SetExpired())
	mustConflict(t, "SetCanceled after bind", o.SetCanceled())

	row := getStateOrderRow(t, o.ID)
	if row.Status != OrderStatusConfirming || row.RefHash != "HASH1" {
		t.Fatalf("bound order changed: status %d ref %s", row.Status, row.RefHash)
	}
}

// C-H3 竞态方向二：先绑定后过期 —— 过期必须失败，Confirming 的资金字段原样保留
func TestConfirmingOrderCannotExpire(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, nil)

	if err := o.MarkConfirming(100, "FROM1", "HASH1", time.Now(), decimal.NewFromFloat(1)); err != nil {
		t.Fatalf("MarkConfirming: %v", err)
	}

	mustConflict(t, "SetExpired on confirming", o.SetExpired())

	row := getStateOrderRow(t, o.ID)
	if row.Status != OrderStatusConfirming || row.RefHash != "HASH1" || row.ConfirmedAt == nil {
		t.Fatalf("confirming order damaged: %+v", row)
	}
}

// SetFailed/SetSuccess 只能从 Confirming 出发
func TestSetFailedAndSetSuccessRequireConfirming(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, nil)

	mustConflict(t, "SetFailed on waiting", o.SetFailed())
	mustConflict(t, "SetSuccess on waiting", o.SetSuccess())

	if err := o.MarkConfirming(1, "FROM", "HASH", time.Now(), decimal.NewFromFloat(1)); err != nil {
		t.Fatalf("MarkConfirming: %v", err)
	}
	if err := o.SetFailed(); err != nil {
		t.Fatalf("SetFailed on confirming: %v", err)
	}
	mustConflict(t, "SetSuccess on failed", o.SetSuccess())
}

// SetCanceled 只能从 Waiting 出发
func TestSetCanceledOnlyFromWaiting(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, nil)

	if err := o.SetCanceled(); err != nil {
		t.Fatalf("SetCanceled: %v", err)
	}

	o2 := newStateOrder(t, nil)
	if err := o2.MarkConfirming(1, "FROM", "HASH", time.Now(), decimal.NewFromFloat(1)); err != nil {
		t.Fatalf("MarkConfirming: %v", err)
	}
	mustConflict(t, "SetCanceled on confirming", o2.SetCanceled())
}

// SetNotifyState 只更新回调两列，绝不允许把内存里的旧状态写回数据库（旧整行 Save 的丢更新点）
func TestSetNotifyStateDoesNotOverwriteStatus(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, nil) // 内存副本停留在 Waiting

	// 模拟并发：另一个流程已把订单推进到 Confirming
	if err := Db.Model(&Order{}).Where("id = ?", o.ID).Update("status", OrderStatusConfirming).Error; err != nil {
		t.Fatalf("simulate concurrent update: %v", err)
	}

	// 用过期的内存对象记录回调结果
	if err := o.SetNotifyState(OrderNotifyStateSucc); err != nil {
		t.Fatalf("SetNotifyState: %v", err)
	}

	row := getStateOrderRow(t, o.ID)
	if row.Status != OrderStatusConfirming {
		t.Fatalf("status reverted to %d, want confirming", row.Status)
	}
	if row.NotifyNum != 1 || row.NotifyState != OrderNotifyStateSucc {
		t.Fatalf("notify_num/notify_state = %d/%d, want 1/1", row.NotifyNum, row.NotifyState)
	}
}

// 并发绑定：20 个协程抢绑同一订单，恰好一个成功，其余全部冲突，无真实数据库错误
func TestConcurrentBindExactlyOneWins(t *testing.T) {
	newStateTestDB(t)
	o := newStateOrder(t, nil)

	const n = 20
	var wg sync.WaitGroup
	errs := make([]error, n)
	for i := 0; i < n; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			c := o
			errs[i] = c.MarkConfirming(i+1, fmt.Sprintf("FROM%d", i), fmt.Sprintf("HASH%d", i), time.Now(), decimal.NewFromFloat(1))
		}(i)
	}
	wg.Wait()

	var bound int
	for _, err := range errs {
		switch {
		case err == nil:
			bound++
		case errors.Is(err, ErrOrderStatusConflict):
		default:
			t.Fatalf("unexpected error: %v", err)
		}
	}
	if bound != 1 {
		t.Fatalf("bound %d times, want exactly 1", bound)
	}

	row := getStateOrderRow(t, o.ID)
	if row.Status != OrderStatusConfirming || row.RefHash == "" {
		t.Fatalf("row after race: status %d ref %s", row.Status, row.RefHash)
	}
}
