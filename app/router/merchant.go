// Copyright (c) 2026 heimaopay. All rights reserved.

package router

import (
	"fmt"
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"

	"github.com/v03413/bepusdt/app/conf"
	"github.com/v03413/bepusdt/app/handler/merchant"
	"github.com/v03413/bepusdt/app/model"
)

// 商户端鉴权路由表，与 router.go 的 authRoute / secureRoute 同构：
// key = "METHOD.basePath+path"，路由注册时写入，中间件请求时比对。
// 两张表与超管的全局表相互独立——商户组的路由不进入 authRoute，
// 因此超管 token 访问不到商户路由，商户 token 也拿不到超管权限。
var (
	// merchantAuthRoute key → 该路由所需会话作用域，空字符串表示公开路由
	merchantAuthRoute = make(map[string]string)
	// merchantSecureRoute 需先通过商户安全入口的路由集合
	merchantSecureRoute = make(map[string]struct{})
)

type merchantScopedRouter struct {
	group *gin.RouterGroup
	scope string // 组默认作用域：路由注册时 scope 传 nil 则回落到它
}

func (s *merchantScopedRouter) Post(path string, scope any, handlers ...gin.HandlerFunc) {
	s.register(http.MethodPost, path, scope)
	s.group.POST(path, handlers...)
}

func (s *merchantScopedRouter) Get(path string, scope any, handlers ...gin.HandlerFunc) {
	s.register(http.MethodGet, path, scope)
	s.group.GET(path, handlers...)
}

// register 登记路由的鉴权要求。
// scope 为 nil 时沿用组默认作用域；显式传 "" 表示公开路由（仅作日志/审计意义，
// 不校验 Authorization）。所有商户路由默认不要求安全入口，需要时把 key 加入
// merchantSecureRoute 即可开启校验。
func (s *merchantScopedRouter) register(method, path string, scope any) {
	var need = s.scope
	if scope != nil {
		need, _ = scope.(string)
	}

	merchantAuthRoute[fmt.Sprintf("%s.%s", method, s.group.BasePath()+path)] = need
}

// NewScopedRouter 按前缀创建带鉴权拦截的商户路由组。
// 组上挂 merchantAuth 中间件，逐路由按 merchantAuthRoute 声明的作用域校验令牌；
// scope 为组默认作用域。
func NewScopedRouter(e *gin.Engine, prefix string, scope any) *merchantScopedRouter {
	var def, _ = scope.(string)

	return &merchantScopedRouter{
		group: e.Group(prefix, merchantAuth()),
		scope: def,
	}
}

// merchantAuth 商户端鉴权中间件。
// 校验顺序：安全入口（白名单制）→ 作用域比对 → 令牌解析 → 身份注入 gin.Context。
// 与 router.go 的 sessionAuth 的区别：此处按 model.SessionIdentity.Scope 做端隔离，
// 而非只认单一超管 token。
func merchantAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var key = fmt.Sprintf("%s.%s", ctx.Request.Method, ctx.Request.URL.Path)
		var token = strings.TrimSpace(ctx.GetHeader("Authorization"))

		// 调试模式下跳过拦截，仅在携带有效令牌时顺便注入身份，方便本地联调
		if conf.Debug {
			if identity, ok := model.LoadSessionToken(token); ok {
				ctx.Set(model.GinIdentityKey, identity)
			}

			ctx.Next()

			return
		}

		// 1. 安全入口门：只有显式登记的路由才校验商户安全入口会话标记，
		//    避免入口路由尚未落地时把整个商户端锁死。
		if _, ok := merchantSecureRoute[key]; ok {
			if secure, ok := sessions.Default(ctx).Get(conf.MerchantSecureK).(bool); !ok || !secure {
				ctx.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "please enter through the merchant secure entrance"})
				ctx.Abort()

				return
			}
		}

		// 2. 作用域声明：未登记的路由一律拒绝（默认拒绝），公开路由直接放行
		need, ok := merchantAuthRoute[key]
		if !ok {
			ctx.Status(http.StatusNotFound)
			ctx.Abort()

			return
		}

		if need == "" {
			ctx.Next()

			return
		}

		// 3. 令牌校验
		if token == "" {
			ctx.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "missing authorization token"})
			ctx.Abort()

			return
		}

		identity, ok := model.LoadSessionToken(token)
		if !ok {
			ctx.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "token expired, please login again"})
			ctx.Abort()

			return
		}

		// 作用域严格比对：商户 token 不能顶替超管，反之亦然
		if identity.Scope != need {
			ctx.JSON(http.StatusForbidden, gin.H{"code": 403, "msg": "invalid token scope"})
			ctx.Abort()

			return
		}

		// 4. 注入身份，供 handler 通过 model.GinIdentity(ctx) 读取
		ctx.Set(model.GinIdentityKey, identity)

		ctx.Next()
	}
}

// merchantInit 商户端路由组。
// token 作用域逐路由声明：login 公开（scope 传 ""），其余要求 merchant 作用域。
// 未来商户侧功能页（订单/密钥/对账等）在本组内或新建组挂载即可。
func merchantInit(e *gin.Engine) {
	var rtr = NewScopedRouter(e, "/api/merchant/auth", model.SessionScopeMerchant)
	var authHdr = new(merchant.Auth)
	{
		rtr.Post("/login", "", authHdr.LoginRateLimit(), authHdr.Login)
		rtr.Get("/logout", model.SessionScopeMerchant, authHdr.Logout)
		rtr.Get("/info", model.SessionScopeMerchant, authHdr.Info)
	}

	// 商户端经营数据：订单列表与工作台统计。
	// 处理器内部按会话身份的 MerchantId 强制过滤，不接受任何前端传入的商户参数。
	var orderRtr = NewScopedRouter(e, "/api/merchant/order", model.SessionScopeMerchant)
	var orderHdr = new(merchant.Order)
	{
		orderRtr.Get("/list", model.SessionScopeMerchant, orderHdr.List)
		orderRtr.Get("/stats", model.SessionScopeMerchant, orderHdr.Stats)
	}
}
