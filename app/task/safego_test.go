package task

import (
	"testing"
	"time"
)

// C-H4：后台协程 panic 必须被 safeGo 兜住，不允许拖垮整个测试进程（即生产进程）
func TestSafeGoRecoversPanic(t *testing.T) {
	initTaskTestEnv(t, nil)

	done := make(chan struct{})
	safeGo(func() {
		defer close(done)
		panic("safeGo test panic")
	})

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("safeGo goroutine never ran")
	}

	// 走到这里说明 panic 已被恢复，进程存活
	time.Sleep(50 * time.Millisecond)
}
