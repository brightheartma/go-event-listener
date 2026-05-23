// internal/ethclient/client.go
package ethclient

import (
	"context"
	"fmt"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/core/types"
	geth "github.com/ethereum/go-ethereum/ethclient"
)

// Client 是对 ethclient.Client 的薄封装。
// 暴露的方法等价于直接用 *geth.Client,只是统一了超时和日志风格。
type Client struct {
	*geth.Client
	url string
}

// Dial 创建一个客户端,带 10 秒连接超时。
// url 支持 https://、wss://、ipc 路径,但只有 wss/ipc 能用于订阅。
func Dial(url string) (*Client, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	c, err := geth.DialContext(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("连接 %s 失败: %w", url, err)
	}
	return &Client{Client: c, url: url}, nil
}

// SubscribeWithReconnect 持续订阅日志,断线自动重连(指数退避)。
//
// 调用方提供 handler 处理每条日志,以及 stopCh 用于优雅停止。
// 这个函数会阻塞直到 stopCh 被关闭,所以通常放在自己的 goroutine 里跑。
//
// 重连策略:
//   - 初始退避 1s,每次失败 ×2,上限 60s
//   - 连接稳定 30s 后重置退避计数(下次断线从 1s 重新开始)
func SubscribeWithReconnect(
	wssURL string,
	query ethereum.FilterQuery,
	handler func(types.Log),
	stopCh <-chan struct{},
) {
	const (
		initialBackoff = 1 * time.Second
		maxBackoff     = 60 * time.Second
		stableWindow   = 30 * time.Second
	)

	backoff := initialBackoff

	for {
		// 每次外循环 = 一次新的连接尝试
		select {
		case <-stopCh:
			return
		default:
		}

		client, err := Dial(wssURL)
		if err != nil {
			fmt.Printf("[ethclient] 连接失败: %v,%v 后重试\n", err, backoff)
			if !sleepOrStop(backoff, stopCh) {
				return
			}
			backoff = nextBackoff(backoff, maxBackoff)
			continue
		}

		logCh := make(chan types.Log)
		sub, err := client.SubscribeFilterLogs(context.Background(), query, logCh)
		if err != nil {
			fmt.Printf("[ethclient] 订阅失败: %v\n", err)
			client.Close()
			if !sleepOrStop(backoff, stopCh) {
				return
			}
			backoff = nextBackoff(backoff, maxBackoff)
			continue
		}

		fmt.Printf("[ethclient] ✅ 已连接 %s\n", wssURL)
		connectedAt := time.Now()

		// 内循环:正常接收事件
	inner:
		for {
			select {
			case <-stopCh:
				sub.Unsubscribe()
				client.Close()
				return

			case err := <-sub.Err():
				fmt.Printf("[ethclient] ❌ 订阅断开: %v\n", err)
				sub.Unsubscribe()
				client.Close()
				// 稳定运行超过 30s,重置退避
				if time.Since(connectedAt) > stableWindow {
					backoff = initialBackoff
				}
				break inner

			case vLog := <-logCh:
				handler(vLog)
			}
		}

		fmt.Printf("[ethclient] %v 后重连...\n", backoff)
		if !sleepOrStop(backoff, stopCh) {
			return
		}
		backoff = nextBackoff(backoff, maxBackoff)
	}
}

// sleepOrStop 睡 d 时长,如果中途 stopCh 被关闭则提前返回 false。
func sleepOrStop(d time.Duration, stopCh <-chan struct{}) bool {
	select {
	case <-time.After(d):
		return true
	case <-stopCh:
		return false
	}
}

func nextBackoff(cur, max time.Duration) time.Duration {
	next := cur * 2
	if next > max {
		return max
	}
	return next
}
