# event-listener

Go 编写的 EVM 合约事件监听服务，用于实时监控和历史查询 BSC 测试网上 MtkStaking 合约的 `Staked` / `Withdrawn` 事件。

## 功能

| 子命令 | 说明 |
|--------|------|
| `cmd/listener` | 通过 WSS 实时订阅合约事件，断线自动重连（指数退避） |
| `cmd/history` | 按区块范围分段查询历史事件，内置限流重试 |
| `cmd/filter-demo` | 按用户地址 / stakeId 等条件过滤事件的示例 |

## 项目结构

```
.
├── cmd/
│   ├── listener/       # 实时监听入口
│   ├── history/        # 历史扫描入口
│   └── filter-demo/    # 条件过滤示例入口
├── internal/
│   ├── config/         # .env 配置加载
│   ├── contract/       # ABI 定义与事件解析
│   ├── ethclient/      # 以太坊客户端封装（含自动重连）
│   └── handler/        # 事件处理与格式化输出
├── pkg/
│   └── bigutil/        # big.Int 工具（wei → 可读小数）
├── .env.example
└── go.mod
```

## 快速开始

```bash
# 1. 克隆并安装依赖
git clone <repo-url> && cd go-event-listener
go mod download

# 2. 配置环境变量
cp .env.example .env
# 编辑 .env，填入以下配置：
#   BSC_TESTNET_WSS=wss://...
#   BSC_TESTNET_HTTP=https://...
#   STAKING_ADDRESS=0x...

# 3. 运行
go run ./cmd/listener       # 实时监听
go run ./cmd/history        # 历史查询
go run ./cmd/filter-demo    # 条件过滤
```

## 环境变量

| 变量 | 必填 | 说明 |
|------|------|------|
| `BSC_TESTNET_WSS` | 是 | BSC 测试网 WebSocket 端点 |
| `BSC_TESTNET_HTTP` | 是 | BSC 测试网 HTTP 端点 |
| `STAKING_ADDRESS` | 是 | MtkStaking 合约地址 |

## 监听的事件

**Staked** — 用户质押时触发
- `user` (indexed), `stakeId` (indexed), `amount`, `period`, `startTime`, `endTime`

**Withdrawn** — 用户提取时触发
- `user` (indexed), `stakeId` (indexed), `principal`, `reward`, `totalAmount`

## 技术要点

- **自动重连**：WSS 断线后指数退避重试（1s → 60s），连接稳定 30s 后重置退避
- **分段扫描**：历史查询按 2000 区块分段，避免触发 RPC 节点限制
- **限流重试**：自动检测 429 / rate limit 错误，最多重试 6 次
- **精度无损**：`bigutil.FormatUnits` 用字符串运算将 wei 转换为可读小数，不丢精度

## 依赖

- [go-ethereum](https://github.com/ethereum/go-ethereum) — 以太坊 Go 客户端
- [godotenv](https://github.com/joho/godotenv) — .env 文件加载
