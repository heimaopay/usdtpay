// Copyright (c) 2026 heimaopay. All rights reserved.

package merchant

import (
	"crypto/rand"
	"encoding/hex"

	"github.com/gin-gonic/gin"

	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
)

// Api 商户密钥业务。
// 商户只能操作自己名下的密钥，商户身份一律取自会话身份，不接受请求参数指定。
type Api struct{}

// Detail 查看当前商户 API Key。
// 与超管接口不同，密钥属商户自有资产，允许本人随时查看。
func (Api) Detail(ctx *gin.Context) {
	identity, ok := model.GinIdentity(ctx)
	if !ok || identity.MerchantId <= 0 {
		base.Response(ctx, 403, "会话身份缺失")

		return
	}

	m, err := model.GetMerchantByID(identity.MerchantId)
	if err != nil {
		base.Error(ctx, err)

		return
	}

	base.Ok(ctx, gin.H{
		"mch_no":  m.MchNo,
		"name":    m.Name,
		"api_key": m.ApiKey,
	})
}

// Reset 重置当前商户 API Key。
// 生成新的 32 字节 crypto/rand 密钥覆盖旧值，旧密钥立即失效（商户侧需同步更新收款对接配置）。
func (Api) Reset(ctx *gin.Context) {
	identity, ok := model.GinIdentity(ctx)
	if !ok || identity.MerchantId <= 0 {
		base.Response(ctx, 403, "会话身份缺失")

		return
	}

	key, err := newApiKey()
	if err != nil {
		base.Error(ctx, err)

		return
	}

	// 列级更新：只改 api_key，不触碰商户表其他字段，避免并发覆盖
	res := model.Db.Model(&model.Merchant{}).
		Where("id = ?", identity.MerchantId).
		Update("api_key", key)
	if res.Error != nil {
		base.Error(ctx, res.Error)

		return
	}
	if res.RowsAffected == 0 {
		base.Response(ctx, 400, "商户不存在或已被删除")

		return
	}

	base.Ok(ctx, gin.H{
		"api_key": key,
		"msg":     "重置成功，请立即保存，旧密钥已失效",
	})
}

// newApiKey 生成 32 字节随机密钥（64 位十六进制）
func newApiKey() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}
