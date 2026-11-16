package admin

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/v03413/bepusdt/app/conf"
	"github.com/v03413/bepusdt/app/handler/base"
	"github.com/v03413/bepusdt/app/model"
	"github.com/v03413/bepusdt/app/notifier"
	"github.com/v03413/bepusdt/app/utils"
	"gorm.io/gorm"
)

type Conf struct {
}

type confReq struct {
	Key   string `json:"key" binding:"required"`
	Value string `json:"value"`
}

type confGetsReq struct {
	Keys []string `json:"keys" binding:"required"`
}

type confSetsReq []confReq

type notifierConf struct {
	Channel string          `json:"channel" binding:"required"`
	Params  json.RawMessage `json:"params" binding:"required"`
}

// allowedConfKeys 允许通过 /api/conf 写接口修改的配置键白名单。
// 管理员账号/密码/入口/密钥/登录信息（admin_*）与安装锁等敏感键一律不在其中，
// 这些键只允许由 CLI reset 或认证流程内部写入。
var allowedConfKeys = func() map[model.ConfKey]struct{} {
	keys := []model.ConfKey{
		model.ApiAuthToken,
		model.ApiAppUri,
		model.AtomUSDT,
		model.AtomUSDC,
		model.AtomTRX,
		model.AtomBNB,
		model.AtomETH,
		model.AtomGRAM,
		model.MonitorMinAmount,
		model.PaymentMinAmount,
		model.PaymentMaxAmount,
		model.PaymentTimeout,
		model.PaymentCheckout,
		model.PaymentMatchMode,
		model.PaymentSupportUrl,
		model.PaymentMerchantName,
		model.PaymentQrcodeUrl,
		model.PaymentLookbackHour,
		model.PaymentNetworkSort,
		model.RpcEndpointPlasma,
		model.RpcEndpointBsc,
		model.RpcEndpointSolana,
		model.RpcEndpointXlayer,
		model.RpcEndpointPolygon,
		model.RpcEndpointArbitrum,
		model.RpcEndpointEthereum,
		model.RpcEndpointBase,
		model.RpcEndpointAptos,
		model.RpcEndpointTron,
		model.RpcEndpointTronGridApiKey,
		model.RpcGlobalConfigUrlTon,
		model.RateSyncCoingeckoApiUrl,
		model.RateSyncCoingeckoApiKey,
		model.RateSyncInterval,
		model.RateSyncHistoryDays,
		model.RateSource,
		model.RateC2CEnabledExchanges,
		model.RateC2CPayEnabled,
		model.RateC2CMinFinishRate,
		model.RateC2CMinOrders,
		model.RateC2CCombine,
		model.RateC2CExchange,
		model.NotifyMaxRetry,
		model.BlockHeightMaxDiff,
		model.BlockOffsetConfirm,
		model.MqttHost,
		model.MqttPort,
		model.MqttUser,
		model.MqttPass,
		model.MqttPublishQos,
		model.MqttTopicPrefix,
		model.MqttNetworks,
		model.NotifierParams,
		model.NotifierChannel,
		model.HomeRedirectUrl,
	}

	m := make(map[model.ConfKey]struct{}, len(keys))
	for _, k := range keys {
		m[k] = struct{}{}
	}

	return m
}()

// allowedConfKeyPrefixes 受控的动态配置键族；键名剩余部分只允许小写字母、数字和下划线。
var allowedConfKeyPrefixes = []string{"rate_c2c_rank_", "rate_float_"}

// outboundURLConfKeys 值为服务端会主动外呼的 URL 的配置键（RPC 端点/TON 全局配置/汇率源），
// 写入时必须通过 SSRF 出站校验，防止把内网/保留地址写进配置。
var outboundURLConfKeys = map[model.ConfKey]struct{}{
	model.RpcEndpointPlasma:        {},
	model.RpcEndpointBsc:           {},
	model.RpcEndpointSolana:        {},
	model.RpcEndpointXlayer:        {},
	model.RpcEndpointPolygon:       {},
	model.RpcEndpointArbitrum:      {},
	model.RpcEndpointEthereum:      {},
	model.RpcEndpointBase:          {},
	model.RpcEndpointAptos:         {},
	model.RpcEndpointTron:          {},
	model.RpcGlobalConfigUrlTon:    {},
	model.RateSyncCoingeckoApiUrl:  {},
}

