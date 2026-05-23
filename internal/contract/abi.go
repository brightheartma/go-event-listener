// internal/contract/abi.go
package contract

// StakingABI 是 MtkStaking 合约的事件 ABI,只保留要监听的事件。
//
// 必须和合约里的 event 声明完全一致(参数名、类型、indexed 位置),
// 否则 ABI 解析器算出的 topic[0] 哈希对不上,监听不到事件。
const StakingABI = `[
  {
    "type": "event",
    "name": "Staked",
    "anonymous": false,
    "inputs": [
      {"name": "user",      "type": "address", "indexed": true},
      {"name": "stakeId",   "type": "uint256", "indexed": true},
      {"name": "amount",    "type": "uint256", "indexed": false},
      {"name": "period",    "type": "uint8",   "indexed": false},
      {"name": "startTime", "type": "uint256", "indexed": false},
      {"name": "endTime",   "type": "uint256", "indexed": false}
    ]
  },
  {
    "type": "event",
    "name": "Withdrawn",
    "anonymous": false,
    "inputs": [
      {"name": "user",        "type": "address", "indexed": true},
      {"name": "stakeId",     "type": "uint256", "indexed": true},
      {"name": "principal",   "type": "uint256", "indexed": false},
      {"name": "reward",      "type": "uint256", "indexed": false},
      {"name": "totalAmount", "type": "uint256", "indexed": false}
    ]
  }
]`
