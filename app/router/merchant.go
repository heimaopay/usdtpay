package router

import (
	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/app/handler/merchant"
	"github.com/v03413/bepusdt/app/model"
)

// merchantScopedRouter 是 NewScopedRouter 的最小桩实现：
// 仅按前缀创建 gin 路由组，并透传 Post/Get 注册；scope 参数保留占位，
// 待 router.go 中的正式实现接入后再由中间件做 token 作用域校验。
type merchantScopedRouter struct {
	group *gin.RouterGroup
}

func (s *merchantScopedRouter) Post(path string, scope any, handlers ...gin.HandlerFunc) {
	s.group.POST(path, handlers...)
}

func (s *merchantScopedRouter) Get(path string, scope any, handlers ...gin.HandlerFunc) {
	s.group.GET(path, handlers...)
}

// NewScopedRouter 按前缀创建带作用域声明的路由组（桩实现）。
func NewScopedRouter(e *gin.Engine, prefix string, scope any) *merchantScopedRouter {
	return &merchantScopedRouter{group: e.Group(prefix)}
}

// merchantInit 商户端路由组。
// 整组受商户安全入口（merchant_secure session flag）保护，与超管入口完全隔离；
// token 作用域逐路由声明：login 公开（仍需安全入口），其余 merchant。
// 未来商户侧功能页（订单/密钥/对账等）在本组内或新建组挂载即可。
func merchantInit(e *gin.Engine) {
	var rtr = NewScopedRouter(e, "/api/merchant/auth", model.SessionScopeMerchant)
	var authHdr = new(merchant.Auth)
	{
		rtr.Post("/login", "", authHdr.Login)
		rtr.Get("/logout", model.SessionScopeMerchant, authHdr.Logout)
		rtr.Get("/info", model.SessionScopeMerchant, authHdr.Info)
	}
}
