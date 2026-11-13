package admin

import (
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
)

type Upstream struct{}

type upstreamAddReq struct {
	Code     string `json:"code" binding:"required"`
	Name     string `json:"name"`
	Provider string `json:"provider"`
	ApiUrl   string `json:"api_url" binding:"required"`
	QueryUrl string `json:"query_url"`
	MchNo    string `json:"mch_no" binding:"required"`
	ApiKey   string `json:"api_key" binding:"required"`
	Status   *uint8 `json:"status"`
	Remark   string `json:"remark"`
}

type upstreamModReq struct {
	base.IDRequest
	Code     *string `json:"code"`
	Name     *string `json:"name"`
	Provider *string `json:"provider"`
	ApiUrl   *string `json:"api_url"`
	QueryUrl *string `json:"query_url"`
	MchNo    *string `json:"mch_no"`
	ApiKey   *string `json:"api_key"` // 留空表示不修改
	Status   *uint8  `json:"status"`
	Remark   *string `json:"remark"`
}

type upstreamListReq struct {
	base.ListRequest
}

// upstreamRows 明确挑选可下发字段：ApiKey 永不出现在响应里，只给 has_key 标记。
func upstreamRows(list []model.UpstreamChannel) []gin.H {
	rows := make([]gin.H, 0, len(list))
	for _, c := range list {
		rows = append(rows, gin.H{
			"id":         c.ID,
			"code":       c.Code,
			"name":       c.Name,
			"provider":   c.Provider,
			"api_url":    c.ApiUrl,
			"query_url":  c.QueryUrl,
			"mch_no":     c.MchNo,
			"has_key":    c.HasApiKey(),
			"status":     c.Status,
			"remark":     c.Remark,
			"created_at": c.CreatedAt,
			"updated_at": c.UpdatedAt,
		})
	}

	return rows
}

func (Upstream) Add(ctx *gin.Context) {
	var req upstreamAddReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	status := model.UpstreamStatusEnable
	if req.Status != nil {
		status = *req.Status
	}

	c := model.UpstreamChannel{
		Code:     req.Code,
		Name:     req.Name,
		Provider: req.Provider,
		ApiUrl:   req.ApiUrl,
		QueryUrl: req.QueryUrl,
		MchNo:    req.MchNo,
		ApiKey:   req.ApiKey,
		Status:   status,
		Remark:   req.Remark,
	}
	if err := model.CreateUpstream(&c); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	base.Ok(ctx, "新增成功")
}

func (Upstream) List(ctx *gin.Context) {
	var req upstreamListReq
	if err := ctx.ShouldBind(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	data, total, err := model.ListUpstreams(req.Keyword, req.Page, req.Size, req.Sort)
	if err != nil {
		base.Error(ctx, err)

		return
	}

	base.Response(ctx, 200, upstreamRows(data), total)
}

func (Upstream) Mod(ctx *gin.Context) {
	var req upstreamModReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	c, err := model.GetUpstreamByID(int64(req.ID))
	if err != nil {
		base.BadRequest(ctx, "上游通道不存在")

		return
	}

	if req.Code != nil {
		c.Code = *req.Code
	}
	if req.Name != nil {
		c.Name = *req.Name
	}
	if req.Provider != nil {
		c.Provider = *req.Provider
	}
	if req.ApiUrl != nil {
		c.ApiUrl = *req.ApiUrl
	}
	if req.QueryUrl != nil {
		c.QueryUrl = *req.QueryUrl
	}
	if req.MchNo != nil {
		c.MchNo = *req.MchNo
	}
	// 密钥不回显：只有显式填写新值才覆盖，留空/nil 保持原密钥
	if req.ApiKey != nil && strings.TrimSpace(*req.ApiKey) != "" {
		c.ApiKey = *req.ApiKey
	}
	if req.Status != nil {
		c.Status = *req.Status
	}
	if req.Remark != nil {
		c.Remark = *req.Remark
	}

	if err := model.SaveUpstream(&c); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	base.Ok(ctx, "修改成功")
}

func (Upstream) Del(ctx *gin.Context) {
	var req base.IDRequest
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}
	if err := model.DeleteUpstream(int64(req.ID)); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	base.Ok(ctx, "删除成功")
}
