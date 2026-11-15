// Package pay 对下游商户开放的统一下单 / 查单接口。
// 与后台 /api/* 的 base.Result 不同，这里按《商户对接资料.md》返回 jeepay 风格信封：
// 成功 code=0，失败 code=1，data 为业务数据。
package pay

import (
	"encoding/json"
	"io"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/app/service"
	"github.com/v03413/bepusdt/app/utils"
)

type Order struct{}

func ok(ctx *gin.Context, data any) {
	ctx.JSON(http.StatusOK, gin.H{"code": 0, "msg": "SUCCESS", "data": data})
}

func fail(ctx *gin.Context, err error) {
	ctx.JSON(http.StatusOK, gin.H{"code": 1, "msg": err.Error(), "data": gin.H{}})
}

func readBody(ctx *gin.Context) ([]byte, error) {
	return io.ReadAll(io.LimitReader(ctx.Request.Body, 1<<20))
}

func (Order) UnifiedOrder(ctx *gin.Context) {
	raw, err := readBody(ctx)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"code": 1, "msg": "请求体读取失败", "data": gin.H{}})

		return
	}

	var req service.UnifiedOrderReq
	params, err := service.DecodeSignedRequest(raw, &req)
	if err != nil {
		fail(ctx, err)

		return
	}

	data, err := service.UnifiedOrder(params, req, utils.GetRequestHost(ctx.Request))
	if err != nil {
		fail(ctx, err)

		return
	}

	ok(ctx, data)
}

func (Order) OrderQuery(ctx *gin.Context) {
	raw, err := readBody(ctx)
	if err != nil {
		ctx.JSON(http.StatusOK, gin.H{"code": 1, "msg": "请求体读取失败", "data": gin.H{}})

		return
	}

	var req service.QueryOrderReq
	params, err := service.DecodeSignedRequest(raw, &req)
	if err != nil {
		fail(ctx, err)

		return
	}

	data, err := service.QueryUpstreamOrder(params, req)
	if err != nil {
		fail(ctx, err)

		return
	}

	var out any
	if err := json.Unmarshal(data, &out); err != nil {
		ctx.JSON(http.StatusOK, gin.H{"code": 1, "msg": "上游查单数据解析失败", "data": gin.H{}})

		return
	}

	ok(ctx, out)
}
