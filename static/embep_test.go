package static

import (
	"io/fs"
	"strings"
	"testing"
)

// TestSecureEmbedded 保证后台入口与静态资源确实被打进二进制，避免上线后出现后台 404。
func TestSecureEmbedded(t *testing.T) {
	data, err := fs.ReadFile(Secure, "secure/secure.html")
	if err != nil {
		t.Fatalf("secure.html 未被嵌入: %v", err)
	}
	if !strings.Contains(string(data), "<div id=\"app\">") {
		t.Fatal("secure.html 内容异常，缺少 #app 挂载点")
	}

	for _, dir := range []string{"secure/assets", "secure/assets/js", "secure/assets/css"} {
		entries, err := fs.ReadDir(Secure, dir)
		if err != nil {
			t.Fatalf("%s 未被嵌入: %v", dir, err)
		}
		if len(entries) == 0 {
			t.Fatalf("%s 为空，前端产物可能未同步", dir)
		}
	}
}

func TestPaymentEmbedded(t *testing.T) {
	if _, err := fs.ReadFile(Payment, "payment/views/installed.html"); err != nil {
		t.Fatalf("安装页未被嵌入: %v", err)
	}
	if _, err := fs.ReadFile(Payment, "payment/views/usdc.trc20.html"); err != nil {
		t.Fatalf("支付页未被嵌入: %v", err)
	}
}

func TestCheckoutEmbedded(t *testing.T) {
	if _, err := fs.ReadFile(Checkout, "checkout/official/views/checkout.html"); err != nil {
		t.Fatalf("官方收银台模板未被嵌入: %v", err)
	}
	if _, err := fs.ReadFile(Checkout, "checkout/official/checkout.json"); err != nil {
		t.Fatalf("官方收银台配置未被嵌入: %v", err)
	}
}
