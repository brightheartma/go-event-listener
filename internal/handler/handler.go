// internal/handler/handler.go
package handler

import (
	"fmt"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/core/types"

	"event-listener/internal/contract"
	"event-listener/pkg/bigutil"
)

// Handler 持有解析事件需要的 ABI。
// 把 ABI 注入而不是每次解析时重新加载,减少开销。
type Handler struct {
	abi abi.ABI
}

// New 创建一个 Handler。
func New(contractAbi abi.ABI) *Handler {
	return &Handler{abi: contractAbi}
}

// Handle 处理一条 Log。根据 topics[0] 分发到具体的事件处理。
// 不识别的事件直接忽略,不报错(合约可能有其他事件,我们只关心这两个)。
func (h *Handler) Handle(vLog types.Log) {
	if len(vLog.Topics) == 0 {
		return
	}

	switch vLog.Topics[0] {
	case h.abi.Events["Staked"].ID:
		h.handleStaked(vLog)
	case h.abi.Events["Withdrawn"].ID:
		h.handleWithdrawn(vLog)
	}
}

func (h *Handler) handleStaked(vLog types.Log) {
	ev, err := contract.ParseStaked(h.abi, vLog)
	if err != nil {
		fmt.Printf("[handler] 解析 Staked 失败: %v\n", err)
		return
	}

	fmt.Println()
	fmt.Println("🟢 [Staked]")
	fmt.Printf("  用户:      %s\n", ev.User.Hex())
	fmt.Printf("  stakeId:   %s\n", ev.StakeID.String())
	fmt.Printf("  金额:      %s MTK\n", bigutil.FormatUnits(ev.Amount, 18))
	fmt.Printf("  期限:      %s\n", contract.PeriodName(ev.Period))
	fmt.Printf("  开始:      %s\n", formatTime(ev.StartTime))
	fmt.Printf("  到期:      %s\n", formatTime(ev.EndTime))
	fmt.Printf("  txHash:    %s\n", ev.Raw.TxHash.Hex())
	fmt.Printf("  区块:      %d\n", ev.Raw.BlockNumber)
}

func (h *Handler) handleWithdrawn(vLog types.Log) {
	ev, err := contract.ParseWithdrawn(h.abi, vLog)
	if err != nil {
		fmt.Printf("[handler] 解析 Withdrawn 失败: %v\n", err)
		return
	}

	fmt.Println()
	fmt.Println("🔵 [Withdrawn]")
	fmt.Printf("  用户:      %s\n", ev.User.Hex())
	fmt.Printf("  stakeId:   %s\n", ev.StakeID.String())
	fmt.Printf("  本金:      %s MTK\n", bigutil.FormatUnits(ev.Principal, 18))
	fmt.Printf("  利息:      %s MTK\n", bigutil.FormatUnits(ev.Reward, 18))
	fmt.Printf("  合计:      %s MTK\n", bigutil.FormatUnits(ev.TotalAmount, 18))
	fmt.Printf("  txHash:    %s\n", ev.Raw.TxHash.Hex())
	fmt.Printf("  区块:      %d\n", ev.Raw.BlockNumber)
}
