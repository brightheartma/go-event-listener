// pkg/bigutil/format.go
package bigutil

import (
	"math/big"
	"strings"
)

// FormatUnits 把 wei 级别的大整数转换成易读的小数字符串。
// 例如 FormatUnits(5001388888888888888, 18) → "5.001388888888888888"
// 用字符串运算实现,完全不丢精度。
func FormatUnits(amount *big.Int, decimals int) string {
	if amount == nil {
		return "0"
	}

	// 负数单独处理
	negative := amount.Sign() < 0
	abs := new(big.Int).Abs(amount)

	s := abs.String()

	// 不足 decimals 位时左侧补 0
	// 例如 amount=1, decimals=18 → s 应该变成 "000000000000000001"
	if len(s) <= decimals {
		s = strings.Repeat("0", decimals-len(s)+1) + s
	}

	intPart := s[:len(s)-decimals]
	fracPart := strings.TrimRight(s[len(s)-decimals:], "0")

	var result string
	if fracPart == "" {
		result = intPart
	} else {
		result = intPart + "." + fracPart
	}

	if negative {
		result = "-" + result
	}
	return result
}
