package ui

import (
	"errors"
	"fmt"
	"image/color"
	"math"
	"time"

	"tinytakeout/internal/sim"
)

// VIP 限時訂單與今日推薦的畫面（docs/SRS.md §2B.11）。

// localDay 是今日推薦用的本機日期字串。
func localDay(t time.Time) string { return t.Format("2006-01-02") }

// VIP 站在店門口（右側）等人接單。
const (
	vipX = W - 24.0
	vipW = 78.0
	vipH = 32.0
)

// vipBubble 是 VIP 頭上的泡泡（場景座標加 oy）。
func vipBubble(oy float64) rectF {
	return rectF{W - vipW - 4, oy + queueY - 80, vipW, vipH}
}

// vipHit 是可以點的範圍：泡泡加上 VIP 本人。
func vipHit(oy float64) rectF {
	b := vipBubble(oy)
	return rectF{b.x - 2, b.y - 2, b.w + 4, oy + queueY + 4 - (b.y - 2)}
}

// drawStar 畫五角星（中心五邊形加五個尖角，每塊都是凸多邊形）。
func drawStar(c canvas, x, y, r float64, col color.RGBA) {
	in := r * 0.45
	var px, py [10]float64
	for i := 0; i < 10; i++ {
		a := -math.Pi/2 + float64(i)*math.Pi/5
		rr := r
		if i%2 == 1 {
			rr = in
		}
		px[i], py[i] = x+math.Cos(a)*rr, y+math.Sin(a)*rr
	}
	c.poly(col, px[1], py[1], px[3], py[3], px[5], py[5], px[7], py[7], px[9], py[9])
	for i := 0; i < 10; i += 2 {
		c.poly(col, px[i], py[i], px[(i+1)%10], py[(i+1)%10], px[(i+9)%10], py[(i+9)%10])
	}
}

// drawVIPOffer 畫等待接單的 VIP 泡泡：指定飲品、報酬、倒數條。
func (sc *scene) drawVIPOffer(c canvas, s *sim.State, oy float64) {
	v, ok := s.CurrentVIP()
	if !ok {
		return
	}
	a, ok := sc.actors[v.ID]
	if !ok || a.kind != aVIP || math.Abs(a.x-a.tx) > 1 {
		return // 還在走進來
	}
	t := sc.time
	b := vipBubble(oy)
	b.y += math.Sin(t*3) * 1.2
	k := easeOutBack(clampF((t-sc.vipBorn)/0.3, 0, 1))
	if k < 0.98 {
		// 彈出動畫只縮放底框，字等動畫結束再畫（字級不做動畫）
		cx, cy := b.x+b.w/2, b.y+b.h/2
		c.roundRect(cx-b.w/2*k, cy-b.h/2*k, b.w*k, b.h*k, 6*k, colCream)
		return
	}
	glow := 0.25 + 0.15*math.Sin(t*5)
	c.roundRect(b.x-3, b.y-3, b.w+6, b.h+6, 8, withAlpha(colGold, glow))
	c.roundRect(b.x, b.y, b.w, b.h, 6, colCream)
	c.roundFrame(b.x, b.y, b.w, b.h, 6, 1.5, colGold)
	c.poly(colCream, a.x-4, b.y+b.h-0.5, a.x+4, b.y+b.h-0.5, a.x, b.y+b.h+5)
	// 杯子是奶油色，底下墊深色方塊才看得到
	c.roundRect(b.x+4, b.y+4, 22, 22, 4, colPanel2)
	drawCup(c, b.x+15, b.y+24, 17, drinkColors[v.Drink], false)
	c.textMid(b.x+30, b.y+2, 13, "VIP 訂單", 9, darken(colGold, 0.4), alignLeft)
	c.textMid(b.x+30, b.y+14, 13, "+$"+Money(v.Reward), 11, colWallDk, alignLeft)
	// 倒數條
	frac := clampF(v.Remain/sim.VIPLife, 0, 1)
	col := colGreen
	if frac < 0.3 {
		col = colRed
	}
	c.roundRect(b.x+30, b.y+b.h-5, (b.w-34)*frac, 2.5, 1.2, col)
	drawStar(c, b.x+b.w-6, b.y+3, 5, colGold)
}

