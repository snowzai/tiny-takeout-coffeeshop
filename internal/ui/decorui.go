package ui

import (
	"fmt"
	"image/color"
	"math"

	"tinytakeout/internal/sim"
)

// 店面裝飾：店面裡的擺設與「裝飾」分頁（docs/SRS.md §2B.13）。
// 除了霓虹招牌會閃（畫在 drawBoard），其餘都畫進靜態背景快取。

const (
	decorRegister = iota
	decorVase
	decorPaintings
	decorGarland
	decorABoard
	decorPastry
	decorNeon
	decorChandelier
)

var decorPlaces = [...]string{"前櫃台", "前櫃台", "牆面", "牆面上緣", "走道", "前櫃台", "招牌", "吊燈"}

// decorPct 是每件裝飾的收入加成百分比（顯示用）。
var decorPct = int(math.Round(sim.DecorBonus * 100))

var (
	neonPink = rgb(0xFF, 0x5E, 0xA8)
	neonCyan = rgb(0x5E, 0xE6, 0xFF)
	brass    = rgb(0xD9, 0xAE, 0x52)
)

// drawDecorBG 畫已買的裝飾（背景快取用，櫃台與地板已畫好）。
func drawDecorBG(c canvas, oy float64, n int) {
	top := oy + counterTop
	if n > decorRegister {
		drawRegister(c, 64, top)
	}
	if n > decorVase {
		drawVase(c, 192, top)
	}
	if n > decorPaintings {
		drawPainting(c, 64, oy+66, 0)
		drawPainting(c, 256, oy+66, 1)
	}
	if n > decorGarland {
		drawGarland(c, 2, 100, oy+3, 6)
		drawGarland(c, 220, 318, oy+3, 6)
	}
	if n > decorABoard {
		drawABoard(c, 13, oy+197)
	}
	if n > decorPastry {
		drawPastryCase(c, 128, top)
	}
	if n > decorChandelier {
		for _, x := range []float64{60, 260} {
			drawChandelier(c, x, oy, true)
		}
	}
}

// drawRegister 畫收銀機（x 中心、bottom 底部）。
func drawRegister(c canvas, x, bottom float64) {
	body := rgb(0x5A, 0x5E, 0x6A)
	c.roundRect(x-9, bottom-9, 18, 9, 1.5, body)
	c.rect(x-9, bottom-2.5, 18, 2.5, darken(body, 0.3))
	for i := 0; i < 3; i++ {
		for j := 0; j < 2; j++ {
			c.rect(x-6+float64(i)*4, bottom-7.5+float64(j)*2.5, 2.5, 1.5, lighten(body, 0.45))
		}
	}
	c.rect(x-1, bottom-12, 2, 3.5, darken(body, 0.2))
	c.roundRect(x-6, bottom-17, 12, 6, 1.2, rgb(0x2A, 0x2C, 0x32))
	c.rect(x-4.5, bottom-15.5, 9, 3, rgb(0x7F, 0xD9, 0xA0))
}

// drawVase 畫插花的花瓶。
func drawVase(c canvas, x, bottom float64) {
	stem := rgb(0x4E, 0x8A, 0x46)
	c.line(x, bottom-8, x-4, bottom-18, 1, stem)
	c.line(x, bottom-8, x+1, bottom-20, 1, stem)
	c.line(x, bottom-8, x+5, bottom-17, 1, stem)
	petals := []color.RGBA{rgb(0xF2, 0x7A, 0x9A), rgb(0xF5, 0xD0, 0x4A), rgb(0xE8, 0x9A, 0xD8)}
	for i, f := range [][2]float64{{-4, -18}, {1, -20}, {5, -17}} {
		c.circle(x+f[0], bottom+f[1], 2.6, petals[i])
		c.circle(x+f[0], bottom+f[1], 1, rgb(0xFF, 0xF4, 0xD0))
	}
	vase := rgb(0x4F, 0x8F, 0xD9)
	c.ellipse(x, bottom-4, 5, 4, vase)
	c.rect(x-2.5, bottom-10, 5, 4, vase)
	c.rect(x-3.5, bottom-10.5, 7, 1.5, lighten(vase, 0.25))
	c.rect(x-3, bottom-5, 1.2, 3, withAlpha(rgb(0xFF, 0xFF, 0xFF), 0.35))
}

