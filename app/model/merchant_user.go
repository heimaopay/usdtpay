package model

import (
	"errors"
	"strings"
	"time"
)

const (
	MerchantUserStatusEnable  uint8 = 1
	MerchantUserStatusDisable uint8 = 0
)

// MerchantUser 商户后台登录账号。
// 与 bep_merchant（支付身份：商户号 / 签名密钥）解耦：改登录密码、停用登录均不影响支付通道；
// merchant_id 唯一索引 = 1 商户 1 账号起步，放开唯一索引即可支持一商户多操作员。
type MerchantUser struct {
	Id
	MerchantId  int64     `gorm:"column:merchant_id;not null;uniqueIndex;comment:归属商户ID" json:"merchant_id"`
	Username    string    `gorm:"column:username;type:varchar(64);not null;uniqueIndex;comment:登录名" json:"username"`
	Password    string    `gorm:"column:password;type:varchar(128);not null;comment:密码哈希(bcrypt)" json:"-"`
	Status      uint8     `gorm:"column:status;not null;default:1;comment:1启用 0停用" json:"status"`
	LastLoginIp string    `gorm:"column:last_login_ip;type:varchar(64);not null;default:'';comment:最后登录IP" json:"last_login_ip"`
	LastLoginAt *Datetime `gorm:"column:last_login_at;comment:最后登录时间" json:"last_login_at"`
	Remark      string    `gorm:"column:remark;type:varchar(255);not null;default:'';comment:备注" json:"remark"`
	AutoTimeAt
}

func (MerchantUser) TableName() string {
	return "bep_merchant_user"
}

func (m *MerchantUser) trim() {
	m.Username = strings.TrimSpace(m.Username)
	m.Remark = strings.TrimSpace(m.Remark)
}

func (m *MerchantUser) Validate() error {
	m.trim()
	if m.Username == "" {
		return errors.New("登录名不能为空")
	}
	if m.MerchantId <= 0 {
		return errors.New("归属商户不能为空")
	}
	if m.Status != MerchantUserStatusEnable && m.Status != MerchantUserStatusDisable {
		return errors.New("账号状态不合法")
	}

	return nil
}

// CreateMerchantUser 创建商户登录账号（超管「分配账号」使用；用户名全局唯一由唯一索引保证）
func CreateMerchantUser(m *MerchantUser) error {
	if err := m.Validate(); err != nil {
		return err
	}

	var count int64
	if err := Db.Model(&MerchantUser{}).Where("merchant_id = ?", m.MerchantId).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return errors.New("该商户已分配登录账号")
	}

	var now = Datetime(time.Now())
	m.CreatedAt, m.UpdatedAt = &now, &now

	return Db.Create(m).Error
}

func GetMerchantUserByUsername(username string) (MerchantUser, error) {
	var mu MerchantUser
	if err := Db.Where("username = ?", strings.TrimSpace(username)).First(&mu).Error; err != nil {
		return mu, err
	}

	return mu, nil
}

func GetMerchantUserByMerchantId(merchantId int64) (MerchantUser, error) {
	var mu MerchantUser
	if err := Db.Where("merchant_id = ?", merchantId).First(&mu).Error; err != nil {
		return mu, err
	}

	return mu, nil
}

// TouchMerchantUserLogin 记录登录 IP 与时间
func TouchMerchantUserLogin(id int64, ip string) {
	var now = Datetime(time.Now())
	Db.Model(&MerchantUser{}).Where("id = ?", id).Updates(map[string]any{
		"last_login_ip": ip,
		"last_login_at": now,
		"updated_at":    now,
	})
}

// MerchantSessionActive 商户会话实时有效性：登录账号与商户均启用。
// 每个商户请求实时校验（两次主键查询，SQLite 本地开销可忽略），
// 实现超管「停用商户 / 停用账号 = 立即踢线」。
func MerchantSessionActive(identity SessionIdentity) bool {
	if identity.Scope != SessionScopeMerchant || identity.AccountId <= 0 || identity.MerchantId <= 0 {
		return false
	}

	var mu MerchantUser
	if err := Db.Where("id = ? AND merchant_id = ? AND status = ?",
		identity.AccountId, identity.MerchantId, MerchantUserStatusEnable).First(&mu).Error; err != nil {
		return false
	}

	var m Merchant
	if err := Db.Where("id = ? AND status = ?", identity.MerchantId, MerchantStatusEnable).First(&m).Error; err != nil {
		return false
	}

	return true
}
