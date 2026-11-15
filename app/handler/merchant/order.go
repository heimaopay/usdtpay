// Copyright (c) 2026 heimaopay. All rights reserved.

package merchant

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"gorm.io/gorm"

	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
)

// Order 商户订单业务，只读查询，不涉及任何支付状态流转。
type Order struct{}

type orderListReq struct {
	Page     int    `form:"page"`
	PageSize int    `form:"page_size"`
	Status   string `form:"status"`
	Keyword  string `form:"keyword"`
}

const (
	orderListDefaultSize = 20
	orderListMaxSize     = 100
)

// List 商户订单列表。
// 强制按会话身份里的 merchant_id 过滤，商户无法通过参数越权查看他人订单；
// 分页参数：page（默认 1）、page_size（默认 20，上限 100）。
func (Order) List(ctx *gin.Context) {
	identity, ok := model.GinIdentity(ctx)
	if !ok || identity.MerchantId <= 0 {
		base.Response(ctx, 403, "会话身份缺失")

		return
	}

	var req orderListReq
	if err := ctx.ShouldBindQuery(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	var page = req.Page
	if page <= 0 {
		page = 1
	}

	var size = req.PageSize
	if size <= 0 {
		size = orderListDefaultSize
	}
	if size > orderListMaxSize {
		size = orderListMaxSize
	}

	var status = cast.ToInt(strings.TrimSpace(req.Status))
	var keyword = strings.TrimSpace(req.Keyword)

	// 每次重新构建查询，避免 Count 与 Find 复用同一个 *gorm.DB 导致条件残留
	var build = func() *gorm.DB {
		q := model.Db.Model(&model.Order{}).Where("merchant_id = ?", identity.MerchantId)
		if status > 0 {
			q = q.Where("status = ?", status)
		}
		if keyword != "" {
			var like = "%" + keyword + "%"
			q = q.Where("order_id LIKE ? OR trade_id LIKE ? OR name LIKE ?", like, like, like)
		}

		return q
	}

	var total int64
	if err := build().Count(&total).Error; err != nil {
		base.Error(ctx, err)

		return
	}

	var orders = make([]model.Order, 0)
	if err := build().Order("id desc").Offset((page - 1) * size).Limit(size).Find(&orders).Error; err != nil {
		base.Error(ctx, err)

		return
	}

	base.Ok(ctx, gin.H{
		"list":      orders,
		"total":     total,
		"page":      page,
		"page_size": size,
	})
}