// clickVIP 處理點擊 VIP；回傳是否點到。
func (g *Game) clickVIP(x, y float64) bool {
	v, ok := g.s.CurrentVIP()
	if !ok || !vipHit(sceneY).has(x, y) {
		return false
	}
	if a, ok := g.sc.actors[v.ID]; !ok || math.Abs(a.x-a.tx) > 1 {
		return true // 還在走進來，先吃掉這次點擊
	}
	switch err := g.s.AcceptVIP(v.ID); {
	case err == nil:
		b := vipBubble(sceneY)
		g.fx.burst(b.x+b.w/2, b.y+b.h/2, 14, colGold, g.sc.time)
		r := vipBubble(0)
		g.sc.floats = append(g.sc.floats, floatText{x: r.x + r.w/2, y: r.y, s: "接單！", col: lighten(colGold, 0.3)})
		g.markDirty()
	case errors.Is(err, sim.ErrVIPNoStock):
		g.showToast("原料不夠，接不了這單：到「庫存」進貨")
	}
	return true
}

// ---- 今日推薦（菜單分頁第一列） ----

// featuredButtons 回傳候選按鈕的位置（列的 y 為 rowY 減捲動）。
func featuredButtons(y float64, n int) []rectF {
	const bw, gap = 92.0, 6.0
	x0 := (W - (float64(n)*bw + float64(n-1)*gap)) / 2
	out := make([]rectF, n)
	for i := range out {
		out[i] = rectF{x0 + float64(i)*(bw+gap), y + 19, bw, 21}
	}
	return out
}

func (g *Game) drawFeaturedRow(c canvas) {
	y := g.rowFrame(c, 0)
	c.roundRect(4, y+2, W-8, rowH-5, 6, withAlpha(colGold, 0.08))
	if g.s.FeaturedActive() {
		d := g.s.Featured
		c.roundRect(8, y+8, 28, 28, 6, colPanel2)
		drawCup(c, 22, y+33, 22, drinkColors[d], false)
		drawStar(c, 32, y+11, 5, colGold)
		c.text(44, y+6, "今日推薦："+sim.Drinks[d].Name, 12, colCream, alignLeft)
		c.text(44, y+24, fmt.Sprintf("今天售價 $%s → $%s · 明天可再選",
			RateText(sim.Drinks[d].Price), RateText(g.s.DrinkPrice(d))), 10, colDim, alignLeft)
		c.roundRect(W-58, y+12, 46, 20, 10, colGold)
		c.textMid(W-35, y+12, 20, "+30%", 11, colBG, alignCenter)
		return
	}
	cands := g.s.FeaturedCandidates()
	if len(cands) == 0 {
		return
	}
	drawStar(c, 15, y+10, 5, colGold)
	c.text(24, y+3, "今日推薦", 11, colGold, alignLeft)
	c.text(76, y+4, "選一種，今天售價 +30%", 10, colDim, alignLeft)
	for i, b := range featuredButtons(y, len(cands)) {
		d := cands[i]
		hot := c.hover(b)
		fill := withAlpha(colGold, 0.18)
		if hot {
			fill = withAlpha(colGold, 0.32)
		}
		c.roundRect(b.x, b.y, b.w, b.h, 5, fill)
		c.roundFrame(b.x, b.y, b.w, b.h, 5, 1, withAlpha(colGold, 0.7))
		c.textMid(b.x+b.w/2, b.y, b.h, sim.Drinks[d].Name, 10, colCream, alignCenter)
	}
}

// clickFeatured 處理今日推薦列的點擊。
func (g *Game) clickFeatured(x, y float64) {
	cands := g.s.FeaturedCandidates()
	if g.s.FeaturedActive() || len(cands) == 0 {
		return
	}
	for i, b := range featuredButtons(rowY(0)-g.scroll, len(cands)) {
		if b.has(x, y) && g.s.ChooseFeatured(cands[i]) == nil {
			g.markDirty()
			g.celebrate(b, 0)
			g.showToast("今日推薦：" + sim.Drinks[cands[i]].Name + "，今天售價 +30%")
		}
	}
}
