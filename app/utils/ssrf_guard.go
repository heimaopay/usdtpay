package utils

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"strings"
	"syscall"
	"time"
)

// ssrf_guard.go 统一的服务端出站请求防护：
// 1. ValidateOutboundURL：URL 格式 + scheme 白名单 + 目标 IP 内网/保留段校验（域名做 DNS 解析后逐 IP 校验）
// 2. NewSafeHTTPClient：建连阶段(DialContext Control)对真实连接 IP 再次校验，防 DNS rebinding / 十进制 IP 变体
//
// 适用范围：商户回调(notify_url)、后台可控的 RPC 端点与汇率源等一切"服务端主动外呼"的 URL。

var errOutboundForbidden = errors.New("目标地址不允许服务端访问（内网/保留地址）")

// outboundGuardEnabled 出站防护总开关：默认开启。
// 仅允许单元测试关闭（httptest 监听 127.0.0.1 属预期内网目标），生产代码不得调用。
var outboundGuardEnabled = true

// SetOutboundGuardEnabled 仅供测试代码关闭出站防护
func SetOutboundGuardEnabled(v bool) {
	outboundGuardEnabled = v
}

// NewSafeHTTPClient 返回带出站 IP 校验的 http.Client：每次建连都会对解析后的目标 IP 做二次校验，
// 因此即使 DNS 解析结果在“校验后、建连前”被篡改（DNS rebinding），也无法连入内网。
func NewSafeHTTPClient(timeout time.Duration) *http.Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}

	var dialer = &net.Dialer{
		Timeout:   5 * time.Second,
		KeepAlive: 30 * time.Second,
		Control: func(_, address string, _ syscall.RawConn) error {
			if !outboundGuardEnabled {
				return nil
			}

			host, _, err := net.SplitHostPort(address)
			if err != nil {
				return err
			}

			ip := net.ParseIP(host)
			if ip == nil {
				return fmt.Errorf("出站目标地址解析异常：%s", host)
			}

			if isForbiddenOutboundIP(ip) {
				return errOutboundForbidden
			}

			return nil
		},
	}

	return &http.Client{
		Timeout: timeout,
		Transport: &http.Transport{
			DialContext:           dialer.DialContext,
			ForceAttemptHTTP2:     true,
			MaxIdleConns:          20,
			IdleConnTimeout:       60 * time.Second,
			TLSHandshakeTimeout:   5 * time.Second,
			ExpectContinueTimeout: 1 * time.Second,
		},
	}
}

// ValidateOutboundURL 校验 raw 是否允许服务端出站访问。
// 规则：
//   - 必须是绝对 URL 且 scheme 仅允许 http/https
//   - 拒绝空 host、拒绝带 userinfo(@) 的地址
//   - 对 host 做 DNS 解析（字面 IP 直接判定），任一解析结果命中内网/回环/链路本地/保留段即拒绝
func ValidateOutboundURL(raw string) error {
	if !outboundGuardEnabled {
		return nil
	}

	if strings.TrimSpace(raw) == "" {
		return errors.New("URL 为空")
	}

	u, err := url.Parse(raw)
	if err != nil {
		return fmt.Errorf("URL 格式错误")
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("仅允许 http/https 协议")
	}

	if u.User != nil {
		return errors.New("不允许携带用户信息的 URL")
	}

	host := u.Hostname()
	if host == "" {
		return errors.New("URL 缺少主机地址")
	}

	ips, err := net.LookupIP(host)
	if err != nil {
		return fmt.Errorf("目标主机解析失败：%s", host)
	}

	for _, ip := range ips {
		if isForbiddenOutboundIP(ip) {
			return errOutboundForbidden
		}
	}

	return nil
}

// isForbiddenOutboundIP 判定是否为禁止服务端出站连接的 IP：
// 回环、私网、链路本地（含 169.254.169.254 云元数据）、组播、未指定地址及保留段。
func isForbiddenOutboundIP(ip net.IP) bool {
	if ip == nil {
		return true
	}

	if ip.IsLoopback() || ip.IsPrivate() || ip.IsLinkLocalUnicast() || ip.IsLinkLocalMulticast() ||
		ip.IsInterfaceLocalMulticast() || ip.IsMulticast() || ip.IsUnspecified() {
		return true
	}

	// net.IP 未覆盖的保留段：0.0.0.0/8、100.64.0.0/10(CGN)、192.0.0.0/24、198.18.0.0/15(基准测试)、240.0.0.0/4(保留)
	for _, cidr := range []string{
		"0.0.0.0/8",
		"100.64.0.0/10",
		"192.0.0.0/24",
		"198.18.0.0/15",
		"240.0.0.0/4",
	} {
		_, block, err := net.ParseCIDR(cidr)
		if err == nil && block.Contains(ip) {
			return true
		}
	}

	// IPv4-mapped IPv6（::ffff:10.0.0.1 等）还原后复检
	if ip4 := ip.To4(); ip4 != nil && !ip4.Equal(ip) {
		return isForbiddenOutboundIP(ip4)
	}

	return false
}

// SafeGet 使用安全 Client 发起 GET（供低频管理任务复用，避免各处散落裸 http.Client）。
func SafeGet(ctx context.Context, url string, timeout time.Duration) (*http.Response, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}

	return NewSafeHTTPClient(timeout).Do(req)
}
