//go:build !js

package platform

import "testing"

func TestClampRect(t *testing.T) {
	cases := []struct{ x, y, wantX, wantY int }{
		{0, -424, 0, 0},        // 迷你條在頂端展開
		{1700, 900, 1600, 600}, // 超出右下
		{100, 100, 100, 100},   // 在範圍內不動
	}
	for _, c := range cases {
		x, y := clampRect(c.x, c.y, 320, 480, 1920, 1080)
		if x != c.wantX || y != c.wantY {
			t.Errorf("clampRect(%d,%d) = (%d,%d)，期望 (%d,%d)", c.x, c.y, x, y, c.wantX, c.wantY)
		}
	}
	if !mostlyVisible(1584, 536, 320, 480, 1920, 1080) || mostlyVisible(1800, 536, 320, 480, 1920, 1080) {
		t.Error("mostlyVisible 判斷錯誤")
	}
}
