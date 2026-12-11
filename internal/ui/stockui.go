package ui

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"tinytakeout/internal/sim"
)

// 「庫存」分頁：倉庫資訊、三種原料的存量、進貨按鈕（docs/SRS.md §2B.10、§3）。

const (
	stockHeadY = listY + 4
	stockRowY  = listY + 28
	stockRowH  = 34.0
)

var rRestock = rectF{16, stockRowY + 3*stockRowH + 6, W - 32, 32}

// stockStatus 每個 tick 算一次，繪圖與提示共用。
type stockStatus struct {
	ready     bool
	open, low bool
	seconds   float64 // 預估還能營業幾秒
}

// updateStock 更新庫存狀態；狀態變化時跳提示（第一次只記錄，不提示）。
func (g *Game) updateStock() {
	now := stockStatus{ready: true, open: g.s.Open()}
	if now.open {
		now.seconds = g.s.StockSeconds()
		now.low = now.seconds < sim.StockLowSeconds
	}
	prev := g.stock
	g.stock = now
	if !prev.ready {
		return
	}
	switch {
	case prev.open && !now.open:
		g.showToast("原料用完，暫停營業：到「庫存」進貨")
		g.logf("庫存：原料用完，休息中")
	case now.low && !prev.low && prev.open:
		g.showToast("原料快用完了，記得進貨")
	}
}

// restock 是「進貨」按鈕。
func (g *Game) restock() {
	kind, cost, err := g.s.Restock()
	if err != nil {
		return // 按鈕本來就顯示為停用
	}
	g.markDirty()
	g.fx.burst(rRestock.x+rRestock.w/2, rRestock.y+rRestock.h/2, 12, colGold, g.sc.time)
	g.moneyPulse = 0.35
	switch kind {
	case sim.RestockFull:
		g.showToast(fmt.Sprintf("已進貨補滿，花費 $%s", Money(cost)))
	case sim.RestockPartial:
		g.showToast(fmt.Sprintf("錢不夠補滿，先補一部分（$%s）", Money(cost)))
	case sim.RestockEmergency:
		g.showToast("供應商先送來一些原料，趕快開店賺錢吧")
	}
	g.updateStock()
}

func (g *Game) drawStock(c canvas) {
	s := g.s
	limit := s.StockCap()
	// 標題列：倉庫等級、上限、預估可營業時間
	c.textMid(16, stockHeadY, 20, fmt.Sprintf("倉庫 Lv%d · 每種上限 %s 份", s.WarehouseLv, Money(limit)), 11, colDim, alignLeft)
	status, col := "", colCream
	switch {
	case !g.stock.open:
		status, col = "休息中", colRed
	case g.stock.seconds >= 24*3600-1:
		status = "可營業超過 1 天"
	default:
		status = "約可營業 " + DurationText(time.Duration(g.stock.seconds*float64(time.Second)))
		if g.stock.low {
			col = rgb(0xF0, 0x9A, 0x50)
		}
	}
	c.textMid(W-16, stockHeadY, 20, status, 11, col, alignRight)

	prices := s.UnitPrices()
	for i := sim.Ingredient(0); i < sim.NumIngredients; i++ {
		y := stockRowY + float64(i)*stockRowH
		used := s.Uses(i)
		v := s.Stock[i]
		frac := v / limit
		c.roundRect(8, y+3, 28, 28, 6, colPanel2)
		drawIngredient(c, i, 22, y+17, used)
		nameCol := colCream
		if !used {
			nameCol = colMuted
		}
		c.text(44, y+2, sim.IngredientNames[i], 12, nameCol, alignLeft)
		detail := fmt.Sprintf("每份 $%s", priceText(prices[i]))
		if !used {
			detail = "目前菜單用不到"
		}
		c.text(110, y+4, detail, 10, colMuted, alignLeft)
		c.text(W-16, y+2, fmt.Sprintf("%s / %s", Money(math.Floor(v)), Money(limit)), 11, nameCol, alignRight)
		// 存量條：充足綠、偏低橘、見底紅
		bar := colGreen
		switch {
		case frac < 0.1:
			bar = colRed
		case frac < 0.3:
			bar = rgb(0xF0, 0x9A, 0x50)
		}
		if !used {
			bar = colGray
		}
		c.roundRect(44, y+21, W-60, 6, 3, colPanel2)
		if frac > 0 {
			c.roundRect(44, y+21, math.Max(6, (W-60)*frac), 6, 3, bar)
		}
	}

	// 進貨按鈕
	kind, cost, err := s.RestockPlan()
	b := rRestock
	switch {
	case err == sim.ErrStockFull:
		c.roundRect(b.x, b.y, b.w, b.h, 4, colPanel2)
		c.textMid(b.x+b.w/2, b.y, b.h, "倉庫已滿", 12, colDim, alignCenter)
	case err != nil:
		c.buttonFill(b, fmt.Sprintf("進貨補滿 $%s（金錢不足）", Money(cost)), 12, false, false, s.Money/cost)
	case kind == sim.RestockFull:
		c.button(b, fmt.Sprintf("進貨補滿  $%s", Money(cost)), 12, true, true)
	case kind == sim.RestockPartial:
		c.button(b, fmt.Sprintf("錢不夠，先補一部分  $%s", Money(cost)), 12, true, false)
	case kind == sim.RestockEmergency:
		c.button(b, "緊急進貨（免費）", 12, true, true)
	}
}

// priceText 顯示單價：小於 10 時留兩位小數。
func priceText(v float64) string {
	if v < 10 {
		return fmt.Sprintf("%.2f", v)
	}
	return Money(v)
}

// drawIngredient 畫原料圖示，(x, cy) 是中心。
func drawIngredient(c canvas, i sim.Ingredient, x, cy float64, used bool) {
	dim := func(col color.RGBA) color.RGBA {
		if used {
			return col
		}
		return mix(col, colGray, 0.7)
	}
	switch i {
	case sim.Beans: // 兩顆咖啡豆
		for k, off := range []float64{-4, 4} {
			bx, by := x+off, cy+float64(k)*2-1
			c.ellipse(bx, by, 4.2, 6, dim(rgb(0x6B, 0x42, 0x26)))
			c.line(bx-0.8, by-4, bx+0.8, by+4, 1.2, dim(rgb(0x3A, 0x22, 0x14)))
		}
	case sim.Milk: // 牛奶紙盒
		body := dim(rgb(0xF4, 0xF1, 0xEA))
		c.poly(body, x-6, cy-4, x, cy-10, x+6, cy-4)
		c.roundRect(x-6, cy-4, 12, 14, 1.5, body)
		c.rect(x-6, cy+1, 12, 4, dim(rgb(0x4F, 0x8F, 0xD9)))
		c.rect(x-1, cy-12, 2, 3, body)
	case sim.Cups:
		drawCup(c, x, cy+10, 20, dim(rgb(0x8B, 0x5E, 0x3C)), false)
	}
}
