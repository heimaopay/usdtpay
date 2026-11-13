package migration

import (
	"time"

	"github.com/go-gormigrate/gormigrate/v2"
	"gorm.io/gorm"
)

// 多商户 / 上游通道建表。
// migration 包被 model 包导入，不能反向 import model，所以这里用等价的局部结构体声明表名与列。
// 字段必须与 app/model/merchant.go、app/model/upstream.go 保持一致（GORM AutoMigrate 只增不删）。
type merchantTable struct {
	ID            int64      `gorm:"column:id;primaryKey;autoIncrement;not null;comment:主键ID" json:"id"`
	MchNo         string     `gorm:"column:mch_no;type:varchar(64);not null;uniqueIndex;comment:商户号" json:"mch_no"`
	Name          string     `gorm:"column:name;type:varchar(64);not null;default:'';comment:商户名称" json:"name"`
	ApiKey        string     `gorm:"column:api_key;type:varchar(255);not null;default:'';comment:商户签名密钥" json:"-"`
	WalletAddress string     `gorm:"column:wallet_address;type:varchar(128);not null;default:'';index;comment:USDT-TRC20 收款地址" json:"wallet_address"`
	ProductId     string     `gorm:"column:product_id;type:varchar(128);not null;default:'';comment:产品ID" json:"product_id"`
	NotifyUrl     string     `gorm:"column:notify_url;type:varchar(512);not null;default:'';comment:商户异步回调地址" json:"notify_url"`
	ReturnUrl     string     `gorm:"column:return_url;type:varchar(512);not null;default:'';comment:支付完成跳转地址" json:"return_url"`
	UpstreamId    int64      `gorm:"column:upstream_id;not null;default:0;index;comment:绑定上游通道 0:未绑定" json:"upstream_id"`
	Status        uint8      `gorm:"column:status;not null;default:1;comment:1启用 0停用" json:"status"`
	Remark        string     `gorm:"column:remark;type:varchar(255);not null;default:'';comment:备注" json:"remark"`
	CreatedAt     *time.Time `gorm:"column:created_at;not null;comment:记录创建时间;index" json:"created_at"`
	UpdatedAt     *time.Time `gorm:"column:updated_at;not null;comment:最后更新时间" json:"updated_at"`
}

func (merchantTable) TableName() string {
	return "bep_merchant"
}

type upstreamChannelTable struct {
	ID        int64      `gorm:"column:id;primaryKey;autoIncrement;not null;comment:主键ID" json:"id"`
	Code      string     `gorm:"column:code;type:varchar(64);not null;uniqueIndex;comment:通道编码" json:"code"`
	Name      string     `gorm:"column:name;type:varchar(64);not null;default:'';comment:通道名称" json:"name"`
	Provider  string     `gorm:"column:provider;type:varchar(64);not null;default:'asiapay';comment:上游标识" json:"provider"`
	ApiUrl    string     `gorm:"column:api_url;type:varchar(512);not null;default:'';comment:统一下单接口地址" json:"api_url"`
	QueryUrl  string     `gorm:"column:query_url;type:varchar(512);not null;default:'';comment:订单查询接口地址" json:"query_url"`
	MchNo     string     `gorm:"column:mch_no;type:varchar(64);not null;default:'';comment:上游商户号" json:"mch_no"`
	ApiKey    string     `gorm:"column:api_key;type:varchar(255);not null;default:'';comment:上游签名密钥" json:"-"`
	Status    uint8      `gorm:"column:status;not null;default:1;comment:1启用 0停用" json:"status"`
	Remark    string     `gorm:"column:remark;type:varchar(255);not null;default:'';comment:备注" json:"remark"`
	CreatedAt *time.Time `gorm:"column:created_at;not null;comment:记录创建时间;index" json:"created_at"`
	UpdatedAt *time.Time `gorm:"column:updated_at;not null;comment:最后更新时间" json:"updated_at"`
}

func (upstreamChannelTable) TableName() string {
	return "bep_upstream_channel"
}

// 202611121000 - 创建 bep_merchant / bep_upstream_channel
func m202611121000CreateMerchantUpstream() *gormigrate.Migration {
	return &gormigrate.Migration{
		ID: "202611121000_create_merchant_upstream",
		Migrate: func(tx *gorm.DB) error {
			// model.AutoMigrate() 已在前面建表；这里只兜底补建，避免对已存在的表做无谓 ALTER
			if !tx.Migrator().HasTable("bep_merchant") {
				if err := tx.AutoMigrate(&merchantTable{}); err != nil {
					return err
				}
			}
			if !tx.Migrator().HasTable("bep_upstream_channel") {
				return tx.AutoMigrate(&upstreamChannelTable{})
			}

			return nil
		},
		Rollback: func(tx *gorm.DB) error {
			if tx.Migrator().HasTable("bep_merchant") {
				if err := tx.Migrator().DropTable("bep_merchant"); err != nil {
					return err
				}
			}
			if tx.Migrator().HasTable("bep_upstream_channel") {
				return tx.Migrator().DropTable("bep_upstream_channel")
			}

			return nil
		},
	}
}