// drawPainting 畫一幅掛畫（x、y 為中心）；kind 0 風景、1 咖啡杯。
func drawPainting(c canvas, x, y float64, kind int) {
	c.roundRect(x-10, y-8, 20, 16, 1.5, rgb(0x8A, 0x5A, 0x2E))
	c.roundFrame(x-10, y-8, 20, 16, 1.5, 1, brass)
	if kind == 0 {
		c.rect(x-8, y-6, 16, 12, rgb(0xA8, 0xD4, 0xE8))
		c.circle(x+4, y-2, 2.2, rgb(0xF8, 0xD8, 0x6A))
		c.poly(rgb(0x6E, 0xA8, 0x5E), x-8, y+6, x-8, y+1, x-3, y-2, x+2, y+2, x+8, y, x+8, y+6)
		return
	}
	c.rect(x-8, y-6, 16, 12, rgb(0xF2, 0xE4, 0xCC))
	c.poly(colCream, x-4, y-2, x+3, y-2, x+2, y+4, x-3, y+4)
	c.rect(x-4, y-1, 7, 2.5, rgb(0x8A, 0x5A, 0x34))
	c.ring(x+4, y+1, 1.6, 0.8, colCream)
	c.line(x-2, y-5, x-1.5, y-3.5, 0.8, withAlpha(rgb(0x8A, 0x5A, 0x34), 0.6))
	c.line(x+1, y-5, x+0.5, y-3.5, 0.8, withAlpha(rgb(0x8A, 0x5A, 0x34), 0.6))
}

// drawGarland 畫一串下垂的三角彩旗（x0..x1，y 為繩子兩端高度，sag 為中間下垂量）。
func drawGarland(c canvas, x0, x1, y, sag float64) {
	cols := []color.RGBA{rgb(0xE5, 0x5A, 0x4E), colGold, rgb(0x5F, 0xA8, 0x5A), rgb(0x4F, 0x8F, 0xD9)}
	at := func(x float64) float64 {
		u := (x-x0)/(x1-x0)*2 - 1
		return y + sag*(1-u*u)
	}
	for x := x0; x < x1; x += 4 {
		nx := math.Min(x+4, x1)
		c.line(x, at(x), nx, at(nx), 0.8, rgb(0x3A, 0x2A, 0x20))
	}
	for i, x := 0, x0+5; x < x1-4; i, x = i+1, x+9 {
		yy := at(x)
		c.poly(cols[i%len(cols)], x-3.5, yy, x+3.5, at(x+3.5), x, yy+7)
	}
}

// drawABoard 畫立在走道上的黑板菜單（x 中心、bottom 地面）。
func drawABoard(c canvas, x, bottom float64) {
	wood := rgb(0x9A, 0x6A, 0x3E)
	c.line(x-7, bottom-26, x-10, bottom, 1.5, darken(wood, 0.2))
	c.line(x+7, bottom-26, x+10, bottom, 1.5, darken(wood, 0.2))
	c.roundRect(x-9, bottom-28, 18, 22, 1.5, wood)
	c.rect(x-7.5, bottom-26.5, 15, 19, rgb(0x2E, 0x3A, 0x34))
	chalk := withAlpha(colCream, 0.85)
	c.textMid(x, bottom-27, 8, "MENU", 6, chalk, alignCenter)
	for i := 0; i < 3; i++ {
		y := bottom - 17 + float64(i)*3.5
		c.rect(x-5.5, y, 6, 1, withAlpha(colCream, 0.6))
		c.rect(x+2.5, y, 3, 1, withAlpha(colGold, 0.7))
	}
	c.ellipse(x, bottom, 10, 1.5, withAlpha(rgb(0, 0, 0), 0.15))
}

