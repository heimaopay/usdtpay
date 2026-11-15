// Copyright (c) 2026 heimaopay. All rights reserved.

package model

import (
	"errors"
	"strings"
	"time"
)

// 商户登录账号状态：MerchantUserStatusEnable 启用，MerchantUserStatusDisable 停用。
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

// TableName 返回商户登录账号表名（GORM 约定）。
func (MerchantUser) TableName() string {
	return "bep_merchant_user"
}

func (m *MerchantUser) trim() {
	m.Username = strings.TrimSpace(m.Username)
	m.Remark = strings.TrimSpace(m.Remark)
}

// Validate 校验账号字段合法性（登录名、归属商户、状态），写库前调用。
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

// CreateMerchantUser 创建商户登录账号（超管「分配账号」使用）。
// 并发安全说明：先查后建（check-then-create）在并发为同一商户分配账号时存在竞态窗口，
// 但 merchant_id 与 username 均有唯一索引兜底——两个并发请求只有一个能成功落库，
// 另一个因唯一约束冲突返回错误，从而保证「一商户一账号」不被并发打破。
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

// GetMerchantUserByUsername 按登录名查询商户登录账号（内部对登录名做 TrimSpace 归一化）。
func GetMerchantUserByUsername(username string) (MerchantUser, error) {
	var mu MerchantUser
	if err := Db.Where("username = ?", strings.TrimSpace(username)).First(&mu).Error; err != nil {
		return mu, err
	}

	return mu, nil
}

// GetMerchantUserByMerchantId 按归属商户 ID 查询该商户绑定的登录账号。
// 以 merchant_id 作为精确隔离条件：只返回指定商户名下的账号，
// 不会跨商户串号（例如误取到其他商户的登录凭据）。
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
