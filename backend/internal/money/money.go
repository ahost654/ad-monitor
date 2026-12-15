package money

import (
	"fmt"
	"strings"
)

const Scale int64 = 1_000_000

// Format renders an integer micro-USDT amount with two to six decimal places.
func Format(micro int64) string {
	sign := ""
	if micro < 0 {
		sign = "-"
		micro = -micro
	}
	whole := micro / Scale
	frac := micro % Scale
	raw := fmt.Sprintf("%s%d.%06d", sign, whole, frac)
	trimmed := strings.TrimRight(raw, "0")
	decimals := len(trimmed) - strings.Index(trimmed, ".") - 1
	if decimals < 2 {
		return raw[:len(raw)-4]
	}
	return trimmed
}

// Parse accepts a decimal string and returns micro-USDT without floating point.
func Parse(raw string) (int64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, fmt.Errorf("amount is required")
	}
	sign := int64(1)
	if strings.HasPrefix(raw, "-") {
		return 0, fmt.Errorf("amount must be positive")
	}
	whole, frac, found := strings.Cut(raw, ".")
	if whole == "" || strings.Contains(whole, ".") {
		return 0, fmt.Errorf("invalid amount")
	}
	for _, ch := range whole {
		if ch < '0' || ch > '9' {
			return 0, fmt.Errorf("invalid amount")
		}
	}
	var value int64
	for _, ch := range whole {
		value = value*10 + int64(ch-'0')
	}
	value *= Scale
	if found {
		if len(frac) > 6 || frac == "" {
			return 0, fmt.Errorf("amount supports at most 6 decimal places")
		}
		for len(frac) < 6 {
			frac += "0"
		}
		var part int64
		for _, ch := range frac {
			if ch < '0' || ch > '9' {
				return 0, fmt.Errorf("invalid amount")
			}
			part = part*10 + int64(ch-'0')
		}
		value += part
	}
	return sign * value, nil
}