// drawPastryCase 畫玻璃甜點櫃。
func drawPastryCase(c canvas, x, bottom float64) {
	c.roundRect(x-13, bottom-3, 26, 3, 1, rgb(0x6A, 0x46, 0x2C))
	c.roundRect(x-12, bottom-17, 24, 14, 2, withAlpha(rgb(0xE8, 0xF4, 0xF4), 0.3))
	c.roundFrame(x-12, bottom-17, 24, 14, 2, 1, withAlpha(rgb(0xF4, 0xFA, 0xFA), 0.75))
	c.rect(x-11, bottom-10, 22, 0.8, withAlpha(rgb(0xF4, 0xFA, 0xFA), 0.6))
	// 上層：可頌、馬卡龍
	c.ellipse(x-6, bottom-12.5, 4, 2, rgb(0xE0, 0xA8, 0x50))
	c.ellipse(x-6, bottom-13, 3, 1.2, rgb(0xF0, 0xC8, 0x78))
	for i, col := range []color.RGBA{rgb(0xF2, 0x9A, 0xB4), rgb(0xA8, 0xD8, 0x9A), rgb(0xF5, 0xD0, 0x4A)} {
		c.circle(x+2+float64(i)*3.5, bottom-12.5, 1.6, col)
	}
	// 下層：蛋糕切片
	for i := 0; i < 3; i++ {
		bx := x - 9 + float64(i)*7
		c.poly(rgb(0xF6, 0xE6, 0xC8), bx, bottom-4, bx+5, bottom-4, bx+5, bottom-8, bx, bottom-6)
		c.rect(bx, bottom-6.2, 5, 1, rgb(0xC8, 0x5A, 0x6A))
	}
	c.line(x-10, bottom-16, x-6, bottom-11, 1, withAlpha(rgb(0xFF, 0xFF, 0xFF), 0.4))
}

// drawChandelier 畫金色吊燈（取代吊燈；x 中心、oy 天花板）。glow 表示畫光暈。
func drawChandelier(c canvas, x, oy float64, glow bool) {
	if glow {
		for i, r := range []float64{40, 30, 20, 12} {
			c.circle(x, oy+17, r, withAlpha(colGold, 0.03+0.02*float64(i)))
		}
	}
	c.line(x, oy, x, oy+10, 1, brass)
	c.ellipse(x, oy+15, 9, 2, brass)
	c.poly(darken(brass, 0.15), x-3, oy+10, x+3, oy+10, x+1.5, oy+15, x-1.5, oy+15)
	for _, dx := range []float64{-8, 0, 8} {
		c.rect(x+dx-1, oy+11, 2, 4, colCream)
		c.circle(x+dx, oy+10, 1.6, lighten(colGold, 0.5))
	}
	c.circle(x, oy+18, 1.4, brass)
}

// drawNeonFrame 畫招牌外的霓虹框（t 用來閃爍）。
func drawNeonFrame(c canvas, x, y, w, h, t float64) {
	pulse := 0.5 + 0.5*math.Sin(t*2.2)
	c.roundRect(x-5, y-4, w+10, h+8, 7, withAlpha(neonPink, 0.1+0.08*pulse))
	c.roundFrame(x-3, y-2, w+6, h+4, 5, 1.6, withAlpha(neonPink, 0.75+0.25*pulse))
	c.roundFrame(x-1.2, y-0.5, w+2.4, h+1, 3.5, 0.8, withAlpha(neonCyan, 0.55+0.3*(1-pulse)))
}

