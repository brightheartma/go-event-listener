// internal/config/config.go
package config

import (
	"fmt"
	"os"

	"github.com/ethereum/go-ethereum/common"
	"github.com/joho/godotenv"
)

// Config 是从 .env 加载的所有配置。
type Config struct {
	WSS            string         // BSC 测试网 WSS endpoint
	HTTP           string         // BSC 测试网 HTTP endpoint
	StakingAddress common.Address // MtkStaking 合约地址
}

// Load 从 .env 文件读取配置,校验必需字段都存在。
// 如果 .env 不存在不报错(可能用环境变量),但必需字段缺失会报错。
func Load() (*Config, error) {
	// 忽略 .env 不存在的错误(容器化部署常用真正的环境变量,没有 .env 文件)
	_ = godotenv.Load()

	cfg := &Config{
		WSS:  os.Getenv("BSC_TESTNET_WSS"),
		HTTP: os.Getenv("BSC_TESTNET_HTTP"),
	}

	addrStr := os.Getenv("STAKING_ADDRESS")
	if addrStr == "" {
		return nil, fmt.Errorf("STAKING_ADDRESS 未设置")
	}
	if !common.IsHexAddress(addrStr) {
		return nil, fmt.Errorf("STAKING_ADDRESS 格式无效: %s", addrStr)
	}
	//STAKING_ADDRESS 这个十六进制字符串(如 "0xAbC...")转换成 go-ethereum 的 common.Address
	//类型(本质是 [20]byte),后续所有合约调用、过滤器都要用这个类型而不是字符串。
	cfg.StakingAddress = common.HexToAddress(addrStr)

	if cfg.WSS == "" {
		return nil, fmt.Errorf("BSC_TESTNET_WSS 未设置")
	}
	if cfg.HTTP == "" {
		return nil, fmt.Errorf("BSC_TESTNET_HTTP 未设置")
	}

	return cfg, nil
}
