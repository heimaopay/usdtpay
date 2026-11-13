package router

import (
	"io/fs"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	applog "github.com/v03413/bepusdt/app/log"
	"github.com/v03413/bepusdt/app/model"
	"github.com/v03413/bepusdt/static"
)

// TestHandlerSmoke 启动真实 Gin 引擎：既验证路由注册没有冲突，也验证后台入口、
// /secure/* 兜底、内嵌静态资源和商户/上游接口的存在性。
func TestHandlerSmoke(t *testing.T) {
	if err := applog.Init(filepath.Join(t.TempDir(), "logs")); err != nil {
		t.Fatalf("init log: %v", err)
	}
	t.Cleanup(applog.Close)

	if err := model.Init(filepath.Join(t.TempDir(), "router-smoke.db"), ""); err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() {
		if db, err := model.Db.DB(); err == nil {
			_ = db.Close()
		}
	})

	engine := Handler()

	// 后台 SPA 兜底
	for _, p := range []string{"/secure", "/secure/", "/secure/home"} {
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "id=\"app\"") {
			t.Fatalf("%s 未返回后台入口: code=%d", p, w.Code)
		}
	}

	// 内嵌静态资源可访问（从 secure.html 中实际引用的 js 取一个）
	entries, err := fs.ReadDir(static.Secure, "secure/assets/js")
	if err != nil || len(entries) == 0 {
		t.Fatalf("内嵌 js 目录为空: %v", err)
	}
	asset := "/secure/assets/js/" + entries[0].Name()
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, asset, nil))
	if w.Code != http.StatusOK {
		t.Fatalf("%s 静态资源 404: code=%d", asset, w.Code)
	}

	// 商户 / 上游接口已注册且受安全入口保护（未解锁时返回 403 而不是 404）
	for _, p := range []string{
		"/api/merchant/list", "/api/merchant/add", "/api/merchant/mod", "/api/merchant/del", "/api/merchant/options",
		"/api/upstream/list", "/api/upstream/add", "/api/upstream/mod", "/api/upstream/del",
	} {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, p, strings.NewReader(`{}`))
		req.Header.Set("Content-Type", "application/json")
		engine.ServeHTTP(w, req)
		if w.Code != http.StatusForbidden {
			t.Fatalf("%s 期望 403（已注册但需安全入口），实际 %d", p, w.Code)
		}
	}
}
