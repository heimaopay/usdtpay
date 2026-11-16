// Copyright (c) 2026 heimaopay. All rights reserved.

package model

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/v03413/go-cache"
	"golang.org/x/crypto/bcrypt"
)

// 会话作用域：决定 token 可访问的路由端。
// 路由注册时声明所需作用域（authRoute），中间件与 token 解析出的身份严格比对——
// 超管 token 不能访问商户路由，商户 token 也不能访问超管路由。
const (
	SessionScopeAdmin    = "admin"
	SessionScopeMerchant = "merchant"
)

// GinIdentityKey 鉴权中间件写入 gin.Context 的会话身份键
const GinIdentityKey = "session_identity"

const (
	sessionTokenTTL    = time.Hour * 24
	sessionTokenPrefix = "auth_token:"
)

// SessionIdentity 登录会话身份，随 token 缓存 24 小时。
type SessionIdentity struct {
	Scope      string `json:"scope"`       // admin / merchant
	AccountId int64  `json:"account_id"`  // bep_admin_user.id / bep_merchant_user.id
	MerchantId int64  `json:"merchant_id"` // scope=merchant 时必填，admin 恒 0
	Username   string `json:"username"`

	// Permissions 权限标识（预留字段）：未来商户子账号 / 运营角色启用时使用，
	// 例如 ["order:view", "payout:submit"]。当前恒为空、中间件不校验；
	// 字段先行占位，避免后续启用权限体系时 token 结构变更导致全量会话下线。
	Permissions []string `json:"permissions,omitempty"`
}

// NewSessionToken 生成 32 字节 crypto/rand 会话令牌（十六进制）
func NewSessionToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}

// CacheSessionToken 签发会话：token → 身份，24 小时过期。
// 多会话并存（每登录一个独立 token），替换旧的单槽位 admin_token 机制。
func CacheSessionToken(token string, identity SessionIdentity) {
	cache.Set(sessionTokenPrefix+token, identity, sessionTokenTTL)
}

// LoadSessionToken 解析会话令牌
func LoadSessionToken(token string) (SessionIdentity, bool) {
	v, ok := cache.Get(sessionTokenPrefix + token)
	if !ok {
		return SessionIdentity{}, false
	}

	identity, ok := v.(SessionIdentity)
	if !ok {
		return SessionIdentity{}, false
	}

	return identity, true
}

// DeleteSessionToken 注销会话令牌
func DeleteSessionToken(token string) {
	cache.Delete(sessionTokenPrefix + token)
}

// GinIdentity 从 gin.Context 取会话身份（鉴权中间件写入）
func GinIdentity(ctx *gin.Context) (SessionIdentity, bool) {
	v, ok := ctx.Get(GinIdentityKey)
	if !ok {
		return SessionIdentity{}, false
	}

	identity, ok := v.(SessionIdentity)

	return identity, ok
}

// ---- 登录失败锁定（超管与商户共用，防爆破） ----

const (
	loginFailMax    = 5
	loginFailTTL    = time.Minute * 15
	loginFailPrefix = "login_fail:"
)

// LoginFailLocked 同一用户名连续失败 loginFailMax 次后锁定 15 分钟
func LoginFailLocked(scope, username string) bool {
	v, ok := cache.Get(loginFailKey(scope, username))
	if !ok {
		return false
	}

	n, ok := v.(int)

	return ok && n >= loginFailMax
}

// RecordLoginFail 记录一次登录失败；滑动窗口：从最后一次失败起重新计 15 分钟
func RecordLoginFail(scope, username string) {
	n := 0
	if v, ok := cache.Get(loginFailKey(scope, username)); ok {
		if c, ok := v.(int); ok {
			n = c
		}
	}

	cache.Set(loginFailKey(scope, username), n+1, loginFailTTL)
}

// ClearLoginFail 登录成功后清除失败计数
func ClearLoginFail(scope, username string) {
	cache.Delete(loginFailKey(scope, username))
}

