package ui

import (
	"fmt"
	"math"
	"strconv"
	"time"
)

// Money 依規格書 §2B.9 格式化金額：< 10,000 顯示整數加千分位（無條件捨去），
// 以上顯示 3 位有效數字加 K / M / B / T（無條件捨去，避免看起來買得起其實不夠）。
func Money(v float64) string {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return "0"
	}
	neg := v < 0
	v = math.Abs(v)
	var s string
	if v < 10_000 {
		s = commas(int64(math.Floor(v)))
	} else {
		units := []struct {
			v float64
			u string
		}{{1e12, "T"}, {1e9, "B"}, {1e6, "M"}, {1e3, "K"}}
		for _, u := range units {
			if v >= u.v {
				x := v / u.v
				dec := 0
				switch {
				case x < 10:
					dec = 2
				case x < 100:
					dec = 1
				}
				p := math.Pow(10, float64(dec))
				x = math.Floor(x*p+1e-9) / p
				s = strconv.FormatFloat(x, 'f', dec, 64) + u.u
				break
			}
		}
	}
	if neg {
		return "-" + s
	}
	return s
}

// RateText 格式化每秒收入：< 10 保留 2 位小數。
func RateText(v float64) string {
	if v < 10 {
		return fmt.Sprintf("%.2f", math.Floor(v*100+1e-9)/100)
	}
	return Money(v)
}

func commas(n int64) string {
	s := strconv.FormatInt(n, 10)
	if len(s) <= 3 {
		return s
	}
	var out []byte
	pre := len(s) % 3
	if pre > 0 {
		out = append(out, s[:pre]...)
	}
	for i := pre; i < len(s); i += 3 {
		if len(out) > 0 {
			out = append(out, ',')
		}
		out = append(out, s[i:i+3]...)
	}
	return string(out)
}

// DurationText 格式化離線時間，例如「2 小時 5 分」、「3 分 20 秒」。
func DurationText(d time.Duration) string {
	sec := int64(d.Seconds())
	h, m, s := sec/3600, sec%3600/60, sec%60
	switch {
	case h > 0:
		return fmt.Sprintf("%d 小時 %d 分", h, m)
	case m > 0:
		return fmt.Sprintf("%d 分 %d 秒", m, s)
	default:
		return fmt.Sprintf("%d 秒", s)
	}
}

// ClockText 格式化倒數，例如 0:42。
func ClockText(sec float64) string {
	n := int(math.Ceil(sec))
	return fmt.Sprintf("%d:%02d", n/60, n%60)
}
