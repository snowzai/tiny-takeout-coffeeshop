package ui

import (
	"testing"

	"tinytakeout/internal/sim"
)

// 網頁版滾輪一格（Chrome deltaY 100 → WheelY -100）約捲一列，且不會跳過任何一列。
func TestWheelDelta(t *testing.T) {
	if d := wheelDelta(-1, false); d != 22 {
		t.Errorf("桌面版一格應捲 22：%v", d)
	}
	if d := wheelDelta(1, false); d != -22 {
		t.Errorf("桌面版往上一格應捲 -22：%v", d)
	}
	for _, wy := range []float64{-100, -120, -300, 100} {
		d := wheelDelta(wy, true)
		if d == 0 || d > rowH || d < -rowH || (d > 0) != (wy < 0) {
			t.Errorf("網頁版 wy=%v 應捲 0 < |d| ≤ %v、方向正確：%v", wy, rowH, d)
		}
	}
	// 裝飾分頁（9 列）用網頁版滾輪一格一格往下捲，每一列都要能完整出現在清單裡
	maxScroll := float64(len(sim.Decors)+1)*rowH - listH
	seen := map[int]bool{}
	for scroll := 0.0; ; {
		for i := 0; i <= len(sim.Decors); i++ {
			if top := rowY(i) - scroll; top >= listY && top+rowH <= listY+listH {
				seen[i] = true
			}
		}
		if scroll >= maxScroll {
			break
		}
		scroll = clampF(scroll+wheelDelta(-100, true), 0, maxScroll)
	}
	for i := 0; i <= len(sim.Decors); i++ {
		if !seen[i] {
			t.Errorf("第 %d 列捲不到完整顯示", i)
		}
	}
}
