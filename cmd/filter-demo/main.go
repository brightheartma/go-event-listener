// cmd/filter-demo/main.go
package main

import (
	"fmt"
	"log"
	"math/big"
	"os"
	"os/signal"
	"syscall"
	"time"

	"event-listener/internal/config"
	"event-listener/internal/contract"
	"event-listener/internal/ethclient"
	"event-listener/pkg/bigutil"

	"github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// 改成你要监听的目标地址和 stakeId
const (
	TargetUser    = "0x927FA2F14ac8Dd187aC4BEA90C3271C93184550F"
	TargetStakeID = "67100343505822507817724684491699370457837224854297121968047184368295346372820"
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

	targetUser := common.HexToAddress(TargetUser)
	targetStakeID, ok := new(big.Int).SetString(TargetStakeID, 10)
	if !ok {
		log.Fatalf("TargetStakeID 解析失败")
	}

	// 三个过滤器 = 三套 FilterQuery
	queries := buildFilterQueries(contractAbi, cfg.StakingAddress, targetUser, targetStakeID)

	fmt.Printf("[Filter Demo] 监听合约: %s\n", cfg.StakingAddress.Hex())
	fmt.Printf("[Filter Demo] 目标用户: %s\n", targetUser.Hex())
	fmt.Printf("[Filter Demo] 目标 stakeId: %s\n", targetStakeID.String())
	fmt.Println("──────────────────────────────────────────────────────────────────────")

	stopCh := make(chan struct{})

	// 为每个过滤器启动一个 goroutine
	for _, q := range queries {
		go ethclient.SubscribeWithReconnect(cfg.WSS, q.query, q.handler, stopCh)
	}

	// 等信号
	sigCh := make(chan os.Signal, 1)
	signal.Notify(sigCh, os.Interrupt, syscall.SIGTERM)
	<-sigCh

	fmt.Println("\n[Filter Demo] 退出...")
	close(stopCh)
	time.Sleep(1 * time.Second)
}

// filteredSub 把一个过滤查询和它对应的处理函数绑在一起。
type filteredSub struct {
	name    string
	query   ethereum.FilterQuery
	handler func(types.Log)
}

// buildFilterQueries 构造三个过滤查询:按用户的 Staked、按用户的 Withdrawn、按 stakeId 的 Withdrawn。
func buildFilterQueries(
	contractAbi abi.ABI,
	contractAddr common.Address,
	targetUser common.Address,
	targetStakeID *big.Int,
) []filteredSub {

	stakedSig := contractAbi.Events["Staked"].ID // topics[0] 的值
	withdrawnSig := contractAbi.Events["Withdrawn"].ID

	// 地址打包成 32 字节 topic(左 pad)
	userTopic := common.BytesToHash(targetUser.Bytes())

	// stakeId 打包成 32 字节 topic(big-endian,左 pad)
	stakeIdTopic := common.BigToHash(targetStakeID)

	// 过滤器 1:Staked + user=TargetUser
	q1 := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddr},
		Topics: [][]common.Hash{
			{stakedSig}, // topics[0]
			{userTopic}, // topics[1] = user
		},
	}

	// 过滤器 2:Withdrawn + user=TargetUser
	q2 := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddr},
		Topics: [][]common.Hash{
			{withdrawnSig},
			{userTopic},
		},
	}

	// 过滤器 3:Withdrawn + 任意 user + stakeId=TargetStakeID
	// 注意 topics[1] 传空数组 = 通配
	q3 := ethereum.FilterQuery{
		Addresses: []common.Address{contractAddr},
		Topics: [][]common.Hash{
			{withdrawnSig},
			{},             // topics[1] = user,通配
			{stakeIdTopic}, // topics[2] = stakeId
		},
	}

	return []filteredSub{
		{
			name:  "🟢 目标用户的 Staked",
			query: q1,
			handler: func(vLog types.Log) {
				ev, err := contract.ParseStaked(contractAbi, vLog)
				if err != nil {
					return
				}
				fmt.Printf("\n🟢 [目标用户的 Staked] user=%s stakeId=%s amount=%s MTK\n",
					ev.User.Hex(), ev.StakeID.String(), bigutil.FormatUnits(ev.Amount, 18))
			},
		},
		{
			name:  "🔵 目标用户的 Withdrawn",
			query: q2,
			handler: func(vLog types.Log) {
				ev, err := contract.ParseWithdrawn(contractAbi, vLog)
				if err != nil {
					return
				}
				fmt.Printf("\n🔵 [目标用户的 Withdrawn] user=%s stakeId=%s 本金 %s + 利息 %s MTK\n",
					ev.User.Hex(), ev.StakeID.String(),
					bigutil.FormatUnits(ev.Principal, 18),
					bigutil.FormatUnits(ev.Reward, 18))
			},
		},
		{
			name:  "🟡 目标 stakeId 的 Withdrawn",
			query: q3,
			handler: func(vLog types.Log) {
				ev, err := contract.ParseWithdrawn(contractAbi, vLog)
				if err != nil {
					return
				}
				fmt.Printf("\n🟡 [目标 stakeId 的 Withdrawn] user=%s stakeId=%s 合计 %s MTK\n",
					ev.User.Hex(), ev.StakeID.String(),
					bigutil.FormatUnits(ev.TotalAmount, 18))
			},
		},
	}
}