func loginFailKey(scope, username string) string {
	return loginFailPrefix + scope + ":" + username
}

// ---- 登录接口 IP 限流（内存滑动窗口，防止单 IP 高频试密码） ----

const (
	loginIPMax    = 10
	loginIPWindow = time.Minute
	loginIPPrefix = "login_ip_rl:"
)

// LoginIPLimited 同一来源 IP 在窗口期内登录尝试次数达到上限
func LoginIPLimited(scope, ip string) bool {
	v, ok := cache.Get(loginIPKey(scope, ip))
	if !ok {
		return false
	}

	n, ok := v.(int)

	return ok && n >= loginIPMax
}

// RecordLoginAttempt 记录一次登录尝试（无论成败）
func RecordLoginAttempt(scope, ip string) {
	n := 0
	if v, ok := cache.Get(loginIPKey(scope, ip)); ok {
		if c, ok := v.(int); ok {
			n = c
		}
	}

	cache.Set(loginIPKey(scope, ip), n+1, loginIPWindow)
}

func loginIPKey(scope, ip string) string {
	return loginIPPrefix + scope + ":" + ip
}

// ---- 通用写接口 IP 限流（后台配置修改等高危写操作） ----

// WriteRateLimited 单 IP 对指定场景写接口在窗口期内的请求数达到上限即拒绝（检查并计数一体）。
// 渗透测试实证：/api/conf/set 曾被单 IP 以每秒一次的频率连续调用 239 次并全部成功。
func WriteRateLimited(scene, ip string, max int, window time.Duration) bool {
	key := "write_rl:" + scene + ":" + ip

	n := 0
	if v, ok := cache.Get(key); ok {
		if c, ok := v.(int); ok {
			n = c
		}
	}

	cache.Set(key, n+1, window)

	return n+1 > max
}

// ---- 凭据强度策略（超管与商户共用） ----

// ValidatePasswordStrength 密码 ≥8 位且必须同时包含字母和数字
func ValidatePasswordStrength(pw string) error {
	if len(pw) < 8 {
		return fmt.Errorf("密码长度不能少于 8 位")
	}

	var hasLetter, hasDigit bool
	for _, c := range pw {
		switch {
		case c >= 'a' && c <= 'z', c >= 'A' && c <= 'Z':
			hasLetter = true
		case c >= '0' && c <= '9':
			hasDigit = true
		}
	}

	if !hasLetter || !hasDigit {
		return fmt.Errorf("密码必须同时包含字母和数字")
	}

	return nil
}

// ValidateApiKeyStrength ApiKey ≥32 位且仅限字母数字：
// ApiKey 是商户开放 API 的唯一 MD5 验签密钥，弱密钥等同于无鉴权（渗透测试已实际验证）。
func ValidateApiKeyStrength(key string) error {
	if len(key) < 32 {
		return fmt.Errorf("ApiKey 长度不能少于 32 位")
	}

	for _, c := range key {
		isAlnum := (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
		if !isAlnum {
			return fmt.Errorf("ApiKey 仅允许包含字母和数字")
		}
	}

	return nil
}

// ---- 时序防侧信道 ----

// dummyHash 用 sync.Once 保证并发下只初始化一次（懒加载 + 线程安全）：
// 多个登录请求同时触发 BcryptDummyCompare 时也只会生成一份 bcrypt 哈希，
// 之后所有请求复用同一份哈希，既避免重复计算、也不存在并发写竞争。
var (
	dummyHashOnce sync.Once
	dummyHash     []byte
)

// BcryptDummyCompare 用户名不存在时也执行等价耗时的 bcrypt 比对，
// 抹平响应时间差，防止通过响应耗时枚举有效用户名。
func BcryptDummyCompare(password string) {
	dummyHashOnce.Do(func() {
		dummyHash, _ = bcrypt.GenerateFromPassword([]byte("bepusdt-dummy-compare"), bcrypt.DefaultCost)
	})

	_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(password))
}
