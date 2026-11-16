package utils

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/xssnick/tonutils-go/address"
	"github.com/xssnick/tonutils-go/liteclient"
	tgo "github.com/xssnick/tonutils-go/ton"
	"github.com/xssnick/tonutils-go/ton/jetton"
)

func IsValidTonAddress(value string) bool {
	if !strings.HasPrefix(value, "UQ") {
		return false
	}

	_, err := address.ParseAddr(value)

	return err == nil
}

// NewTonClient 按 configUrl 初始化 TON 客户端。
// 渗透测试实证：liteclient.AddConnectionsFromConfigUrl 内部用裸 HTTP 拉配置，
// 配置源被篡改为内网地址（169.254.169.254）时会真的发起连接（SSRF）。
// 因此这里改为：先 ValidateOutboundURL 校验 URL，再用带出站 IP 二次校验的安全客户端
// 拉取配置 JSON，最后把解析好的配置交给连接池——整条链路不再有未防护的外呼。
// 失败一律返回 error，绝不允许 panic。
func NewTonClient(configUrl string) (tgo.APIClientWrapped, error) {
	if err := ValidateOutboundURL(configUrl); err != nil {
		return nil, err
	}

	resp, err := NewSafeHTTPClient(time.Second * 10).Get(configUrl)
	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("TON 配置源返回异常状态码 %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(io.LimitReader(resp.Body, 1024*1024))
	if err != nil {
		return nil, err
	}

	var config liteclient.GlobalConfig
	if err := json.Unmarshal(raw, &config); err != nil {
		return nil, err
	}

	pool := liteclient.NewConnectionPool()
	if err := pool.AddConnectionsFromConfig(context.Background(), &config); err != nil {
		return nil, err
	}

	return tgo.NewAPIClient(pool).WithRetryTimeout(3, time.Second*5), nil
}

func GetJettonWalletAddr(api tgo.APIClientWrapped, master *address.Address, owner *address.Address) (*address.Address, error) {
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*5)
	defer cancel()

	client := jetton.NewJettonMasterClient(api, master)
	wallet, err := client.GetJettonWallet(ctx, owner)
	if err != nil {
		return nil, err
	}

	return wallet.Address(), err
}
