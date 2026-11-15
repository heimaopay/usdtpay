package model

import (
	cryptorand "crypto/rand"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/spf13/cast"
	"github.com/v03413/bepusdt/app/utils"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

var confCache sync.Map
var defaultConf = map[ConfKey]string{
	ApiAppUri:               "",
	RateSyncInterval:        "3600",
	AtomUSDT:                "0.01",
	AtomUSDC:                "0.01",
	AtomTRX:                 "0.01",
	AtomBNB:                 "0.00001",
	AtomETH:                 "0.000001",
	AtomGRAM:                "0.01",
	MonitorMinAmount:        "0.01",
	PaymentMinAmount:        "0.01",
	PaymentMaxAmount:        "99999",
	RpcEndpointTron:         "grpc.trongrid.io:50051",
	RpcEndpointBsc:          "https://binance-smart-chain-public.nodies.app/",
	RpcEndpointSolana:       "https://solana-rpc.publicnode.com/",
	RpcEndpointXlayer:       "https://xlayerrpc.okx.com/",
	RpcEndpointPolygon:      "https://polygon-public.nodies.app/",
	RpcEndpointArbitrum:     "https://arb1.arbitrum.io/rpc",
	RpcEndpointEthereum:     "https://ethereum-public.nodies.app/",
	RpcEndpointBase:         "https://base-public.nodies.app/",
	RpcEndpointAptos:        "https://aptos-rest.publicnode.com/",
	RpcEndpointPlasma:       "https://rpc.plasma.to/",
	RpcGlobalConfigUrlTon:   "https://ton.org/global-config.json",
	NotifyMaxRetry:          "10",
	BlockHeightMaxDiff:      "1000",
	BlockOffsetConfirm:      "0",
	PaymentTimeout:          "1200",     // 20分钟
	PaymentCheckout:         "official", // 官方模板
	PaymentMatchMode:        string(Classic),
	PaymentSupportUrl:       "",
	PaymentMerchantName:     "我的收款网关",
	PaymentQrcodeUrl:        "",
	PaymentLookbackHour:     "3",
	PaymentNetworkSort:      "",
	SystemInstallLock:       "0",
	RateSyncCoingeckoApiUrl: "https://api.coingecko.com",
	RateSyncHistoryDays:     "30",
	RateSource:              RateSourceCoingecko,
	MqttTopicPrefix:         "bepusdt",
	HomeRedirectUrl:         "",
}

type Conf struct {
	K ConfKey `gorm:"column:k;type:varchar(32);not null;primaryKey" json:"key"`
	V string  `gorm:"column:v;type:varchar(512);not null" json:"val"`
}

func (c Conf) TableName() string {

	return "bep_conf"
}

// SetK 写入配置项，失败时返回错误交由调用方处理。
// 缓存刷新必须在事务成功提交之后进行，否则会把未提交（或已回滚）的值读进缓存。
func SetK(k ConfKey, v string) error {
	if err := Db.Transaction(func(db *gorm.DB) error {
		if err := db.Where("k = ?", k).Delete(&Conf{}).Error; err != nil {

			return err
		}
		if err := db.Create(&Conf{K: k, V: v}).Error; err != nil {

			return err
		}

		return nil
	}); err != nil {
		// 兼容未检查返回值的历史调用点，避免错误被彻底吞掉
		_, _ = fmt.Fprintln(os.Stderr, fmt.Sprintf("设置配置项 %s 错误：%s", k, err.Error()))

		return fmt.Errorf("设置配置项 %s 错误：%w", k, err)
	}

	RefreshC()

	return nil
}

func GetK(k ConfKey) string {
	var row Conf

	var tx = Db.Where("k = ?", k).Limit(1).Find(&row)
	if tx.Error == nil {

		return row.V
	}

	_, _ = fmt.Fprintln(os.Stderr, fmt.Sprintf("获取配置项 %s 错误：%s", k, tx.Error.Error()))

	return ""
}

func GetVs(keys []ConfKey) map[ConfKey]string {
	var rows = make([]Conf, 0)
	Db.Where("k IN ?", keys).Find(&rows)

	var result = make(map[ConfKey]string)
	for _, row := range rows {
		result[row.K] = row.V
	}

	for _, k := range keys {
		if _, ok := result[k]; !ok {
			result[k] = ""
		}
	}

	return result
}

// GetC 从缓存获取配置，适用于高频读取，依赖 RefreshC 刷新缓存
func GetC(k ConfKey) string {
	value, ok := confCache.Load(k)
	if !ok {
		return ""
	}

	return value.(string)
}

func RefreshC() {
	var rows = make([]Conf, 0)
	Db.Find(&rows)

	for _, row := range rows {
		confCache.Store(row.K, row.V)
	}
}

func CheckoutUrl(host, id string) string {
	uri := GetK(ApiAppUri)
	if uri == "" {
		uri = host
	}

	return fmt.Sprintf("%s/pay/checkout/%s", uri, id)
}

func ConfInit() {
	// 凭据一律由 crypto/rand 生成（禁止以时间等可预测值作熵源）
	var secure = "/" + randomHex(10)
	var token = strings.ToUpper(randomHex(16))
	var username = randomHex(8)
	var password = randomHex(12)
	var encrypt, _ = bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	var data = map[ConfKey]string{
		ApiAuthToken:  token,
		AdminSecret:   utils.StrSha256(token + username + secure),
		AdminSecure:   secure,
		AdminUsername: username,
		AdminPassword: string(encrypt),
	}
	var rows = make([]Conf, 0)
	for k, v := range data {
		rows = append(rows, Conf{K: k, V: v})
	}
	for k, v := range defaultConf {
		rows = append(rows, Conf{K: k, V: v})
	}

	fmt.Println()
	fmt.Println("╔═══════════════════════════════════════════════════════════════════════")
	fmt.Println("║  🎉  欢迎使用 BEpusdt  -  首次运行检测，初始化配置完成")
	fmt.Println("╚═══════════════════════════════════════════════════════════════════════")
	fmt.Println()
	fmt.Println("┏━━  🔐  后台登录信息 (请立即保存！)")
	fmt.Println("┃")
	fmt.Printf("┃    👤  登录账号:  %s\n", username)
	fmt.Printf("┃    🔑  登录密码:  %s\n", password)
	fmt.Printf("┃    🛡️   安全入口:  %s\n", secure)
	fmt.Println("┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
	fmt.Println("┏━━  🔌  API 对接信息")
	fmt.Println("┃")
	fmt.Printf("┃    🎫  对接令牌:  %s\n", token)
	fmt.Println("┗━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━")
	fmt.Println()
	fmt.Println("⚠️   重要提示:")
	fmt.Println("    •  以上信息仅显示一次，请务必妥善保存至安全位置")
	fmt.Println("    •  登录密码遗忘可通过 'reset' 命令重置")
	fmt.Println("    •  API 令牌可在网页后台进行修改")
	fmt.Println("    •  建议定期更换密码以确保账户安全")
	fmt.Println()
	fmt.Println("═══════════════════════════════════════════════════════════════════════")
	fmt.Println()

	Db.Create(&rows)

	// 安全约束：初始化凭据只输出到服务端控制台（docker logs / 终端），绝不写入 HTTP 响应或进程缓存，
	// 避免“上线后任何人抢先访问 / 即可截获明文凭据”的竞态。
}

func AuthToken() string {

	return GetK(ApiAuthToken)
}

func IsInstalled() bool {
	return GetC(SystemInstallLock) == "1"
}

func InstallLock() {
	SetK(SystemInstallLock, "1")
}

// GetInstallInfo 已废弃：初始化凭据不再经 HTTP 输出，仅保留空实现以兼容模板渲染签名。
func GetInstallInfo() gin.H {

	return gin.H{}
}

// randomHex 返回 n 长度（2*n 个十六进制字符）的加密随机字符串
func randomHex(n int) string {
	b := make([]byte, n)
	if _, err := cryptorand.Read(b); err != nil {
		panic(fmt.Sprintf("crypto/rand 读取失败：%v", err))
	}

	return hex.EncodeToString(b)
}

func GetTronGridApiKeys() []string {
	arr := strings.Split(GetC(RpcEndpointTronGridApiKey), ",")
	keys := make([]string, 0)
	for _, v := range arr {
		if v != "" {
			keys = append(keys, v)
		}
	}

	return keys
}

func FillDefaultConf() {
	var existKeys []string
	Db.Model(&Conf{}).Pluck("k", &existKeys)

	existSet := make(map[ConfKey]struct{}, len(existKeys))
	for _, k := range existKeys {
		existSet[ConfKey(k)] = struct{}{}
	}

	var rows []Conf
	for k, v := range defaultConf {
		if _, ok := existSet[k]; !ok {
			rows = append(rows, Conf{K: k, V: v})
		}
	}
	if len(rows) > 0 {
		Db.Create(&rows)
	}
}

func GetLookbackHour() time.Duration {
	var hour = time.Hour * -1
	var num = cast.ToInt(GetC(PaymentLookbackHour))

	return time.Duration(num) * hour
}

// SafeSort 防止 SQL 注入的白名单排序
func SafeSort(s string) string {
if strings.ToLower(strings.TrimSpace(s)) == "asc" {
return "ASC"
}
return "DESC"
}
