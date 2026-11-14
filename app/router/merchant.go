package router

import (
	"github.com/v03413/bepusdt/app/handler/merchant"
	"github.com/v03413/bepusdt/app/model"
)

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
