package admin

import (
	"errors"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
)

type Merchant struct{}

type merchantAddReq struct {
	MchNo         string `json:"mch_no" binding:"required"`
	Name          string `json:"name"`
	ApiKey        string `json:"api_key" binding:"required"`
	WalletAddress string `json:"wallet_address"`
	ProductId     string `json:"product_id"`
	NotifyUrl     string `json:"notify_url"`
	ReturnUrl     string `json:"return_url"`
	UpstreamId    int64  `json:"upstream_id"`
	Status        *uint8 `json:"status"`
	Remark        string `json:"remark"`
}

type merchantModReq struct {
	base.IDRequest
	MchNo         *string `json:"mch_no"`
	Name          *string `json:"name"`
	ApiKey        *string `json:"api_key"` // 留空表示不修改
	WalletAddress *string `json:"wallet_address"`
	ProductId     *string `json:"product_id"`
	NotifyUrl     *string `json:"notify_url"`
	ReturnUrl     *string `json:"return_url"`
	UpstreamId    *int64  `json:"upstream_id"`
	Status        *uint8  `json:"status"`
	Remark        *string `json:"remark"`
}

type merchantListReq struct {
	base.ListRequest
}

// merchantRows 明确挑选可下发字段：ApiKey 永不出现在响应里，只给 has_key 标记。
func merchantRows(list []model.Merchant) []gin.H {
	rows := make([]gin.H, 0, len(list))
	for _, m := range list {
		rows = append(rows, gin.H{
			"id":             m.ID,
			"mch_no":         m.MchNo,
			"name":           m.Name,
			"has_key":        m.HasApiKey(),
			"wallet_address": m.WalletAddress,
			"product_id":     m.ProductId,
			"notify_url":     m.NotifyUrl,
			"return_url":     m.ReturnUrl,
			"upstream_id":    m.UpstreamId,
			"status":         m.Status,
			"remark":         m.Remark,
			"created_at":     m.CreatedAt,
			"updated_at":     m.UpdatedAt,
		})
	}

	return rows
}

func (Merchant) Add(ctx *gin.Context) {
	var req merchantAddReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	status := model.MerchantStatusEnable
	if req.Status != nil {
		status = *req.Status
	}

	// ApiKey 是商户开放 API 的唯一验签凭据：强制强度校验（≥32 位字母数字），
	// 弱密钥等同于无鉴权（渗透测试已用弱 token 实际完成下单）
	if err := model.ValidateApiKeyStrength(strings.TrimSpace(req.ApiKey)); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	m := model.Merchant{
		MchNo:         req.MchNo,
		Name:          req.Name,
		ApiKey:        strings.TrimSpace(req.ApiKey),
		WalletAddress: req.WalletAddress,
		ProductId:     req.ProductId,
		NotifyUrl:     req.NotifyUrl,
		ReturnUrl:     req.ReturnUrl,
		UpstreamId:    req.UpstreamId,
		Status:        status,
		Remark:        req.Remark,
	}
	if err := validateUpstreamBinding(m.UpstreamId); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}
	if err := model.CreateMerchant(&m); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	base.Ok(ctx, "新增成功")
}

func (Merchant) List(ctx *gin.Context) {
	var req merchantListReq
	if err := ctx.ShouldBind(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	data, total, err := model.ListMerchants(req.Keyword, req.Page, req.Size, req.Sort)
	if err != nil {
		base.Error(ctx, err)

		return
	}

	base.Response(ctx, 200, merchantRows(data), total)
}

func (Merchant) Mod(ctx *gin.Context) {
	var req merchantModReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	m, err := model.GetMerchantByID(int64(req.ID))
	if err != nil {
		base.BadRequest(ctx, "商户不存在")

		return
	}

	if req.MchNo != nil {
		m.MchNo = *req.MchNo
	}
	if req.Name != nil {
		m.Name = *req.Name
	}
	// 密钥不回显：只有显式填写新值才覆盖，留空/nil 保持原密钥
	if req.ApiKey != nil && strings.TrimSpace(*req.ApiKey) != "" {
		if err := model.ValidateApiKeyStrength(strings.TrimSpace(*req.ApiKey)); err != nil {
			base.BadRequest(ctx, err.Error())

			return
		}

		m.ApiKey = strings.TrimSpace(*req.ApiKey)
	}
	if req.WalletAddress != nil {
		m.WalletAddress = *req.WalletAddress
	}
	if req.ProductId != nil {
		m.ProductId = *req.ProductId
	}
	if req.NotifyUrl != nil {
		m.NotifyUrl = *req.NotifyUrl
	}
	if req.ReturnUrl != nil {
		m.ReturnUrl = *req.ReturnUrl
	}
	if req.UpstreamId != nil {
		m.UpstreamId = *req.UpstreamId
	}
	if req.Status != nil {
		m.Status = *req.Status
	}
	if req.Remark != nil {
		m.Remark = *req.Remark
	}

	if err := validateUpstreamBinding(m.UpstreamId); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}
	if err := model.SaveMerchant(&m); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	base.Ok(ctx, "修改成功")
}

func (Merchant) Del(ctx *gin.Context) {
	var req base.IDRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}
	if err := model.DeleteMerchant(int64(req.ID)); err != nil {
		base.Error(ctx, err)

		return
	}

	base.Ok(ctx, "删除成功")
}

// Options 供商户表单选择绑定通道，只下发 id / code / name
func (Merchant) Options(ctx *gin.Context) {
	list, err := model.ListEnabledUpstreams()
	if err != nil {
		base.Error(ctx, err)

		return
	}

	rows := make([]gin.H, 0, len(list))
	for _, c := range list {
		rows = append(rows, gin.H{"id": c.ID, "code": c.Code, "name": c.Name})
	}

	base.Ok(ctx, rows)
}

func validateUpstreamBinding(id int64) error {
	if id <= 0 {
		return nil
	}
	_, err := model.GetUpstreamByID(id)
	if err != nil {
		return errors.New("绑定的上游通道不存在")
	}

	return nil
}