// isOutboundURLConfKey 判断配置键是否为服务端出站 URL 类型
func isOutboundURLConfKey(key model.ConfKey) bool {
	_, ok := outboundURLConfKeys[key]

	return ok
}

// checkWritableConfKey 校验配置键，返回规范化后的键；拒绝一切敏感键和未登记键。
func checkWritableConfKey(raw string) (model.ConfKey, error) {
	key := strings.ToLower(strings.TrimSpace(raw))
	if key == "" {

		return "", fmt.Errorf("配置键不能为空")
	}

	// 硬性拒绝：即便已登录，也不允许经 HTTP 接口改写管理员凭据或后台入口
	if strings.HasPrefix(key, "admin_") {

		return "", fmt.Errorf("禁止通过接口修改管理员凭据或入口配置：%s", key)
	}

	k := model.ConfKey(key)
	if _, ok := allowedConfKeys[k]; ok {

		return k, nil
	}

	for _, prefix := range allowedConfKeyPrefixes {
		tail := strings.TrimPrefix(key, prefix)
		if tail != key && isSafeConfKeyTail(tail) {

			return k, nil
		}
	}

	return "", fmt.Errorf("不允许修改的配置键：%s", key)
}

func isSafeConfKeyTail(tail string) bool {
	if tail == "" || len(tail) > 32 {

		return false
	}
	for _, c := range tail {
		if (c < 'a' || c > 'z') && (c < '0' || c > '9') && c != '_' {

			return false
		}
	}

	return true
}

func (Conf) Set(ctx *gin.Context) {
	if model.WriteRateLimited("conf_write", ctx.ClientIP(), 30, time.Minute) {
		base.Response(ctx, 429, "操作过于频繁，请稍后再试")

		return
	}

	var req confReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	key, err := checkWritableConfKey(req.Key)
	if err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	// 服务端会主动外呼的 URL 配置：写入时即做 SSRF 出站校验（拒绝内网/回环/链路本地/保留地址）
	value := strings.TrimSpace(req.Value)
	if isOutboundURLConfKey(key) && value != "" {
		if err := utils.ValidateOutboundURL(value); err != nil {
			base.BadRequest(ctx, "配置值校验失败："+err.Error())

			return
		}
	}

	// SetK 在事务提交成功后自行刷新缓存；写失败必须返回 5xx，不能回显“配置成功”
	if err := model.SetK(key, value); err != nil {
		base.Error(ctx, err)

		return
	}

	base.Ok(ctx, "配置成功")
}

func isSensitiveConf(k string) bool {
	l := strings.ToLower(k)
	return strings.HasPrefix(l, "admin_") || strings.Contains(l, "key") || strings.Contains(l, "token") || strings.Contains(l, "password") || strings.Contains(l, "notifier")
}

func (Conf) Get(ctx *gin.Context) {
	var req confReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	// 【高危修复】禁止读取 admin_ 开头，或包含 key、token、password、notifier 的敏感配置
	if isSensitiveConf(req.Key) {
		base.Ok(ctx, gin.H{"key": req.Key, "value": "******"})
		return
	}

	base.Ok(ctx, gin.H{"key": req.Key, "value": model.GetK(model.ConfKey(req.Key))})
}

func (Conf) Del(ctx *gin.Context) {
	var req confReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	key, err := checkWritableConfKey(req.Key)
	if err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	if err := model.Db.Where("k = ?", string(key)).Delete(&model.Conf{}).Error; err != nil {
		base.Error(ctx, err)

		return
	}

	defer model.RefreshC()

	base.Ok(ctx, "删除成功")
}

func (Conf) Gets(ctx *gin.Context) {
	var req confGetsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	// 【高危修复】批量查询时拦截敏感配置，命中直接返回 ******，不查询也不返回真实值
	data := gin.H{}
	safeKeys := make([]string, 0, len(req.Keys))
	for _, k := range req.Keys {
		if isSensitiveConf(k) {
			data[k] = "******"
			continue
		}
		safeKeys = append(safeKeys, k)
	}

	if len(safeKeys) == 0 {
		base.Ok(ctx, data)
		return
	}

	var items = make([]model.Conf, 0)
	if err := model.Db.Where("k IN ?", safeKeys).Find(&items).Error; err != nil {
		base.Error(ctx, err)

		return
	}

	for _, item := range items {
		key := string(item.K)
		if isSensitiveConf(key) {
			data[key] = "******"
			continue
		}
		data[key] = item.V
	}

	base.Ok(ctx, data)
}

