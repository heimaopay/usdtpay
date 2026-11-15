// Copyright (c) 2026 heimaopay. All rights reserved.

package model

import (
	"errors"
	"strings"
	"time"
)

// 超管账号状态：AdminUserStatusEnable 启用，AdminUserStatusDisable 停用。
const (
	AdminUserStatusEnable  uint8 = 1
	AdminUserStatusDisable uint8 = 0
)

// AdminUser 超级管理员登录账号。
// 登录数据源以本表为准；Conf 的 admin_username / admin_password 仅作首次播种源
// （ConfInit 生成 / reset 命令重置时写入 Conf，再同步进本表）。
type AdminUser struct {
	Id
	Username    string    `gorm:"column:username;type:varchar(64);not null;uniqueIndex;comment:登录名" json:"username"`
	Password    string    `gorm:"column:password;type:varchar(128);not null;comment:密码哈希(bcrypt)" json:"-"`
	Status      uint8     `gorm:"column:status;not null;default:1;comment:1启用 0停用" json:"status"`
	LastLoginIp string    `gorm:"column:last_login_ip;type:varchar(64);not null;default:'';comment:最后登录IP" json:"last_login_ip"`
	LastLoginAt *Datetime `gorm:"column:last_login_at;comment:最后登录时间" json:"last_login_at"`
	Remark      string    `gorm:"column:remark;type:varchar(255);not null;default:'';comment:备注" json:"remark"`
	AutoTimeAt
}

// TableName 返回超管账号表名（GORM 约定）。
func (AdminUser) TableName() string {
	return "bep_admin_user"
}

// GetAdminUserByUsername 按登录名查询超管账号（内部对登录名做 TrimSpace 归一化）。
func GetAdminUserByUsername(username string) (AdminUser, error) {
	var au AdminUser
	if err := Db.Where("username = ?", strings.TrimSpace(username)).First(&au).Error; err != nil {
		return au, err
	}

	return au, nil
}

// GetAdminUserByID 按主键 ID 查询超管账号。
func GetAdminUserByID(id int64) (AdminUser, error) {
	var au AdminUser
	if err := Db.Where("id = ?", id).First(&au).Error; err != nil {
		return au, err
	}

	return au, nil
}

// UpdateAdminUserPassword 更新密码哈希（改密接口）
func UpdateAdminUserPassword(id int64, hash string) error {
	return Db.Model(&AdminUser{}).Where("id = ?", id).Updates(map[string]any{
		"password":   hash,
		"updated_at": Datetime(time.Now()),
	}).Error
}

// TouchAdminUserLogin 记录登录 IP 与时间
func TouchAdminUserLogin(id int64, ip string) {
	var now = Datetime(time.Now())
	Db.Model(&AdminUser{}).Where("id = ?", id).Updates(map[string]any{
		"last_login_ip": ip,
		"last_login_at": now,
		"updated_at":    now,
	})
}

// EnsureAdminUserSeeded 幂等播种：bep_admin_user 为空时用 Conf 的超管凭据建首条账号。
// 覆盖两条路径：老部署升级（凭据已在 Conf）与新装（ConfInit 生成后）。
func EnsureAdminUserSeeded() error {
	var count int64
	if err := Db.Model(&AdminUser{}).Count(&count).Error; err != nil {
		return err
	}
	if count > 0 {
		return nil
	}

	var username = strings.TrimSpace(GetK(AdminUsername))
	var password = GetK(AdminPassword)
	if username == "" || password == "" {
		return errors.New("超管凭据配置缺失（admin_username / admin_password）")
	}

	var now = Datetime(time.Now())

	return Db.Create(&AdminUser{
		Username:   username,
		Password:   password,
		Status:     AdminUserStatusEnable,
		AutoTimeAt: AutoTimeAt{CreatedAt: &now, UpdatedAt: &now},
	}).Error
}

// ApplyConfCredentialsToAdmin 把 Conf 当前凭据覆盖到第一条超管账号（reset 命令专用）。
// reset 是锁定自救路径：同时强制启用该账号。
func ApplyConfCredentialsToAdmin() error {
	var au AdminUser
	if err := Db.Order("id asc").First(&au).Error; err != nil {
		return EnsureAdminUserSeeded()
	}

	return Db.Model(&AdminUser{}).Where("id = ?", au.ID).Updates(map[string]any{
		"username":    strings.TrimSpace(GetK(AdminUsername)),
		"password":    GetK(AdminPassword),
		"status":      AdminUserStatusEnable,
		"updated_at":  Datetime(time.Now()),
	}).Error
}
