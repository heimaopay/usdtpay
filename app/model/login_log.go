// Copyright (c) 2026 heimaopay. All rights reserved.

package model

import (
	"fmt"
	"os"
	"strings"
	"time"
)

// 登录日志归属端
const (
	LoginScopeAdmin    uint8 = 1
	LoginScopeMerchant uint8 = 2
)

// LoginLog 登录审计日志：超管与商户登录全部落库（成功与失败），
// 后台可查（谁在何时从哪个 IP 尝试登录）。
type LoginLog struct {
	Id
	Scope      uint8  `gorm:"column:scope;not null;default:1;comment:1超管 2商户" json:"scope"`
	MerchantId int64  `gorm:"column:merchant_id;not null;default:0;index;comment:归属商户 0:超管" json:"merchant_id"`
	Username   string `gorm:"column:username;type:varchar(64);not null;default:'';comment:登录名" json:"username"`
	Ip         string `gorm:"column:ip;type:varchar(64);not null;default:'';comment:来源IP" json:"ip"`
	UserAgent  string `gorm:"column:user_agent;type:varchar(255);not null;default:'';comment:User-Agent" json:"user_agent"`
	Success    uint8  `gorm:"column:success;not null;default:0;comment:1成功 0失败" json:"success"`
	AutoTimeAt
}

// TableName 返回登录日志表名（GORM 约定）。
func (LoginLog) TableName() string {
	return "bep_login_log"
}

// RecordLoginLog 写一条登录日志（尽力而为：写失败不阻断登录流程，仅报 stderr）
func RecordLoginLog(scope uint8, merchantId int64, username, ip, ua string, success bool) {
	var s uint8
	if success {
		s = 1
	}

	username = truncate(strings.TrimSpace(username), 64)
	ip = truncate(strings.TrimSpace(ip), 64)
	ua = truncate(strings.TrimSpace(ua), 255)

	var now = Datetime(time.Now())
	if err := Db.Create(&LoginLog{
		Scope:      scope,
		MerchantId: merchantId,
		Username:   username,
		Ip:         ip,
		UserAgent:  ua,
		Success:    s,
		AutoTimeAt: AutoTimeAt{CreatedAt: &now, UpdatedAt: &now},
	}).Error; err != nil {
		_, _ = fmt.Fprintln(os.Stderr, fmt.Sprintf("写入登录日志失败：%s", err.Error()))
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}

	return s[:n]
}
