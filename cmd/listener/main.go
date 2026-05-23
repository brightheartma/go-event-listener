// cmd/listener/main.go
package main

import (
	"context"
	"fmt"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/common"

	"event-listener/internal/config"
	"event-listener/internal/contract"
	"event-listener/internal/ethclient"
	"event-listener/internal/handler"
)

func main() {
	// 1. 加载配置
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("加载配置失败: %v", err)
	}

	// 2. 解析 ABI
	contractAbi, err := contract.ParsedABI()
	if err != nil {
		log.Fatalf("解析 ABI 失败: %v", err)
	}

	// 3. 创建事件处理器
	h := handler.New(contractAbi)

	// 4. 构造过滤查询(只指定合约地址,不限事件类型)
	query := ethereum.FilterQuery{
		Addresses: []common.Address{cfg.StakingAddress},
	}

	// 5. 准备停止 channel
	stopCh := make(chan struct{})

	// 6. 启动订阅(在 goroutine 里跑,阻塞会卡住 main)
	go ethclient.SubscribeWithReconnect(cfg.WSS, query, h.Handle, stopCh)

	fmt.Printf("[Listener] 监听合约: %s\n", cfg.StakingAddress.Hex())
	fmt.Println("[Listener] 按 Ctrl+C 退出")
	fmt.Println("──────────────────────────────────────────────────────────────────────")

	// 7. 等待信号
	waitForSignal()

	// 8. 优雅停止
	fmt.Println("\n[Listener] 收到停止信号,正在关闭...")
	close(stopCh)

	// 给 goroutine 几秒做清理(实际项目可以用 sync.WaitGroup)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	<-ctx.Done()
	fmt.Println("[Listener] 已退出")
}

// waitForSignal 阻塞直到收到 SIGINT 或 SIGTERM。
func waitForSignal() {
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh
}
