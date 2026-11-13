package conf

import (
	"fmt"
	"sync"
	"time"
)

const maxRecords = 1000

type stat struct {
	mu      sync.RWMutex
	records []bool
	index   int // 当前位置
	total   int // 已记录总数
	succ    int // 成功记录数
}

type info struct {
	Block string `json:"block"`
	Succ  string `json:"succ"`
	Time  int64  `json:"time"`
}

var (
	data sync.Map // map[string]*stat
	last sync.Map
)

func getStat(net string) *stat {
	val, _ := data.LoadOrStore(net, &stat{
		records: make([]bool, maxRecords),
	})
	return val.(*stat)
}

func RecordSuccess(net, block string) {
	s := getStat(net)
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.total >= maxRecords && !s.records[s.index] {
		s.succ++
	} else if s.total < maxRecords {
		s.succ++
	}

	s.records[s.index] = true
	s.index = (s.index + 1) % maxRecords
	if s.total < maxRecords {
		s.total++
	}

	// 计数更新完毕后再在同一把锁内写 last：
	// 既保证 last 是本次更新后的快照，也避免与其他并发 Record 交错导致统计错配。
	last.Store(net, info{Block: block, Succ: successRateLocked(s), Time: time.Now().Unix()})
}

func RecordFailure(net string) {
	s := getStat(net)
	s.mu.Lock()
	defer s.mu.Unlock()

	if s.total >= maxRecords && s.records[s.index] {
		s.succ--
	}

	s.records[s.index] = false
	s.index = (s.index + 1) % maxRecords
	if s.total < maxRecords {
		s.total++
	}

	// 失败同样刷新 last，否则故障在监控面板上完全隐身（Succ/Time 会停留在上一次成功）
	last.Store(net, info{Block: "failure", Succ: successRateLocked(s), Time: time.Now().Unix()})
}

// successRateLocked 必须在持有 s.mu（读锁或写锁）时调用，
// 不能在写锁内调用 GetSuccessRate，否则 RWMutex 会自锁死。
func successRateLocked(s *stat) string {
	if s.total == 0 {

		return "100.00%"
	}

	return fmt.Sprintf("%.2f%%", float64(s.succ)/float64(s.total)*100)
}

func GetStats() map[string]info {
	var m = make(map[string]info)
	last.Range(func(k, v interface{}) bool {
		m[k.(string)] = v.(info)

		return true
	})

	return m
}

func GetSuccessRate(net string) string {
	s := getStat(net)
	s.mu.RLock()
	defer s.mu.RUnlock()

	return successRateLocked(s)
}
