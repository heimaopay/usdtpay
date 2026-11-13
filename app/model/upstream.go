package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	UpstreamStatusEnable  uint8 = 1
	UpstreamStatusDisable uint8 = 0
)

// UpstreamChannel 上游通道。
// ApiKey 是上游平台分配的密钥，使用 json:"-" 保证不会下发到浏览器。
// 仓库中没有独立的 AsiaPay 接口文档，这里按「可配置上游」建模：
// 下单地址、查单地址、上游商户号、上游密钥全部由后台表单写入数据库。
type UpstreamChannel struct {
	Id
	Code       string `gorm:"column:code;type:varchar(64);not null;uniqueIndex;comment:通道编码" json:"code"`
	Name       string `gorm:"column:name;type:varchar(64);not null;default:'';comment:通道名称" json:"name"`
	Provider   string `gorm:"column:provider;type:varchar(64);not null;default:'asiapay';comment:上游标识" json:"provider"`
	ApiUrl     string `gorm:"column:api_url;type:varchar(512);not null;default:'';comment:统一下单接口地址" json:"api_url"`
	QueryUrl   string `gorm:"column:query_url;type:varchar(512);not null;default:'';comment:订单查询接口地址" json:"query_url"`
	MchNo      string `gorm:"column:mch_no;type:varchar(64);not null;default:'';comment:上游商户号" json:"mch_no"`
	ApiKey     string `gorm:"column:api_key;type:varchar(255);not null;default:'';comment:上游签名密钥" json:"-"`
	Status     uint8  `gorm:"column:status;not null;default:1;comment:1启用 0停用" json:"status"`
	Remark     string `gorm:"column:remark;type:varchar(255);not null;default:'';comment:备注" json:"remark"`
	AutoTimeAt
}

func (UpstreamChannel) TableName() string {
	return "bep_upstream_channel"
}

func (c UpstreamChannel) HasApiKey() bool {
	return strings.TrimSpace(c.ApiKey) != ""
}

func (c *UpstreamChannel) trim() {
	c.Code = strings.TrimSpace(c.Code)
	c.Name = strings.TrimSpace(c.Name)
	c.Provider = strings.TrimSpace(c.Provider)
	c.ApiUrl = strings.TrimSpace(c.ApiUrl)
	c.QueryUrl = strings.TrimSpace(c.QueryUrl)
	c.MchNo = strings.TrimSpace(c.MchNo)
	c.ApiKey = strings.TrimSpace(c.ApiKey)
	c.Remark = strings.TrimSpace(c.Remark)
	if c.Provider == "" {
		c.Provider = "asiapay"
	}
}

func (c *UpstreamChannel) Validate() error {
	c.trim()
	if c.Code == "" {
		return errors.New("通道编码不能为空")
	}
	if c.Status != UpstreamStatusEnable && c.Status != UpstreamStatusDisable {
		return errors.New("通道状态不合法")
	}
	for _, u := range []string{c.ApiUrl, c.QueryUrl} {
		if u != "" && !strings.HasPrefix(strings.ToLower(u), "http://") && !strings.HasPrefix(strings.ToLower(u), "https://") {
			return errors.New("接口地址必须是完整的 http(s) 地址")
		}
	}

	return nil
}

func GetUpstreamByID(id int64) (UpstreamChannel, error) {
	var c UpstreamChannel
	if err := Db.Where("id = ?", id).First(&c).Error; err != nil {
		return c, err
	}

	return c, nil
}

// GetEnabledUpstreamByID 下单服务使用：未绑定 / 停用 / 未配置密钥的通道一律拒绝
func GetEnabledUpstreamByID(id int64) (UpstreamChannel, error) {
	var c UpstreamChannel
	if id <= 0 {
		return c, errors.New("商户未绑定上游通道")
	}
	if err := Db.Where("id = ? AND status = ?", id, UpstreamStatusEnable).First(&c).Error; err != nil {
		return c, fmt.Errorf("上游通道不存在或已禁用：%d", id)
	}
	if !c.HasApiKey() || c.ApiUrl == "" || c.MchNo == "" {
		return c, errors.New("上游通道尚未配置完整（接口地址 / 上游商户号 / 上游密钥）")
	}

	return c, nil
}

func CreateUpstream(c *UpstreamChannel) error {
	if err := c.Validate(); err != nil {
		return err
	}
	var count int64
	if err := Db.Model(&UpstreamChannel{}).Where("code = ?", c.Code).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("通道编码已存在")
	}

	now := Datetime(time.Now())
	c.CreatedAt, c.UpdatedAt = &now, &now

	return Db.Create(c).Error
}

func SaveUpstream(c *UpstreamChannel) error {
	if err := c.Validate(); err != nil {
		return err
	}
	var count int64
	if err := Db.Model(&UpstreamChannel{}).Where("code = ? AND id <> ?", c.Code, c.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("通道编码已存在")
	}

	now := Datetime(time.Now())
	c.UpdatedAt = &now

	return Db.Save(c).Error
}

// DeleteUpstream 仍有商户绑定的通道不允许删除，避免出现悬空引用
func DeleteUpstream(id int64) error {
	var count int64
	if err := Db.Model(&Merchant{}).Where("upstream_id = ?", id).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("仍有 %d 个商户绑定该通道，请先解除绑定", count)
	}

	return Db.Where("id = ?", id).Delete(&UpstreamChannel{}).Error
}

func ListUpstreams(keyword string, page, size int, sort string) ([]UpstreamChannel, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 20
	}
	if sort != "asc" {
		sort = "desc"
	}

	db := Db.Model(&UpstreamChannel{})
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("code LIKE ? OR name LIKE ? OR provider LIKE ?", like, like, like)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var data []UpstreamChannel
	if err := db.Limit(size).Offset((page - 1) * size).Order("id " + sort).Find(&data).Error; err != nil {
		return nil, 0, err
	}

	return data, total, nil
}

func ListEnabledUpstreams() ([]UpstreamChannel, error) {
	var data []UpstreamChannel
	err := Db.Where("status = ?", UpstreamStatusEnable).Order("id desc").Find(&data).Error

	return data, err
}
