package router

import (
	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/app/handler/pay"
)

// payInit 下游商户开放接口：不走 PostRegister（那会要求后台安全入口 session），
// 鉴权完全依赖请求体中的商户签名。
func payInit(e *gin.Engine) {
	var payRtr = e.Group("/api/pay")
	var payHdr = new(pay.Order)
	{
		payRtr.POST("/unifiedOrder", payHdr.UnifiedOrder)
		payRtr.POST("/orderQuery", payHdr.OrderQuery)
	}
}
