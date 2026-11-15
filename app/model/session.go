// Copyright (c) 2026 heimaopay. All rights reserved.

package model

import (
	"crypto/rand"
	"encoding/hex"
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
