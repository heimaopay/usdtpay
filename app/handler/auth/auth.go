package auth

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/v03413/bepusdt/app/conf"
	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
	"github.com/v03413/go-cache"
	"golang.org/x/crypto/bcrypt"
)

type Auth struct {
}

type authLoginReq struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type authPasswordReq struct {
	Password        string `json:"password" binding:"required"`
	NewPassword     string `json:"new_password" binding:"required"`
	ConfirmPassword string `json:"confirm_password" binding:"required"`
}

func (Auth) Info(ctx *gin.Context) {
	base.Ok(ctx, gin.H{
		"admin_username": model.GetK(model.AdminUsername),
		"trade_type":     model.GetAllAlias(),
		"trade_fiat":     model.GetSupportFiat(),
		"trade_crypto":   model.GetSupportCrypto(),
		"trade_network":  model.GetAllNetwork(),
	})
}

func (Auth) Menu(ctx *gin.Context) {
	type meta struct {
		Title     string   `json:"title"`
		Hide      bool     `json:"hide"`
		Disable   bool     `json:"disable"`
		KeepAlive bool     `json:"keepAlive"`
		Affix     bool     `json:"affix"`
		Link      string   `json:"link"`
		Iframe    bool     `json:"iframe"`
		IsFull    bool     `json:"isFull"`
		Roles     []string `json:"roles"`
		SvgIcon   string   `json:"svgIcon"`
		Icon      string   `json:"icon"`
		Sort      int      `json:"sort"`
		Type      int      `json:"type"`
	}
	type menu struct {
		Id        string `json:"id"`
		ParentId  string `json:"parentId"`
		Path      string `json:"path"`
		Name      string `json:"name"`
		Component string `json:"component"`
		Meta      meta   `json:"meta"`
		Children  []menu `json:"children"`
	}

	var data = []menu{
		{
			Id:        "01",
			Path:      "/home",
			Name:      "home",
			Component: "home/home",
			Meta: meta{
				Title:     "home",
				Hide:      false,
				Disable:   false,
				KeepAlive: false,
				Affix:     true,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "home",
				Icon:      "",
				Sort:      1,
				Type:      2,
			},
			Children: nil,
		},
		{
			Id:        "02",
			Path:      "/wallet",
			Name:      "wallet",
			Component: "wallet/wallet",
			Meta: meta{
				Title:     "wallet",
				Hide:      false,
				Disable:   false,
				KeepAlive: true,
				Affix:     false,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "classify",
				Icon:      "",
				Sort:      1,
				Type:      2,
			},
			Children: nil,
		},
		{
			Id:        "03",
			Path:      "/order",
			Name:      "order",
			Component: "order/order",
			Meta: meta{
				Title:     "order",
				Hide:      false,
				Disable:   false,
				KeepAlive: true,
				Affix:     false,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "table",
				Icon:      "",
				Sort:      1,
				Type:      2,
			},
			Children: nil,
		},
		{
			Id:        "04",
			Path:      "/rate",
			Name:      "rate",
			Component: "rate/rate",
			Meta: meta{
				Title:     "rate",
				Hide:      false,
				Disable:   false,
				KeepAlive: true,
				Affix:     false,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "directives",
				Icon:      "",
				Sort:      1,
				Type:      1,
			},
			Children: []menu{
				{
					Id:        "0401",
					ParentId:  "04",
					Path:      "/rate/list",
					Name:      "rate-list",
					Component: "rate/list",
					Meta: meta{
						Title:     "rate-list",
						Hide:      false,
						Disable:   false,
						KeepAlive: true,
						Affix:     false,
						Link:      "",
						Iframe:    false,
						IsFull:    false,
						Roles:     []string{"admin"},
						SvgIcon:   "",
						Icon:      "icon-list",
						Sort:      1,
						Type:      2,
					},
					Children: nil,
				},
				{
					Id:        "0402",
					ParentId:  "04",
					Path:      "/rate/syntax",
					Name:      "rate-syntax",
					Component: "rate/syntax",
					Meta: meta{
						Title:     "rate-syntax",
						Hide:      false,
						Disable:   false,
						KeepAlive: true,
						Affix:     false,
						Link:      "",
						Iframe:    false,
						IsFull:    false,
						Roles:     []string{"admin"},
						SvgIcon:   "",
						Icon:      "icon-settings",
						Sort:      1,
						Type:      2,
					},
					Children: nil,
				},
			},
		},
		{
			Id:        "05",
			Path:      "/system",
			Name:      "system",
			Component: "system/system",
			Meta: meta{
				Title:     "system",
				Hide:      false,
				Disable:   false,
				KeepAlive: true,
				Affix:     false,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "set",
				Icon:      "",
				Sort:      1,
				Type:      1,
			},
			Children: []menu{
				{
					Id:        "0501",
					ParentId:  "05",
					Path:      "/system/base/base",
					Name:      "system-base",
					Component: "system/base/base",
					Meta: meta{
						Title:     "system-base",
						Hide:      false,
						Disable:   false,
						KeepAlive: true,
						Affix:     false,
						Link:      "",
						Iframe:    false,
						IsFull:    false,
						Roles:     []string{"admin"},
						SvgIcon:   "",
						Icon:      "icon-layers",
						Sort:      1,
						Type:      2,
					},
					Children: nil,
				},
				{
					Id:        "0502",
					ParentId:  "05",
					Path:      "/system/rpc/rpc",
					Name:      "system-rpc",
					Component: "system/rpc/rpc",
					Meta: meta{
						Title:     "system-rpc",
						Hide:      false,
						Disable:   false,
						KeepAlive: true,
						Affix:     false,
						Link:      "",
						Iframe:    false,
						IsFull:    false,
						Roles:     []string{"admin"},
						SvgIcon:   "",
						Icon:      "icon-thunderbolt",
						Sort:      1,
						Type:      2,
					},
					Children: nil,
				},
			},
		},
		{
			Id:        "06",
			Path:      "/create-order",
			Name:      "create-order",
			Component: "order/create-order",
			Meta: meta{
				Title:     "create-order",
				Hide:      false,
				Disable:   false,
				KeepAlive: true,
				Affix:     false,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "form",
				Icon:      "",
				Sort:      1,
				Type:      2,
			},
			Children: nil,
		},
		{
			Id:        "08",
			Path:      "/merchant",
			Name:      "merchant",
			Component: "merchant/merchant",
			Meta: meta{
				Title:     "merchant",
				Hide:      false,
				Disable:   false,
				KeepAlive: true,
				Affix:     false,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "classify",
				Icon:      "",
				Sort:      1,
				Type:      2,
			},
			Children: nil,
		},
		{
			Id:        "09",
			Path:      "/upstream",
			Name:      "upstream",
			Component: "upstream/upstream",
			Meta: meta{
				Title:     "upstream",
				Hide:      false,
				Disable:   false,
				KeepAlive: true,
				Affix:     false,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "directives",
				Icon:      "",
				Sort:      1,
				Type:      2,
			},
			Children: nil,
		},
		{
			Id:        "07",
			Path:      "/github-api-doc",
			Name:      "github-api-doc",
			Component: "about/doc",
			Meta: meta{
				Title:     "github-api-doc",
				Hide:      false,
				Disable:   false,
				KeepAlive: true,
				Affix:     false,
				Link:      "",
				Iframe:    false,
				IsFull:    false,
				Roles:     []string{"admin"},
				SvgIcon:   "about",
				Icon:      "",
				Sort:      1,
				Type:      2,
			},
		},
	}

	base.Ok(ctx, data)
}

