// internal/handler/time.go
package handler

import (
	"math/big"
	"time"
)

// formatTime 把 unix 秒级时间戳(big.Int)转成本地时间字符串。
func formatTime(ts *big.Int) string {
	if ts == nil {
		return "<nil>"
	}
	return time.Unix(ts.Int64(), 0).Format("2006-01-02 15:04:05")
}
