// internal/contract/events.go
package contract

import (
	"fmt"
	"math/big"
	"strings"

	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
)

// StakedEvent 是 Staked 事件的完整解析结果(包括 indexed 字段)。
type StakedEvent struct {
	User      common.Address // 来自 topics[1]
	StakeID   *big.Int       // 来自 topics[2]
	Amount    *big.Int       // 来自 data
	Period    uint8          // 来自 data
	StartTime *big.Int       // 来自 data
	EndTime   *big.Int       // 来自 data
	Raw       types.Log      // 原始日志,带 BlockNumber/TxHash 等元数据
}

// WithdrawnEvent 是 Withdrawn 事件的完整解析结果。
type WithdrawnEvent struct {
	User        common.Address // 来自 topics[1]
	StakeID     *big.Int       // 来自 topics[2]
	Principal   *big.Int       // 来自 data
	Reward      *big.Int       // 来自 data
	TotalAmount *big.Int       // 来自 data
	Raw         types.Log
}

// stakedData 只用于解析 vLog.Data,字段顺序必须和合约里非 indexed 参数顺序一致。
// 这个类型不导出(小写开头),只在本包内用作中转。
type stakedData struct {
	Amount    *big.Int
	Period    uint8
	StartTime *big.Int
	EndTime   *big.Int
}

type withdrawnData struct {
	Principal   *big.Int
	Reward      *big.Int
	TotalAmount *big.Int
}

// ParsedABI 把 ABI 字符串解析一次,后续复用。
// 在 main 里调用一次,把结果传给 handler。
func ParsedABI() (abi.ABI, error) {
	parsed, err := abi.JSON(strings.NewReader(StakingABI))
	if err != nil {
		return abi.ABI{}, fmt.Errorf("解析 ABI 失败: %w", err)
	}
	return parsed, nil
}

// ParseStaked 把一条 Log 解析成 StakedEvent。
// 调用方应先确认 vLog.Topics[0] == contractAbi.Events["Staked"].ID。
func ParseStaked(contractAbi abi.ABI, vLog types.Log) (*StakedEvent, error) {
	var data stakedData
	if err := contractAbi.UnpackIntoInterface(&data, "Staked", vLog.Data); err != nil {
		return nil, fmt.Errorf("解析 Staked data 失败: %w", err)
	}
	if len(vLog.Topics) < 3 {
		return nil, fmt.Errorf("Staked 事件 topic 数量异常: %d", len(vLog.Topics))
	}
	return &StakedEvent{
		User:      common.BytesToAddress(vLog.Topics[1].Bytes()),
		StakeID:   new(big.Int).SetBytes(vLog.Topics[2].Bytes()),
		Amount:    data.Amount,
		Period:    data.Period,
		StartTime: data.StartTime,
		EndTime:   data.EndTime,
		Raw:       vLog,
	}, nil
}

// ParseWithdrawn 同上。
func ParseWithdrawn(contractAbi abi.ABI, vLog types.Log) (*WithdrawnEvent, error) {
	var data withdrawnData
	if err := contractAbi.UnpackIntoInterface(&data, "Withdrawn", vLog.Data); err != nil {
		return nil, fmt.Errorf("解析 Withdrawn data 失败: %w", err)
	}
	if len(vLog.Topics) < 3 {
		return nil, fmt.Errorf("Withdrawn 事件 topic 数量异常: %d", len(vLog.Topics))
	}
	return &WithdrawnEvent{
		User:        common.BytesToAddress(vLog.Topics[1].Bytes()),
		StakeID:     new(big.Int).SetBytes(vLog.Topics[2].Bytes()),
		Principal:   data.Principal,
		Reward:      data.Reward,
		TotalAmount: data.TotalAmount,
		Raw:         vLog,
	}, nil
}

// PeriodName 把 enum 数字转成可读字符串。
func PeriodName(p uint8) string {
	names := []string{"30Days", "90Days", "180Days", "1Year"}
	if int(p) >= len(names) {
		return fmt.Sprintf("Unknown(%d)", p)
	}
	return names[p]
}
