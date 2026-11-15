// Copyright (c) 2026 heimaopay. All rights reserved.

package merchant

import (
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
)

// Order 商户端订单查询。
// 所有查询强制按会话身份（model.GinIdentity）中的 MerchantId 过滤，
// 绝不接受前端传入的商户参数，从根本上杜绝跨商户越权读取。
type Order struct{}

type orderListReq struct {
	Page     int    `form:"page" json:"page"`
	PageSize int    `form:"page_size" json:"page_size"`
	Status   *int   `form:"status" json:"status"`
	OrderId  string `form:"order_id" json:"order_id"`
}

// List 当前商户的订单分页列表。
func (Order) List(ctx *gin.Context) {
	identity, ok := model.GinIdentity(ctx)
	if !ok {
		base.Response(ctx, 403, "会话身份缺失")

		return
	}

	var req orderListReq
	// GET 走 query 绑定；同时兼容前端以 JSON 传参
	_ = ctx.ShouldBindQuery(&req)
	if req.Page <= 0 {
		req.Page = 1
	}
	if req.PageSize <= 0 || req.PageSize > 100 {
		req.PageSize = 10
	}

	db := model.Db.Model(&model.Order{}).Where("merchant_id = ?", identity.MerchantId)
	if req.Status != nil {
		db = db.Where("status = ?", *req.Status)
	}
	if orderId := strings.TrimSpace(req.OrderId); orderId != "" {
		db = db.Where("order_id LIKE ?", "%"+orderId+"%")
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		base.Error(ctx, err)

		return
	}

	var data []model.Order
	if err := db.Order("id desc").Limit(req.PageSize).Offset((req.Page - 1) * req.PageSize).Find(&data).Error; err != nil {
		base.Error(ctx, err)

		return
	}

	base.Ok(ctx, gin.H{"list": data, "total": total, "page": req.Page, "page_size": req.PageSize})
}

// Stats 商户工作台经营指标：今日订单数、今日成交额、成功率、累计订单数。
func (Order) Stats(ctx *gin.Context) {
	identity, ok := model.GinIdentity(ctx)
	if !ok {
		base.Response(ctx, 403, "会话身份缺失")

		return
	}

	mchNo := ""
	if m, err := model.GetMerchantByID(identity.MerchantId); err == nil {
		mchNo = m.MchNo
	}

	var now = time.Now()
	var todayStart = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())

	var todayOrders, todaySuccess, totalOrders int64
	db := model.Db.Model(&model.Order{}).Where("merchant_id = ?", identity.MerchantId)
	if err := db.Where("created_at >= ?", todayStart).Count(&todayOrders).Error; err != nil {
		base.Error(ctx, err)

		return
	}
	if err := db.Where("created_at >= ? AND status = ?", todayStart, model.OrderStatusSuccess).Count(&todaySuccess).Error; err != nil {
		base.Error(ctx, err)

		return
	}
	if err := model.Db.Model(&model.Order{}).Where("merchant_id = ?", identity.MerchantId).Count(&totalOrders).Error; err != nil {
		base.Error(ctx, err)

		return
	}

	var todayAmount, totalAmount float64
	model.Db.Model(&model.Order{}).
		Where("merchant_id = ? AND status = ? AND created_at >= ?", identity.MerchantId, model.OrderStatusSuccess, todayStart).
		Select("COALESCE(SUM(CAST(amount AS REAL)), 0)").Scan(&todayAmount)
	model.Db.Model(&model.Order{}).
		Where("merchant_id = ? AND status = ?", identity.MerchantId, model.OrderStatusSuccess).
		Select("COALESCE(SUM(CAST(amount AS REAL)), 0)").Scan(&totalAmount)

	var successRate float64
	if todayOrders > 0 {
		successRate = float64(todaySuccess) / float64(todayOrders) * 100
	}

	base.Ok(ctx, gin.H{
		"mch_no":       mchNo,
		"username":     identity.Username,
		"today_orders": todayOrders,
		"today_amount": fmt.Sprintf("%.2f", todayAmount),
		"success_rate": fmt.Sprintf("%.2f", successRate),
		"total_orders": totalOrders,
		"total_amount": fmt.Sprintf("%.2f", totalAmount),
	})
}