// LoginRateLimit 登录接口 IP 限流中间件：单 IP 每分钟最多 10 次尝试
func (Auth) LoginRateLimit() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ip := ctx.ClientIP()
		if model.LoginIPLimited(model.SessionScopeAdmin, ip) {
			base.Response(ctx, 429, "登录尝试过于频繁，请稍后再试")
			ctx.Abort()

			return
		}

		model.RecordLoginAttempt(model.SessionScopeAdmin, ip)
		ctx.Next()
	}
}

func (Auth) Login(ctx *gin.Context) {
	var req authLoginReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.Response(ctx, 400, err.Error())

		return
	}

	// 登录失败锁定：连续失败 5 次锁定 15 分钟（渗透测试确认此前无任何防护）
	if model.LoginFailLocked(model.SessionScopeAdmin, req.Username) {
		base.Response(ctx, 429, "失败次数过多，账号已临时锁定，请 15 分钟后再试")

		return
	}

	var username = model.GetK(model.AdminUsername)
	if req.Username != username {
		// 用户名不存在也做等价耗时比对，抹平响应时间差
		model.BcryptDummyCompare(req.Password)
		model.RecordLoginFail(model.SessionScopeAdmin, req.Username)
		model.RecordLoginLog(model.LoginScopeAdmin, 0, req.Username, ctx.ClientIP(), ctx.Request.UserAgent(), false)
		base.Response(ctx, 400, "用户名或密码错误")

		return
	}

	var password = model.GetK(model.AdminPassword)
	if bcrypt.CompareHashAndPassword([]byte(password), []byte(req.Password)) != nil {
		model.RecordLoginFail(model.SessionScopeAdmin, req.Username)
		model.RecordLoginLog(model.LoginScopeAdmin, 0, req.Username, ctx.ClientIP(), ctx.Request.UserAgent(), false)
		base.Response(ctx, 400, "用户名或密码错误")

		return
	}

	model.ClearLoginFail(model.SessionScopeAdmin, req.Username)

	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		base.Error(ctx, err)

		return
	}
	token := hex.EncodeToString(tokenBytes)

	cache.Set(conf.AdminTokenK, token, time.Hour*24)

	model.SetK(model.AdminLoginIP, ctx.ClientIP())
	model.SetK(model.AdminLoginAt, cast.ToString(time.Now().Format(time.DateTime)))

	// 渗透测试暴露的盲区：超管登录此前不写审计日志，无法追溯攻击者登录行为
	model.RecordLoginLog(model.LoginScopeAdmin, 0, req.Username, ctx.ClientIP(), ctx.Request.UserAgent(), true)

	base.Response(ctx, 200, gin.H{"token": token, "types": model.GetAllAlias()})
}

func (Auth) Logout(ctx *gin.Context) {
	cache.Set(conf.AdminTokenK, "", -1)

	sess := sessions.Default(ctx)
	sess.Delete(conf.AdminSecureK)
	_ = sess.Save()

	base.Response(ctx, 200, "退出成功")
}

func (Auth) SetPassword(ctx *gin.Context) {
	var req authPasswordReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	var password = model.GetK(model.AdminPassword)
	if bcrypt.CompareHashAndPassword([]byte(password), []byte(req.Password)) != nil {
		base.BadRequest(ctx, "原密码错误")

		return
	}

	if req.ConfirmPassword != req.NewPassword {
		base.BadRequest(ctx, "两次输入的新密码不一致")

		return
	}

	var newPassword = strings.TrimSpace(req.NewPassword)
	if err := model.ValidatePasswordStrength(newPassword); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		base.Error(ctx, err)

		return
	}

	if err := model.SetK(model.AdminPassword, string(hash)); err != nil {
		base.Error(ctx, err)

		return
	}

	cache.Set(conf.AdminTokenK, "", -1)

	base.Ok(ctx, "修改成功，请重新登录")
}