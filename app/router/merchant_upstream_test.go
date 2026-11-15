package router

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/v03413/bepusdt/app/conf"
	applog "github.com/v03413/bepusdt/app/log"
	"github.com/v03413/bepusdt/app/model"
	"github.com/v03413/go-cache"
)

// TestMerchantUpstreamCRUD 走完整 HTTP 链路验证商户/上游通道的新增、查询、修改、删除，
// 同时证明数据库模型与迁移可用。
func TestMerchantUpstreamCRUD(t *testing.T) {
	if err := applog.Init(filepath.Join(t.TempDir(), "logs")); err != nil {
		t.Fatalf("init log: %v", err)
	}
	t.Cleanup(applog.Close)

	if err := model.Init(filepath.Join(t.TempDir(), "crud.db"), ""); err != nil {
		t.Fatalf("init db: %v", err)
	}
	t.Cleanup(func() {
		if db, err := model.Db.DB(); err == nil {
			_ = db.Close()
		}
	})

	const token = "TEST_ADMIN_TOKEN"
	cache.Set(conf.AdminTokenK, token, time.Hour)
	t.Cleanup(func() { cache.Delete(conf.AdminTokenK) })

	engine := Handler()

	// 通过安全入口解锁会话
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, model.GetC(model.AdminSecure), nil))
	rawCookie := w.Header().Get("Set-Cookie")
	if rawCookie == "" {
		t.Fatal("安全入口未下发会话 cookie")
	}
	cookie := strings.Split(rawCookie, ";")[0]

	post := func(path, body string) map[string]any {
		t.Helper()
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Authorization", token)
		req.Header.Set("Cookie", cookie)
		rw := httptest.NewRecorder()
		engine.ServeHTTP(rw, req)

		var out map[string]any
		if err := json.Unmarshal(rw.Body.Bytes(), &out); err != nil {
			t.Fatalf("%s 响应不是 JSON: %v / %s", path, err, rw.Body.String())
		}
		if rw.Code != http.StatusOK || out["code"] != float64(200) {
			t.Fatalf("%s 失败: http=%d body=%s", path, rw.Code, rw.Body.String())
		}
		return out
	}

	post("/api/upstream/add", `{"code":"it-up","name":"集成测试通道","provider":"asiapay","api_url":"https://example.com/pay","query_url":"https://example.com/query","mch_no":"U1001","api_key":"up-secret","status":1}`)
	upstreams := post("/api/upstream/list", `{"page":1,"size":10,"sort":"desc"}`)
	upRows, _ := upstreams["data"].([]any)
	if len(upRows) != 1 {
		t.Fatalf("上游通道列表应有 1 条，实际 %d", len(upRows))
	}
	upID := int(upRows[0].(map[string]any)["id"].(float64))

	// ApiKey 强度策略：≥32 位字母数字（弱密钥会被 400 拒绝）
	post("/api/merchant/add", `{"mch_no":"it-mch","name":"集成测试商户","api_key":"6f1c2a4b8e9d0f3a5c7b1d2e4f6a8b0c2d4e6f8a1b3c5d7e9f0a2b4c6d8e0f2","notify_url":"https://example.com/notify","status":1,"upstream_id":`+strconv.Itoa(upID)+`}`)
	merchants := post("/api/merchant/list", `{"page":1,"size":10,"sort":"desc"}`)
	mRows, _ := merchants["data"].([]any)
	if len(mRows) != 1 {
		t.Fatalf("商户列表应有 1 条，实际 %d", len(mRows))
	}
	mchRow := mRows[0].(map[string]any)
	mchID := int(mchRow["id"].(float64))
	if mchRow["api_key"] != nil || mchRow["has_key"] != true {
		t.Fatalf("商户密钥不应回显，且 has_key 应为 true: %v", mchRow)
	}

	opts := post("/api/merchant/options", `{}`)
	if oRows, _ := opts["data"].([]any); len(oRows) != 1 {
		t.Fatalf("商户表单的上游下拉应有 1 项，实际 %d", len(oRows))
	}

	post("/api/merchant/mod", `{"id":`+strconv.Itoa(mchID)+`,"name":"集成测试商户(改)","status":0}`)
	post("/api/upstream/mod", `{"id":`+strconv.Itoa(upID)+`,"name":"集成测试通道(改)"}`)

	post("/api/merchant/del", `{"id":`+strconv.Itoa(mchID)+`}`)
	post("/api/upstream/del", `{"id":`+strconv.Itoa(upID)+`}`)

	// Result 的 total 字段带 omitempty，0 时不会出现在 JSON 里，统一按 data 长度判断。
	assertEmpty := func(path, name string) {
		t.Helper()
		left := post(path, `{"page":1,"size":10,"sort":"desc"}`)
		rows, _ := left["data"].([]any)
		if len(rows) != 0 || (left["total"] != nil && left["total"] != float64(0)) {
			t.Fatalf("删除后%s应为空: %v", name, left)
		}
	}
	assertEmpty("/api/merchant/list", "商户")
	assertEmpty("/api/upstream/list", "上游通道")
}
