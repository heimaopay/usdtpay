// Copyright (c) 2026 heimaopay. All rights reserved.

package admin

import (
	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
	"golang.org/x/crypto/bcrypt"
)

// MerchantUser 超级管理员「分配商户登录账号」处理器
type MerchantUser struct{}

type merchantUserCreateReq struct {
	MerchantId int64  `json:"merchant_id" binding:"required"`
	Username   string `json:"username" binding:"required"`
	Password   string `json:"password" binding:"required"`
}

// Create 为指定商户创建后台登录账号（一对一：一个商户仅绑定一个账号）
func (MerchantUser) Create(ctx *gin.Context) {
	var req merchantUserCreateReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	// 校验商户是否存在
	var merchant model.Merchant
	if err := model.Db.Where("id = ?", req.MerchantId).First(&merchant).Error; err != nil {
		base.BadRequest(ctx, "商户不存在")

		return
	}

	// 一对一校验：该商户是否已绑定过登录账号
	if _, err := model.GetMerchantUserByMerchantId(req.MerchantId); err == nil {
		base.BadRequest(ctx, "该商户已分配登录账号")

		return
	}

	if err := model.ValidatePasswordStrength(req.Password); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		base.Error(ctx, err)

		return
	}

	if err := model.CreateMerchantUser(&model.MerchantUser{
		MerchantId: req.MerchantId,
		Username:   req.Username,
		Password:   string(hash),
		Status:     model.MerchantUserStatusEnable,
	}); err != nil {
		base.Error(ctx, err)

		return
	}

	base.Ok(ctx, "分配成功")
}
