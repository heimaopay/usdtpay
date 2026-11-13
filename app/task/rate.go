package task

import (
	"context"
	"fmt"
	"time"

	"github.com/spf13/cast"
	"github.com/v03413/bepusdt/app/log"
	"github.com/v03413/bepusdt/app/model"
)

func init() {
	var rate = Rate{}

	Register(Task{Duration: time.Hour, Callback: rate.Clear})
	// 每 5 秒检查一次 rate_sync_interval，到点后由 model.SyncRate 按后台 rate_source
	// 决定只同步 CoinGecko，还是在 CoinGecko 之后追加 C2C（OKX/币安/HTX）汇率。
	// 两个源共用同一个同步闸门，避免 C2C 频繁写入 bep_rate 把 CoinGecko 的同步一直挡掉。
	Register(Task{Duration: time.Second * 5, Callback: rate.Sync})
}

type Rate struct {
}

func (Rate) Sync(ctx context.Context) {
	var lastAt model.Rate
	model.Db.Model(&lastAt).Order("id desc").Limit(1).Find(&lastAt)
	var interval = cast.ToInt64(model.GetC(model.RateSyncInterval))
	if lastAt.ID != 0 && time.Now().Unix()-lastAt.CreatedAt.Time().Unix() < interval {

		return
	}

	ok, err := model.SyncRate()
	if err == nil {

		return
	}
	if ok {
		log.Warn(fmt.Sprintf("同步汇率部分失败: %s", err.Error()))

		return
	}

	log.Warn(fmt.Sprintf("同步汇率失败: %s", err.Error()))
}

func (Rate) Clear(ctx context.Context) {
	days := cast.ToInt(model.GetC(model.RateSyncHistoryDays))
	if days <= 0 {
		days = 1
	}

	createdAt := time.Now().AddDate(0, 0, -days)
	model.Db.Where("created_at < ?", createdAt).Delete(&model.Rate{})
}