func (Conf) Sets(ctx *gin.Context) {
	if model.WriteRateLimited("conf_write", ctx.ClientIP(), 30, time.Minute) {
		base.Response(ctx, 429, "操作过于频繁，请稍后再试")

		return
	}

	var req confSetsReq
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}
	if len(req) == 0 {
		base.BadRequest(ctx, "配置列表不能为空")

		return
	}

	keys := make([]string, 0, len(req))
	data := make([]model.Conf, 0, len(req))
	seen := make(map[model.ConfKey]struct{}, len(req))
	for _, item := range req {
		key, err := checkWritableConfKey(item.Key)
		if err != nil {
			base.BadRequest(ctx, err.Error())

			return
		}
		if _, ok := seen[key]; ok {
			base.BadRequest(ctx, fmt.Sprintf("配置键重复：%s", key))

			return
		}
		seen[key] = struct{}{}

		value := strings.TrimSpace(item.Value)
		// 与 Set 一致：服务端外呼 URL 配置写入时做 SSRF 出站校验
		if isOutboundURLConfKey(key) && value != "" {
			if err := utils.ValidateOutboundURL(value); err != nil {
				base.BadRequest(ctx, fmt.Sprintf("配置 %s 值校验失败：%v", key, err))

				return
			}
		}

		keys = append(keys, string(key))
		data = append(data, model.Conf{K: key, V: value})
	}

	// 删除与写入放进同一事务，避免中途失败造成配置丢失
	if err := model.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("k IN ?", keys).Delete(&model.Conf{}).Error; err != nil {

			return err
		}

		return tx.Create(&data).Error
	}); err != nil {
		base.Error(ctx, err)

		return
	}

	model.RefreshC()

	base.Ok(ctx, "配置成功")
}

func (Conf) Rpc(ctx *gin.Context) {
	var keys = []model.ConfKey{
		model.RpcEndpointPlasma,
		model.RpcEndpointBsc,
		model.RpcEndpointSolana,
		model.RpcEndpointXlayer,
		model.RpcEndpointPolygon,
		model.RpcEndpointArbitrum,
		model.RpcEndpointEthereum,
		model.RpcEndpointBase,
		model.RpcEndpointAptos,
		model.RpcEndpointTron,
		model.RpcEndpointTronGridApiKey,
		model.RpcGlobalConfigUrlTon,
	}

	var rpc = make(map[model.ConfKey]string)
	var items = make([]model.Conf, 0)
	if err := model.Db.Where("k IN ?", keys).Find(&items).Error; err != nil {
		base.Error(ctx, err)

		return
	}
	for _, item := range items {
		rpc[item.K] = item.V
	}

	base.Ok(ctx, gin.H{
		"rpc":   rpc,
		"stats": conf.GetStats(),
	})
}

func (Conf) Notifier(ctx *gin.Context) {
	var req notifierConf
	if err := ctx.ShouldBindJSON(&req); err != nil {
		base.BadRequest(ctx, err.Error())

		return
	}

	var keys = []string{string(model.NotifierChannel), string(model.NotifierParams)}
	if err := model.Db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("k IN ?", keys).Delete(&model.Conf{}).Error; err != nil {

			return err
		}

		return tx.Create(&[]model.Conf{
			{K: model.NotifierChannel, V: req.Channel},
			{K: model.NotifierParams, V: string(req.Params)},
		}).Error
	}); err != nil {
		base.Error(ctx, err)

		return
	}

	model.RefreshC()

	base.Ok(ctx, "配置成功")
}

func (Conf) NotifierTest(ctx *gin.Context) {
	err := notifier.Test()
	if err != nil {
		base.Ok(ctx, "发送测试失败："+err.Error())

		return
	}

	base.Ok(ctx, "发送测试成功")
}

func (Conf) CheckoutList(ctx *gin.Context) {
	base.Ok(ctx, model.CheckoutList())
}

func (Conf) ResetApiAuthToken(ctx *gin.Context) {
	// 用 crypto/rand 生成令牌，取代 time.Now() + SHA256 + MD5 的可预测方案
	var tokenBytes = make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		base.Error(ctx, fmt.Errorf("生成 API 令牌失败: %w", err))

		return
	}

	if err := model.SetK(model.ApiAuthToken, strings.ToUpper(hex.EncodeToString(tokenBytes))); err != nil {
		base.Error(ctx, err)

		return
	}

	base.Ok(ctx, "重置成功")
}