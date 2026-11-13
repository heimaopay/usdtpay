package model

import (
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	MerchantStatusEnable  uint8 = 1
	MerchantStatusDisable uint8 = 0
)

// Merchant 下游商户。
// ApiKey 使用 json:"-"：密钥只允许写入服务端数据库，绝不随任何列表/详情接口下发到前端。
type Merchant struct {
	Id
	MchNo         string `gorm:"column:mch_no;type:varchar(64);not null;uniqueIndex;comment:商户号" json:"mch_no"`
	Name          string `gorm:"column:name;type:varchar(64);not null;default:'';comment:商户名称" json:"name"`
	ApiKey        string `gorm:"column:api_key;type:varchar(255);not null;default:'';comment:商户签名密钥" json:"-"`
	WalletAddress string `gorm:"column:wallet_address;type:varchar(128);not null;default:'';index;comment:USDT-TRC20 收款地址" json:"wallet_address"`
	ProductId     string `gorm:"column:product_id;type:varchar(128);not null;default:'';comment:产品ID" json:"product_id"`
	NotifyUrl     string `gorm:"column:notify_url;type:varchar(512);not null;default:'';comment:商户异步回调地址" json:"notify_url"`
	ReturnUrl     string `gorm:"column:return_url;type:varchar(512);not null;default:'';comment:支付完成跳转地址" json:"return_url"`
	UpstreamId    int64  `gorm:"column:upstream_id;not null;default:0;index;comment:绑定上游通道 0:未绑定" json:"upstream_id"`
	Status        uint8  `gorm:"column:status;not null;default:1;comment:1启用 0停用" json:"status"`
	Remark        string `gorm:"column:remark;type:varchar(255);not null;default:'';comment:备注" json:"remark"`
	AutoTimeAt
}

func (Merchant) TableName() string {
	return "bep_merchant"
}

func (m Merchant) HasApiKey() bool {
	return strings.TrimSpace(m.ApiKey) != ""
}

func (m *Merchant) trim() {
	m.MchNo = strings.TrimSpace(m.MchNo)
	m.Name = strings.TrimSpace(m.Name)
	m.ApiKey = strings.TrimSpace(m.ApiKey)
	m.WalletAddress = strings.TrimSpace(m.WalletAddress)
	m.ProductId = strings.TrimSpace(m.ProductId)
	m.NotifyUrl = strings.TrimSpace(m.NotifyUrl)
	m.ReturnUrl = strings.TrimSpace(m.ReturnUrl)
	m.Remark = strings.TrimSpace(m.Remark)
}

func (m *Merchant) Validate() error {
	m.trim()
	if m.MchNo == "" {
		return errors.New("商户号不能为空")
	}
	if m.Status != MerchantStatusEnable && m.Status != MerchantStatusDisable {
		return errors.New("商户状态不合法")
	}
	for _, u := range []string{m.NotifyUrl, m.ReturnUrl} {
		if u != "" && !strings.HasPrefix(strings.ToLower(u), "http://") && !strings.HasPrefix(strings.ToLower(u), "https://") {
			return errors.New("回调地址 / 跳转地址必须是完整的 http(s) 地址")
		}
	}

	return nil
}

func GetMerchantByID(id int64) (Merchant, error) {
	var m Merchant
	if err := Db.Where("id = ?", id).First(&m).Error; err != nil {
		return m, err
	}

	return m, nil
}

// GetEnabledMerchantByMchNo 统一下单入口使用：停用商户一律拒绝
func GetEnabledMerchantByMchNo(mchNo string) (Merchant, error) {
	var m Merchant
	mchNo = strings.TrimSpace(mchNo)
	if mchNo == "" {
		return m, errors.New("商户号不能为空")
	}
	if err := Db.Where("mch_no = ? AND status = ?", mchNo, MerchantStatusEnable).First(&m).Error; err != nil {
		return m, fmt.Errorf("商户号不存在或已禁用：%s", mchNo)
	}

	return m, nil
}

func CreateMerchant(m *Merchant) error {
	if err := m.Validate(); err != nil {
		return err
	}
	var count int64
	if err := Db.Model(&Merchant{}).Where("mch_no = ?", m.MchNo).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("商户号已存在")
	}

	now := Datetime(time.Now())
	m.CreatedAt, m.UpdatedAt = &now, &now

	return Db.Create(m).Error
}

func SaveMerchant(m *Merchant) error {
	if err := m.Validate(); err != nil {
		return err
	}
	var count int64
	if err := Db.Model(&Merchant{}).Where("mch_no = ? AND id <> ?", m.MchNo, m.ID).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("商户号已存在")
	}

	now := Datetime(time.Now())
	m.UpdatedAt = &now

	return Db.Save(m).Error
}

func DeleteMerchant(id int64) error {
	return Db.Where("id = ?", id).Delete(&Merchant{}).Error
}

// ListMerchants 分页查询。sort 只允许 asc / desc，避免拼接进 SQL。
func ListMerchants(keyword string, page, size int, sort string) ([]Merchant, int64, error) {
	if page < 1 {
		page = 1
	}
	if size < 1 || size > 200 {
		size = 20
	}
	if sort != "asc" {
		sort = "desc"
	}

	db := Db.Model(&Merchant{})
	if keyword = strings.TrimSpace(keyword); keyword != "" {
		like := "%" + keyword + "%"
		db = db.Where("mch_no LIKE ? OR name LIKE ? OR wallet_address LIKE ?", like, like, like)
	}

	var total int64
	if err := db.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var data []Merchant
	if err := db.Limit(size).Offset((page - 1) * size).Order("id " + sort).Find(&data).Error; err != nil {
		return nil, 0, err
	}

	return data, total, nil
}

// ListEnabledMerchants 供管理页面做「绑定商户」下拉选项
func ListEnabledMerchants() ([]Merchant, error) {
	var data []Merchant
	err := Db.Where("status = ?", MerchantStatusEnable).Order("id desc").Find(&data).Error

	return data, err
}
