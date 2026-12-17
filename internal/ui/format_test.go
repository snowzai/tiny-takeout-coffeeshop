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

// TestPeopleAtlas 確認角色圖集有每位咖啡師、每種客人造型的每一格（tools/isoart/people.py 要和這裡的常數一致）。
func TestPeopleAtlas(t *testing.T) {
	a, err := parseAtlas(assets.PeopleJSON)
	if err != nil {
		t.Fatal(err)
	}
	if a.Scale != 3 {
		t.Errorf("圖集每單位應為 3 px，得 %v", a.Scale)
	}
	check := func(name string) {
		if f, ok := a.Frames[name]; !ok || f.W < 50 || f.H < 100 {
			t.Errorf("缺少或尺寸不對：%s %+v", name, f)
		}
	}
	for k := range baristaKinds {
		for _, work := range []bool{false, true} {
			for f := range baristaFrames {
				check(baristaFrameName(k, work, f))
			}
		}
	}
	for l := range customerLooks {
		for _, back := range []bool{false, true} {
			for f := range customerStandFrames {
				check(customerFrameName(l, back, false, f))
			}
			for f := range customerWalkFrames {
				check(customerFrameName(l, back, true, f))
			}
		}
	}
	if _, ok := a.Frames[customerFrameName(customerLooks, false, false, 0)]; ok {
		t.Errorf("圖集造型比 customerLooks（%d）多，兩邊要一致", customerLooks)
	}
	if _, ok := a.Frames[baristaFrameName(baristaKinds, false, 0)]; ok {
		t.Errorf("圖集咖啡師比 baristaKinds（%d）多，兩邊要一致", baristaKinds)
	}
}

// TestSceneAtlas 確認店面圖集載得起來，而且背景剛好蓋住狀態列加店面。
func TestSceneAtlas(t *testing.T) {
	sp := loadSceneSprites()
	if sp.bg.ox != 0 || sp.bg.oy != -bgTop {
		t.Errorf("背景左上角應在 (0, %v)，得 (%v, %v)", -bgTop, sp.bg.ox, sp.bg.oy)
	}
	if w, h := sp.bg.img.Bounds().Dx(), sp.bg.img.Bounds().Dy(); w != int(W*3) || h != int((sceneH+bgTop)*3) {
		t.Errorf("背景大小 %d×%d，期望 %v×%v", w, h, W*3, (sceneH+bgTop)*3)
	}
	if sceneY-bgTop != statusY {
		t.Errorf("背景上緣 %v 應對齊狀態列 %v", sceneY-bgTop, statusY)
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
				if f := customerPose(walking, id, tt); f < 0 || f >= n {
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
	f, err := newFonts(assets.Font)
	if err != nil {
		t.Fatal(err)
	}
	c := canvas{dst: ebiten.NewImage(64, 64), k: 1, f: f}
	for id := int64(0); id < 64; id++ {
		for step := range 40 {
			tt := float64(step) * 0.05
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: 20, ty: 50}, 0, tt)                         // 站著
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: 20, ty: 50, turn: true}, 0, tt)             // 排隊轉彎
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: 60, ty: 70, cup: true}, 0, tt)              // 往右下走
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: 60, ty: 30, vip: true}, 0, tt)              // 往右上走
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: -20, ty: 50, kind: aLost}, 0, tt)           // 往左走
			drawCustomer(c, &actor{id: id, x: 20, y: 50, tx: 20, ty: 50, kind: aLost, cup: true}, 0, tt) // 沒位子
		}
	}
}
