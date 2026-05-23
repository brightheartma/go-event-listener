// cmd/history/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"math/big"
	"strings"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"

	"event-listener/internal/config"
	"event-listener/internal/contract"
	"event-listener/internal/ethclient"
	"event-listener/internal/handler"
)

const (
	// 起始块号:写死你部署合约的区块号。
	// 不知道的话用 latest - 50000 之类的近似值。
	startBlockOffset = 50000

	// 单次 queryFilter 区块跨度。BSC 公共节点上限通常 5000,2000 更保险。
	chunkSize = 2000

	// 段间睡眠,主动让 RPC 节点喘口气。
	chunkSleep = 300 * time.Millisecond

	// 限流重试次数。
	maxRetries = 6
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	contractAbi, err := contract.ParsedABI()
	if err != nil {
		log.Fatalf("解析 ABI 失败: %v", err)
	}

	// 历史查询用 HTTP client 即可
	client, err := ethclient.Dial(cfg.HTTP)
	if err != nil {
		log.Fatalf("HTTP 连接失败: %v", err)
	}
	defer client.Close()

	// 取最新区块号
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	header, err := client.HeaderByNumber(ctx, nil)
	if err != nil {
		log.Fatalf("获取区块高度失败: %v", err)
	}
	latest := header.Number
	startBlock := new(big.Int).Sub(latest, big.NewInt(startBlockOffset))

	fmt.Printf("当前区块: %s\n", latest.String())
	fmt.Printf("扫描范围: %s ~ %s\n\n", startBlock.String(), latest.String())

	// 分段查询
	logs, err := queryInChunks(client, cfg.StakingAddress, startBlock, latest)
	if err != nil {
		log.Fatalf("查询失败: %v", err)
	}

	fmt.Printf("\n共扫描到 %d 条相关日志\n", len(logs))
	fmt.Println("──────────────────────────────────────────────────────────────────────")

	// 用同一个 handler 打印
	h := handler.New(contractAbi)
	for _, vLog := range logs {
		h.Handle(vLog)
	}
}

// queryInChunks 按 chunkSize 分段调 FilterLogs,带限流重试。
func queryInChunks(
	client *ethclient.Client,
	contractAddr common.Address,
	from, to *big.Int,
) ([]types.Log, error) {
	var all []types.Log

	cur := new(big.Int).Set(from)

	for cur.Cmp(to) <= 0 {
		// end = min(cur + chunkSize - 1, to)
		end := new(big.Int).Add(cur, big.NewInt(chunkSize-1))
		if end.Cmp(to) > 0 {
			end.Set(to)
		}

		query := ethereum.FilterQuery{
			FromBlock: cur,
			ToBlock:   end,
			Addresses: []common.Address{contractAddr},
		}

		logs, err := filterLogsWithRetry(client, query)
		if err != nil {
			return nil, fmt.Errorf("扫描 %s ~ %s 失败: %w", cur, end, err)
		}

		all = append(all, logs...)
		if len(logs) > 0 {
			fmt.Printf("  ✓ 区块 %s ~ %s: %d 条\n", cur, end, len(logs))
		}

		cur = new(big.Int).Add(end, big.NewInt(1))
		time.Sleep(chunkSleep)
	}

	return all, nil
}

// filterLogsWithRetry 调一次 FilterLogs,遇到限流自动指数退避重试。
func filterLogsWithRetry(client *ethclient.Client, query ethereum.FilterQuery) ([]types.Log, error) {
	var lastErr error
	for attempt := 0; attempt < maxRetries; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		logs, err := client.FilterLogs(ctx, query)
		cancel()

		if err == nil {
			return logs, nil
		}
		lastErr = err

		if !isRateLimit(err) {
			// 不是限流,直接返回
			return nil, err
		}

		wait := time.Duration(1<<attempt) * time.Second // 1s, 2s, 4s, 8s...
		fmt.Printf("  ⚠️  限流,%v 后重试 (第 %d/%d)\n", wait, attempt+1, maxRetries)
		time.Sleep(wait)
	}
	return nil, fmt.Errorf("达到最大重试次数,最后错误: %w", lastErr)
}

// isRateLimit 判断错误是否是限流引起的。
// go-ethereum 把 RPC 错误包成 string,只能靠关键词匹配。
func isRateLimit(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	keywords := []string{"rate limit", "limit exceeded", "429", "too many requests"}
	for _, kw := range keywords {
		if strings.Contains(msg, kw) {
			return true
		}
	}
	return false
}