// drawDecorIcon 在 28×28 圖示框（左上 bx, by）裡畫第 i 件裝飾的縮圖。
func drawDecorIcon(c canvas, i int, bx, by, t float64) {
	cx, bottom := bx+14, by+25
	switch i {
	case decorRegister:
		drawRegister(c, cx, bottom)
	case decorVase:
		drawVase(c, cx, bottom)
	case decorPaintings:
		drawPainting(c, cx, by+14, 0)
	case decorGarland:
		drawGarland(c, bx+2, bx+26, by+7, 5)
	case decorABoard:
		drawABoard(c, cx, bottom+1)
	case decorPastry:
		drawPastryCase(c, cx, bottom-2)
	case decorNeon:
		c.roundRect(bx+6, by+9, 16, 10, 2, rgb(0x22, 0x18, 0x12))
		drawNeonFrame(c, bx+6, by+9, 16, 10, t)
	case decorChandelier:
		drawChandelier(c, cx, by+2, false)
	}
}

// ---- 裝飾分頁：第 0 列是總覽，第 i+1 列是第 i 件 ----

func (g *Game) decorAffordable() bool {
	i, ok := g.s.NextDecor()
	return ok && sim.Decors[i].Cost <= g.s.Money
}

func (g *Game) drawDecorTab(c canvas) {
	y := g.rowFrame(c, 0)
	c.roundRect(4, y+2, W-8, rowH-5, 6, withAlpha(colGold, 0.08))
	n := g.s.DecorOwned
	c.text(12, y+5, fmt.Sprintf("店面裝飾 %d / %d", n, len(sim.Decors)), 12, colGold, alignLeft)
	c.text(12, y+22, fmt.Sprintf("每件收入 +%d%%，依序購買", decorPct), 10, colDim, alignLeft)
	c.roundRect(W-70, y+12, 58, 20, 10, withAlpha(colGold, 0.85))
	c.textMid(W-41, y+12, 20, fmt.Sprintf("收入 +%d%%", int(math.Round((g.s.DecorMult()-1)*100))), 11, colBG, alignCenter)

	for i, d := range sim.Decors {
		y := g.rowFrame(c, i+1)
		owned := i < n
		c.roundRect(8, y+8, 28, 28, 6, colPanel2)
		drawDecorIcon(c, i, 8, y+8, g.sc.time)
		if !owned {
			c.roundRect(8, y+8, 28, 28, 6, withAlpha(colPanel2, 0.55))
		}
		nameCol := colCream
		if !owned && i != n {
			nameCol = colDim
		}
		c.text(44, y+6, d.Name, 12, nameCol, alignLeft)
		c.text(44, y+24, fmt.Sprintf("收入 +%d%% · %s", decorPct, decorPlaces[i]), 10, colDim, alignLeft)
		b := rowButton(y)
		switch {
		case owned:
			c.roundFrame(b.x+0.5, b.y+0.5, b.w-1, b.h-1, 4, 1, withAlpha(colGreen, 0.6))
			c.textMid(b.x+b.w/2, b.y, b.h, "✓ 已擺放", 11, colGreen, alignCenter)
		case i == n:
			ok := d.Cost <= g.s.Money
			c.buttonFill(b, "$"+Money(d.Cost), 11, ok, ok, g.s.Money/d.Cost)
		default:
			c.roundRect(b.x, b.y, b.w, b.h, 4, colPanel)
			c.textMid(b.x+b.w/2, b.y, b.h, "需先買"+sim.Decors[i-1].Name, 9, colMuted, alignCenter)
		}
	}
}

func (g *Game) clickDecor(x, y float64) {
	i, ok := g.s.NextDecor()
	if !ok {
		return
	}
	if b := rowButton(rowY(i+1) - g.scroll); b.has(x, y) {
		if err := g.s.BuyDecor(); err == nil {
			g.markDirty()
			g.celebrate(b, i+1)
			g.showToast("店面多了「" + sim.Decors[i].Name + "」，收入 +3%")
		}
	}
}
