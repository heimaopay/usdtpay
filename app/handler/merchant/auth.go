// Copyright (c) 2026 heimaopay. All rights reserved.

package merchant

import (
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"

	"github.com/v03413/bepusdt/app/conf"
	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
)

// Auth 商户后台登录与鉴权处理器：登录、退出、会话信息。
type Auth struct{}

type merchantLoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// LoginRateLimit 商户登录接口 IP 限流：单 IP 每分钟最多 10 次尝试
func (Auth) LoginRateLimit() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ip := ctx.ClientIP()
		if model.LoginIPLimited(model.SessionScopeMerchant, ip) {
			base.Response(ctx, 429, "登录尝试过于频繁，请稍后再试")
			ctx.Abort()

			return
		}

		model.RecordLoginAttempt(model.SessionScopeMerchant, ip)
		ctx.Next()
	}
}

// Login 商户后台登录。
// 防护链：安全入口门（中间件）→ 失败锁定 → 账号表 bcrypt 校验（含时序抹平）
// → 商户/账号状态校验 → 会话签发（独立 token，24 小时）。
func (Auth) Login(ctx *gin.Context) {
	var req merchantLoginReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	var username = strings.TrimSpace(req.Username)
	var ip = ctx.ClientIP()
	var ua = ctx.Request.UserAgent()

	if model.LoginFailLocked(model.SessionScopeMerchant, username) {
		model.RecordLoginLog(model.LoginScopeMerchant, 0, username, ip, ua, false)
		base.Response(ctx, 400, "失败次数过多，请 15 分钟后再试")

		return
	}

	mu, err := model.GetMerchantUserByUsername(username)
	if err != nil {
		// 用户名不存在时也执行等价耗时的 bcrypt 比对，防止时序侧信道枚举用户名
		model.BcryptDummyCompare(req.Password)
		model.RecordLoginFail(model.SessionScopeMerchant, username)
		model.RecordLoginLog(model.LoginScopeMerchant, 0, username, ip, ua, false)
		base.Response(ctx, 400, "用户名或密码错误")

		return
	}

	if bcrypt.CompareHashAndPassword([]byte(mu.Password), []byte(req.Password)) != nil {
		model.RecordLoginFail(model.SessionScopeMerchant, username)
		model.RecordLoginLog(model.LoginScopeMerchant, mu.MerchantId, username, ip, ua, false)
		base.Response(ctx, 400, "用户名或密码错误")

		return
	}

	if mu.Status != model.MerchantUserStatusEnable {
		model.RecordLoginLog(model.LoginScopeMerchant, mu.MerchantId, username, ip, ua, false)
		base.Response(ctx, 400, "账号已停用，请联系管理员")

		return
	}

	m, err := model.GetMerchantByID(mu.MerchantId)
	if err != nil || m.Status != model.MerchantStatusEnable {
		model.RecordLoginLog(model.LoginScopeMerchant, mu.MerchantId, username, ip, ua, false)
		base.Response(ctx, 400, "商户已停用，请联系管理员")

		return
	}

	model.ClearLoginFail(model.SessionScopeMerchant, username)

	token, err := model.NewSessionToken()
	if err != nil {
		base.Error(ctx, err)

		return
	}
	model.CacheSessionToken(token, model.SessionIdentity{
		Scope:      model.SessionScopeMerchant,
		AccountId:  mu.ID,
		MerchantId: mu.MerchantId,
		Username:   mu.Username,
	})
	model.TouchMerchantUserLogin(mu.ID, ip)
	model.RecordLoginLog(model.LoginScopeMerchant, mu.MerchantId, username, ip, ua, true)

	base.Response(ctx, 200, gin.H{"token": token, "merchant": gin.H{"mch_no": m.MchNo, "name": m.Name}})
}

// Logout 退出登录：删除会话令牌并锁回商户安全入口
func (Auth) Logout(ctx *gin.Context) {
	model.DeleteSessionToken(ctx.GetHeader("Authorization"))

	var sess = sessions.Default(ctx)
	sess.Delete(conf.MerchantSecureK)
	_ = sess.Save()

	base.Response(ctx, 200, "退出成功")
}

// Info 商户会话信息。
// 不含 api_key：签名密钥只允许重置时一次性展示（阶段 2 提供重置接口）。
func (Auth) Info(ctx *gin.Context) {
	identity, ok := model.GinIdentity(ctx)
	if !ok {
		base.Response(ctx, 403, "会话身份缺失")

		return
	}

	m, err := model.GetMerchantByID(identity.MerchantId)
	if err != nil {
		base.Error(ctx, err)

		return
	}

	base.Ok(ctx, gin.H{
		"username":       identity.Username,
		"mch_no":         m.MchNo,
		"name":           m.Name,
		"wallet_address": m.WalletAddress,
		"notify_url":     m.NotifyUrl,
		"return_url":     m.ReturnUrl,
	})
}
