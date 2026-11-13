package router

import (
	"html/template"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/static"
)

// TestSecureRouteFallback 覆盖后台 SPA 的兜底路由，避免 /secure/* 重新出现 404。
func TestSecureRouteFallback(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	tmpl := template.New("default")
	template.Must(tmpl.New("secure.html").Parse("<html>ADMIN_SHELL</html>"))
	r.SetHTMLTemplate(tmpl)
	r.NoRoute(noRoute())

	for _, p := range []string{"/secure", "/secure/", "/secure/home", "/secure/order/detail"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "ADMIN_SHELL") {
			t.Fatalf("%s 未回落到 secure.html: code=%d body=%q", p, w.Code, w.Body.String())
		}
	}

	for _, p := range []string{"/secure/assets/missing.js", "/some/unknown/path"} {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, p, nil))
		if w.Code != http.StatusNotFound {
			t.Fatalf("%s 应返回 404，实际 %d", p, w.Code)
		}
	}
}

// TestOfficialCheckoutTemplate 保证极简蓝收银台模板可被 html/template 正常解析，
// 且安全模块的关键交互节点齐全。
func TestOfficialCheckoutTemplate(t *testing.T) {
	data, err := fs.ReadFile(static.Checkout, "checkout/official/views/checkout.html")
	if err != nil {
		t.Fatalf("读取官方收银台模板失败: %v", err)
	}

	tmpl := template.New("default")
	if !registerTemplatesFromFS(tmpl, static.Checkout, "checkout/official", "official") {
		t.Fatal("官方收银台模板注册失败")
	}
	if tmpl.Lookup("official/checkout.html") == nil {
		t.Fatal("official/checkout.html 未注册")
	}

	html := string(data)
	for _, want := range []string{
		"id=\"merchantNameQ\"",
		"id=\"timerDisplayQ\"",
		"id=\"addressShowBtn\"",
		"id=\"copyAddressBtn\"",
		"id=\"qrcode\"",
		"id=\"uploadQrPlaceholder\"",
		"id=\"addrCheckToggle\"",
		"id=\"confirmAddrText\"",
		"id=\"addrCheckOk\"",
		"id=\"supportMainBtn\"",
		"在复制转账之前，请务必点击下方【地址确认】按钮核对地址。如有不一致，请立即停止转账！",
		"客服绝不会索要私钥、助记词或要求您转账。",
	} {
		if !strings.Contains(html, want) {
			t.Errorf("官方收银台模板缺少 %q", want)
		}
	}
}
