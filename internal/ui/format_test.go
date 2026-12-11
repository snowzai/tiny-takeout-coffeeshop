package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"tinytakeout/assets"
)

func TestMoney(t *testing.T) {
	cases := map[float64]string{
		0: "0", 8.9: "8", 8253.74: "8,253", 9999.99: "9,999",
		33014.96: "33.0K", 54834: "54.8K", 1_500_000: "1.50M", 34_432_696: "34.4M",
		999_999: "999K", 2.81e9: "2.81B", 123: "123", 1234: "1,234",
	}
	for v, want := range cases {
		if got := Money(v); got != want {
			t.Errorf("Money(%v) = %q，期望 %q", v, got, want)
		}
	}
}

func TestRateText(t *testing.T) {
	if got := RateText(2.2927058); got != "2.29" {
		t.Errorf("RateText = %q", got)
	}
	if got := RateText(0.45); got != "0.45" {
		t.Errorf("RateText = %q", got)
	}
	if got := RateText(2810.4); got != "2,810" {
		t.Errorf("RateText = %q", got)
	}
}

func TestDurationText(t *testing.T) {
	if got := DurationText(2*time.Hour + 5*time.Minute); got != "2 小時 5 分" {
		t.Errorf("got %q", got)
	}
	if got := DurationText(200 * time.Second); got != "3 分 20 秒" {
		t.Errorf("got %q", got)
	}
	if got := ClockText(41.2); got != "0:42" {
		t.Errorf("got %q", got)
	}
}

func TestFitLines(t *testing.T) {
	p := `C:\Users\someone\AppData\Local\Example\test-data\appdata\tiny-takeout-coffeeshop`
	got := fitLines(wrapPath(p), 2)
	if len(got) != 2 || !strings.HasSuffix(got[1], `tiny-takeout-coffeeshop`) || !strings.HasPrefix(got[1], "…") {
		t.Fatalf("got %q", got)
	}
	if short := fitLines([]string{"a"}, 2); len(short) != 1 {
		t.Fatalf("短路徑不應改變：%q", short)
	}
}

func TestScaleFits(t *testing.T) {
	cases := []struct {
		scale  float64
		mw, mh int
		want   bool
	}{
		{2, 1920, 1080, true},  // 960 ≤ 1080-48
		{2, 1536, 864, false},  // 960 > 864-48
		{1.5, 1536, 864, true}, // 720 ≤ 816
		{1, 300, 300, true},    // 100% 永遠可選
		{2, 0, 0, true},        // 螢幕大小未知
	}
	for _, c := range cases {
		if got := scaleFits(c.scale, c.mw, c.mh); got != c.want {
			t.Errorf("scaleFits(%v, %d, %d) = %v，期望 %v", c.scale, c.mw, c.mh, got, c.want)
		}
	}
	if got := fitScale(2, 1536, 864); got != 1.5 {
		t.Errorf("fitScale(2, 1536×864) = %v，期望 1.5", got)
	}
	if got := fitScale(2, 1280, 600); got != 1 {
		t.Errorf("fitScale(2, 1280×600) = %v，期望 1", got)
	}
	if got := fitScale(1.5, 1920, 1080); got != 1.5 {
		t.Errorf("fitScale 不可升級：得 %v", got)
	}
}

func TestBaristaAtlas(t *testing.T) {
	rects, scale, err := parseAtlas(assets.BaristaJSON)
	if err != nil {
		t.Fatal(err)
	}
	if scale != 2 {
		t.Errorf("圖集每單位應為 2 px，得 %v", scale)
	}
	for k := range baristaKinds {
		for _, work := range []bool{false, true} {
			for f := range baristaFrames {
				if r, ok := rects[baristaFrameName(k, work, f)]; !ok || r.Dx() < 60 || r.Dy() < 90 {
					t.Errorf("缺少或尺寸不對：%s %v", baristaFrameName(k, work, f), r)
				}
			}
		}
	}
}

func TestCustomerAtlas(t *testing.T) {
	rects, scale, err := parseAtlas(assets.CustomerJSON)
	if err != nil {
		t.Fatal(err)
	}
	if scale != 2 {
		t.Errorf("圖集每單位應為 2 px，得 %v", scale)
	}
	for l := range customerLooks {
		for _, walk := range []bool{false, true} {
			n := customerStandFrames
			if walk {
				n = customerWalkFrames
			}
			for f := range n {
				if r, ok := rects[customerFrameName(l, walk, f)]; !ok || r.Dx() < 44 || r.Dy() < 80 {
					t.Errorf("缺少或尺寸不對：%s %v", customerFrameName(l, walk, f), r)
				}
			}
		}
	}
	if _, ok := rects[customerFrameName(customerLooks, false, 0)]; ok {
		t.Errorf("圖集造型比 customerLooks（%d）多，兩邊要一致", customerLooks)
	}
}

func TestCustomerPose(t *testing.T) {
	for _, walking := range []bool{false, true} {
		n := customerStandFrames
		if walking {
			n = customerWalkFrames
		}
		for _, tt := range []float64{0, 0.37, 5.2, 1234.5} {
			for _, id := range []int64{0, 7, 99999} {
				if f, _ := customerPose(walking, id, tt); f < 0 || f >= n {
					t.Fatalf("walking=%v id=%d t=%v 格數 %d 超出 0..%d", walking, id, tt, f, n-1)
				}
			}
		}
	}
	if l := customerLook(-5); l < 0 || l >= customerLooks {
		t.Errorf("負 id 的造型 %d 超出範圍", l)
	}
}

// TestDrawCustomerAllPoses 走過每種造型的站立與走路每一格，確保取格不會越界（曾因走路格數用在站立陣列而 panic）。
func TestDrawCustomerAllPoses(t *testing.T) {
	c := canvas{dst: ebiten.NewImage(64, 64), k: 1}
	for id := int64(0); id < 64; id++ {
		for step := range 40 {
			tt := float64(step) * 0.05
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: 20, ty: 50}, 0, tt)               // 站著
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: 60, ty: 50, cup: true}, 0, tt)    // 往右走
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: -20, ty: 50, kind: aLost}, 0, tt) // 往左走
		}
	}
}
