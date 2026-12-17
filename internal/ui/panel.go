package ui

import (
	"fmt"
	"image/color"
	"math"
	"time"

	"tinytakeout/internal/sim"
)

const (
	titleButtonsX = 238.0
	tabUpgrade    = 0
	tabMenu       = 1
	tabStock      = 2
	tabQuest      = 3
	tabDecor      = 4
	tabStats      = 5
)

var (
	rPin       = rectF{240, 2, 24, 20}
	rMiniBtn   = rectF{266, 2, 24, 20}
	rClose     = rectF{292, 2, 24, 20}
	rChip      = rectF{cardX + cardW - 118, cardY + cardH - 25, 110, 18}
	rSettings  = rectF{262, bottomY + 3, 52, 18}
	tabNames   = []string{"升級", "菜單", "庫存", "任務", "裝飾", "統計"}
	qtyOptions = []sim.BuyQty{sim.BuyOne, sim.BuyTen, sim.BuyMax}
	qtyNames   = []string{"×1", "×10", "Max"}
)

func tabRect(i int) rectF {
	w := W / float64(len(tabNames))
	return rectF{float64(i) * w, tabsY, w, 24}
}
func qtyRect(i int) rectF       { return rectF{50 + float64(i)*44, bottomY + 3, 40, 18} }
func rowY(i int) float64        { return listY + float64(i)*rowH }
func rowButton(y float64) rectF { return rectF{224, y + 7, 88, 30} }

var upgradeNames = map[sim.UpgradeID]string{
	sim.UpgradeMachine:   "咖啡機",
	sim.UpgradeStaff:     "員工",
	sim.UpgradeMarketing: "行銷",
	sim.UpgradePricing:   "定價",
	sim.UpgradeQueue:     "候位區",
	sim.UpgradeWarehouse: "倉庫",
}

var upgradeTints = map[sim.UpgradeID]color.RGBA{
	sim.UpgradeMachine:   rgb(0x7A, 0x86, 0x96),
	sim.UpgradeStaff:     rgb(0x4E, 0x9A, 0x6A),
	sim.UpgradeMarketing: rgb(0x4F, 0x8F, 0xD9),
	sim.UpgradePricing:   rgb(0xD9, 0xA0, 0x3C),
	sim.UpgradeQueue:     rgb(0x9A, 0x72, 0xC9),
	sim.UpgradeWarehouse: rgb(0xA8, 0x7A, 0x4E),
}

var upgradeIcons = map[sim.UpgradeID]string{
	sim.UpgradeMachine: "機", sim.UpgradeStaff: "員", sim.UpgradeMarketing: "客",
	sim.UpgradePricing: "價", sim.UpgradeQueue: "位", sim.UpgradeWarehouse: "倉",
}

// effectText 回傳「目前 → 下一級」的效果說明。
func effectText(s *sim.State, id sim.UpgradeID) string {
	lv, max := s.Level(id)
	cur, next := "", ""
	switch id {
	case sim.UpgradeMachine:
		cur, next = fmt.Sprintf("速度 ×%.2f", sim.Speed(lv)), fmt.Sprintf("×%.2f", sim.Speed(lv+1))
	case sim.UpgradeStaff:
		cur, next = fmt.Sprintf("咖啡師 %d 位", 1+lv), fmt.Sprintf("%d 位", 2+lv)
	case sim.UpgradeMarketing:
		cur, next = fmt.Sprintf("來客 %.2f/秒", sim.Lambda(lv)), fmt.Sprintf("%.2f", sim.Lambda(lv+1))
	case sim.UpgradePricing:
		cur, next = fmt.Sprintf("售價 ×%.2f", sim.PriceMult(lv)), fmt.Sprintf("×%.2f", sim.PriceMult(lv+1))
	case sim.UpgradeQueue:
		cur, next = fmt.Sprintf("候位 %d 人", sim.BaseQueueCap+lv), fmt.Sprintf("%d 人", sim.BaseQueueCap+lv+1)
	case sim.UpgradeWarehouse:
		cur, next = fmt.Sprintf("每種原料 %s 份", Money(sim.WarehouseCap(lv))), Money(sim.WarehouseCap(lv+1))
	}
	if lv >= max {
		return cur
	}
	return cur + " → " + next
}

func (g *Game) buyQty() sim.BuyQty { return sim.BuyQty(g.s.Settings.BuyQty) }

// anyAffordable 用於分頁與迷你條的提示點。
func (g *Game) anyAffordable() (upgrade, menu bool) {
	for _, id := range sim.Upgrades {
		if _, err := g.s.Quote(id, sim.BuyOne); err == nil {
			upgrade = true
			break
		}
	}
	if n := g.s.DrinksUnlocked; n < len(sim.Drinks) && sim.Drinks[n].Unlock <= g.s.Money {
		menu = true
	}
	if g.s.NeedFeatured() {
		menu = true
	}
	return
}

func (g *Game) rowCount() int {
	switch g.tab {
	case tabUpgrade:
		return len(sim.Upgrades)
	case tabMenu:
		return len(sim.Drinks) + 1 // 第一列是今日推薦
	case tabQuest:
		return len(g.s.Quests) + 1 // 最後一列是全完成加成
	case tabDecor:
		return len(sim.Decors) + 1 // 第一列是總覽
	}
	return 0
}

func (g *Game) maxScroll() float64 {
	return math.Max(0, float64(g.rowCount())*rowH-listH)
}

func (g *Game) scrollBy(d float64) {
	g.scroll = clampF(g.scroll+d, 0, g.maxScroll())
}

// ---- 繪製 ----

func (g *Game) drawTitle(c canvas) {
	c.rect(0, 0, W, titleH, colPanel2)
	c.rect(0, titleH-1, W, 1, withAlpha(rgb(0, 0, 0), 0.3))
	drawCup(c, 14, 20, 15, rgb(0x6A, 0x40, 0x22), false)
	c.textMid(26, 0, titleH, "Tiny Takeout 咖啡外帶", 12, colCream, alignLeft)
	if !g.win.Supported() {
		return
	}
	x, y := g.cursor()
	for _, r := range []rectF{rPin, rMiniBtn, rClose} {
		if r.has(x, y) && g.dialog == nil {
			bg := colLine
			if r == rClose {
				bg = withAlpha(colRed, 0.85)
			}
			c.roundRect(r.x, r.y, r.w, r.h, 4, bg)
		}
	}
	// 置頂圖示：圖釘
	pin := colMuted
	if g.s.Settings.Pinned {
		pin = colGold
	}
	cx, cy := rPin.x+rPin.w/2, rPin.y+rPin.h/2
	c.circle(cx, cy-3, 4, pin)
	c.line(cx, cy, cx, cy+7, 2, pin)
	// 迷你
	c.line(rMiniBtn.x+7, rMiniBtn.y+13, rMiniBtn.x+17, rMiniBtn.y+13, 2, colCream)
	// 關閉
	c.line(rClose.x+7, rClose.y+5, rClose.x+17, rClose.y+15, 2, colCream)
	c.line(rClose.x+17, rClose.y+5, rClose.x+7, rClose.y+15, 2, colCream)
}

// 金額卡片：深色圓角卡片疊在店面上緣（點陣世界地圖是圖集裡的 card）。
const (
	cardX, cardY = 6.0, statusY + 2.0
	cardW, cardH = 308.0, 52.0
)

var (
	cardInk  = rgb(0xE6, 0xD8, 0xC6)
	cardDim  = rgb(0xA8, 0x98, 0x86)
	cardPill = rgb(0x33, 0x28, 0x1F)
)

// drawStatus 畫金額卡片：左上店名（尖峰 / 休息時改成狀態），右上每秒收入，中間大字餘額，右下升級建議。
func (g *Game) drawStatus(c canvas) {
	t := g.sc.time
	c.roundRect(cardX+1, cardY+3, cardW, cardH, 10, withAlpha(rgb(0x1A, 0x0E, 0x06), 0.28)) // 影子
	loadSceneSprites().card.draw(c, cardX, cardY, false, 1)

	remain, rush := g.s.Rush()
	head, headCol := "**** TINY TAKEOUT", cardDim
	switch {
	case !g.s.Open():
		head, headCol = "休息中 · 等待進貨", lighten(colRed, 0.35)
	case rush:
		head = "上班尖峰 ×2.5  " + ClockText(remain)
		headCol = mix(lighten(colRed, 0.35), colGold, 0.5+0.5*math.Sin(t*6))
	}
	c.textMid(cardX+12, cardY+4, 14, head, 9, headCol, alignLeft)

	r := g.s.Rate()
	rate := "+" + RateText(r.PerSecond) + "/s"
	if remain, boost := g.s.Boost(); boost {
		c.roundRect(cardX+cardW-118, cardY+5, 110, 13, 6.5, cardPill)
		c.textMid(cardX+cardW-14, cardY+5, 13, rate+"  ×2 "+ClockText(remain), 9, colGold, alignRight)
	} else {
		c.textMid(cardX+cardW-12, cardY+4, 14, rate, 10, cardInk, alignRight)
	}

	// 餘額：買東西時金幣放大、字變亮；字級不做動畫（每個字級都要另建字形快取）
	pulse := 0.0
	if g.moneyPulse > 0 {
		pulse = math.Sin(g.moneyPulse / 0.35 * math.Pi)
	}
	c.textMid(cardX+12, cardY+18, 12, "餘額：", 8, cardDim, alignLeft)
	drawCoin(c, cardX+19, cardY+38, 6+pulse*1.5)
	c.textMid(cardX+29, cardY+28, 20, Money(g.s.Money), 17, mix(cardInk, colGold, 0.35+pulse*0.65), alignLeft)

	label, col := "全部升級完成", colGreenDk
	switch {
	case !g.stock.open:
		label, col = "休息中：請進貨", colRed
	case g.stock.low:
		label, col = "庫存不足：進貨", rgb(0xD9, 0x80, 0x3C)
	default:
		if id, ok := g.s.Suggest(); ok {
			label, col = "升級建議："+upgradeNames[id], darken(upgradeTints[id], 0.1)
		}
	}
	if c.hover(rChip) {
		col = lighten(col, 0.12)
	}
	c.roundRect(rChip.x, rChip.y, rChip.w, rChip.h, rChip.h/2, withAlpha(col, 0.9))
	c.textMid(rChip.x+rChip.w/2, rChip.y, rChip.h, label, 10, colCream, alignCenter)
}

func (g *Game) drawTabs(c canvas) {
	up, menu := g.anyAffordable()
	dots := []bool{up, menu, !g.stock.open || g.stock.low, g.s.QuestClaimable() > 0, g.decorAffordable(), false}
	dotCols := []color.RGBA{colGreen, colGreen, colRed, colGold, colGreen, colGreen}
	for i, name := range tabNames {
		r := tabRect(i)
		bg, fg := colPanel, colDim
		if i == g.tab {
			bg, fg = colPanel2, colCream
		}
		c.rect(r.x, r.y, r.w, r.h, colPanel)
		if i == g.tab {
			c.fillRound(r.x+2, r.y+2, r.w-4, r.h-2, [4]float64{5, 5, 0, 0}, bg)
			c.roundRect(r.x+r.w/2-18, r.y+r.h-3, 36, 3, 1.5, colGold)
		} else if c.hover(r) {
			fg = colCream
		}
		c.textMid(r.x+r.w/2, r.y, r.h, name, 12, fg, alignCenter)
		if dots[i] {
			c.circle(r.x+r.w/2+20, r.y+8, 3.5, withAlpha(dotCols[i], 0.35))
			c.circle(r.x+r.w/2+20, r.y+8, 2.5, dotCols[i])
		}
	}
}

func (g *Game) drawList(c canvas) {
	c.rect(0, listY, W, listH, colBG)
	clip := c.dst.SubImage(imageRect(0, listY*c.k, W*c.k, (listY+listH)*c.k))
	lc := c
	lc.dst = asImage(clip)
	if c.my < listY || c.my >= listY+listH {
		lc.mx, lc.my = -1, -1
	}
	switch g.tab {
	case tabUpgrade:
		for i, id := range sim.Upgrades {
			g.drawUpgradeRow(lc, i, id)
		}
	case tabMenu:
		g.drawFeaturedRow(lc)
		for i := range sim.Drinks {
			g.drawDrinkRow(lc, i)
		}
	case tabStock:
		g.drawStock(lc)
	case tabQuest:
		g.drawQuests(lc)
	case tabDecor:
		g.drawDecorTab(lc)
	case tabStats:
		g.drawStats(lc)
	}
	if ms := g.maxScroll(); ms > 0 {
		h := listH * listH / (listH + ms)
		y := listY + (listH-h)*g.scroll/ms
		c.rect(W-3, y, 2, h, colLine)
	}
}

func (g *Game) rowFrame(c canvas, i int) float64 {
	y := rowY(i) - g.scroll
	if g.glowT > 0 && g.glowRow == i && g.tab != tabStats {
		c.rect(0, y, W, rowH-1, withAlpha(colGold, 0.22*g.glowT/0.45))
	}
	if c.hover(rectF{0, y, W, rowH}) {
		c.rect(0, y, W, rowH-1, withAlpha(colCream, 0.03))
	}
	c.rect(8, y+rowH-1, W-16, 1, colPanel)
	return y
}

func (g *Game) drawUpgradeRow(c canvas, i int, id sim.UpgradeID) {
	y := g.rowFrame(c, i)
	if g.flashT > 0 && g.flash == id && int(g.flashT*6)%2 == 0 {
		c.rect(0, y, W, rowH-1, withAlpha(colGold, 0.18))
	}
	tint := upgradeTints[id]
	c.roundRect(8, y+8, 28, 28, 6, darken(tint, 0.45))
	c.roundRect(8, y+8, 28, 26, 6, darken(tint, 0.15))
	c.textMid(22, y+7, 28, upgradeIcons[id], 13, colCream, alignCenter)
	lv, max := g.s.Level(id)
	c.text(44, y+5, upgradeNames[id], 12, colCream, alignLeft)
	if id != sim.UpgradeStaff {
		c.text(44+float64(len([]rune(upgradeNames[id])))*12+6, y+7, fmt.Sprintf("Lv%d", lv), 10, lighten(tint, 0.35), alignLeft)
	}
	c.text(44, y+22, effectText(g.s, id), 10, colDim, alignLeft)
	// 等級進度條
	c.roundRect(44, y+37, 160, 2.5, 1.2, colPanel2)
	if lv > 0 {
		c.roundRect(44, y+37, 160*float64(lv)/float64(max), 2.5, 1.2, tint)
	}

	b := rowButton(y)
	if lv >= max {
		c.roundRect(b.x, b.y, b.w, b.h, 4, colPanel2)
		c.textMid(b.x+b.w/2, b.y, b.h, "MAX", 12, colGold, alignCenter)
		return
	}
	q, err := g.s.Quote(id, g.buyQty())
	label := "$" + Money(q.Cost)
	if q.Levels > 1 {
		label = fmt.Sprintf("+%d  $%s", q.Levels, Money(q.Cost))
	}
	fill := -1.0
	if err != nil && q.Cost > 0 {
		fill = g.s.Money / q.Cost
	}
	c.buttonFill(b, label, 11, err == nil, err == nil, fill)
}

// drawDrinkRow 畫第 i 種飲品（菜單分頁第 i+1 列，第 0 列是今日推薦）。
func (g *Game) drawDrinkRow(c canvas, i int) {
	y := g.rowFrame(c, i+1)
	d := sim.Drinks[i]
	unlocked := i < g.s.DrinksUnlocked
	c.roundRect(8, y+8, 28, 28, 6, colPanel2)
	drawCup(c, 22, y+33, 22, drinkColors[i], !unlocked)
	nameCol := colCream
	if !unlocked {
		nameCol = colDim
	}
	c.text(44, y+6, d.Name, 12, nameCol, alignLeft)
	price := "售價 $" + Money(d.Price)
	if g.s.FeaturedActive() && g.s.Featured == sim.DrinkID(i) {
		tx := 44 + float64(len([]rune(d.Name)))*12 + 6
		c.roundRect(tx, y+7, 30, 14, 7, colGold)
		c.textMid(tx+15, y+7, 14, "推薦", 9, colBG, alignCenter)
		price = "售價 $" + RateText(g.s.DrinkPrice(sim.DrinkID(i))) + "（+30%）"
	}
	c.text(44, y+24, fmt.Sprintf("%s · 製作 %g 秒", price, d.Prep), 10, colDim, alignLeft)
	b := rowButton(y)
	switch {
	case unlocked:
		c.roundFrame(b.x+0.5, b.y+0.5, b.w-1, b.h-1, 4, 1, withAlpha(colGreen, 0.6))
		c.textMid(b.x+b.w/2, b.y, b.h, "✓ 已上架", 11, colGreen, alignCenter)
	case i == g.s.DrinksUnlocked:
		ok := d.Unlock <= g.s.Money
		c.buttonFill(b, "$"+Money(d.Unlock), 11, ok, ok, g.s.Money/d.Unlock)
	default:
		c.roundRect(b.x, b.y, b.w, b.h, 4, colPanel)
		c.textMid(b.x+b.w/2, b.y, b.h, "需先解鎖"+sim.Drinks[i-1].Name, 9, colMuted, alignCenter)
	}
}

func (g *Game) drawStats(c canvas) {
	st := g.s.Stats
	lines := [][2]string{
		{"累計收入", "$" + Money(st.TotalEarned)},
		{"服務客人", Money(float64(st.CustomersServed)) + " 位"},
		{"流失客人", Money(float64(st.CustomersLost)) + " 位"},
		{"累計小費", "$" + Money(st.TipsCollected)},
		{"VIP 訂單", fmt.Sprintf("%s 單 · $%s", Money(float64(st.VIPServed)), Money(st.VIPEarned))},
		{"完成任務", Money(float64(st.QuestsDone)) + " 個"},
		{"離線收益", "$" + Money(st.OfflineEarned)},
		{"進貨支出", "$" + Money(st.RestockSpent)},
		{"遊玩時間", DurationText(time.Duration(st.PlaySeconds * float64(time.Second)))},
	}
	r := g.s.Rate()
	lines = append(lines, [2]string{"來客 / 產能", fmt.Sprintf("%.2f / %.2f 杯每秒", r.Lambda, r.Mu)})
	for i, ln := range lines {
		y := listY + 3 + float64(i)*17
		if i%2 == 0 {
			c.roundRect(8, y-1, W-16, 16, 4, withAlpha(colPanel, 0.7))
		}
		c.textMid(16, y-1, 16, ln[0], 11, colDim, alignLeft)
		c.textMid(W-16, y-1, 16, ln[1], 11, colCream, alignRight)
	}
}

func (g *Game) drawBottom(c canvas) {
	c.rect(0, bottomY, W, 24, colPanel)
	c.rect(0, bottomY, W, 1, withAlpha(rgb(0, 0, 0), 0.25))
	c.textMid(8, bottomY, 24, "購買", 11, colDim, alignLeft)
	// 數量切換：分段按鈕
	seg := rectF{qtyRect(0).x - 2, bottomY + 2, qtyRect(len(qtyNames)-1).x + qtyRect(0).w - qtyRect(0).x + 4, 20}
	c.roundRect(seg.x, seg.y, seg.w, seg.h, 5, colBG)
	for i, name := range qtyNames {
		r := qtyRect(i)
		if g.buyQty() == qtyOptions[i] {
			c.roundRect(r.x, r.y, r.w, r.h, 4, colGold)
			c.textMid(r.x+r.w/2, r.y, r.h, name, 11, colBG, alignCenter)
		} else {
			fg := colDim
			if c.hover(r) {
				fg = colCream
			}
			c.textMid(r.x+r.w/2, r.y, r.h, name, 11, fg, alignCenter)
		}
	}
	bg := colPanel2
	if c.hover(rSettings) {
		bg = lighten(bg, 0.1)
	}
	c.roundRect(rSettings.x, rSettings.y, rSettings.w, rSettings.h, 4, bg)
	c.textMid(rSettings.x+rSettings.w/2, rSettings.y, rSettings.h, "設定", 11, colCream, alignCenter)
}

func (g *Game) drawMini(c canvas) {
	c.rect(0, 0, W, MiniH, colPanel)
	c.frame(0, 0, W, MiniH, 1, colLine)
	c.circle(16, 20, 7, colCream)
	c.rect(10, 17, 12, 7, rgb(0x6A, 0x40, 0x22))
	c.textMid(30, 4, 30, "$"+Money(g.s.Money), 16, colGold, alignLeft)
	c.textMid(30, 30, 20, "+"+RateText(g.s.Rate().PerSecond)+"/s", 11, colCream, alignLeft)
	// 排隊人數
	q := len(g.s.Queue())
	cp := g.s.QueueCap()
	c.text(180, 10, "排隊", 10, colDim, alignLeft)
	for i := 0; i < cp; i++ {
		col := colGray
		if i < q {
			col = colCream
			if q >= cp {
				col = colRed
			}
		}
		c.circle(184+float64(i)*11, 36, 4, col)
	}
	up, menu := g.anyAffordable()
	_, tip := g.s.CurrentTip()
	if tip {
		c.circle(W-14, 14, 5, colGold)
	} else if up || menu || g.s.QuestClaimable() > 0 || g.decorAffordable() {
		c.circle(W-14, 14, 4, colGreen)
	}
	switch {
	case !g.stock.open:
		c.text(W-10, 32, "休息中", 10, colRed, alignRight)
	case g.stock.low:
		c.text(W-10, 32, "缺料", 10, rgb(0xF0, 0x9A, 0x50), alignRight)
	default:
		if _, vip := g.s.CurrentVIP(); vip {
			c.text(W-10, 32, "VIP", 10, colGold, alignRight)
		} else if _, rush := g.s.Rush(); rush {
			c.text(W-10, 32, "尖峰", 10, colRed, alignRight)
		} else if _, boost := g.s.Boost(); boost {
			c.text(W-10, 32, "×2", 10, colGold, alignRight)
		}
	}
}

func (g *Game) settingsRect() rectF { return rectF{24, 96, W - 48, 250} }

func (g *Game) settingsRows() (scale []rectF, pin, reset, done rectF) {
	r := g.settingsRect()
	for i := 0; i < 3; i++ {
		scale = append(scale, rectF{r.x + 16 + float64(i)*80, r.y + 56, 72, 24})
	}
	pin = rectF{r.x + 16, r.y + 112, 72, 24}
	reset = rectF{r.x + 16, r.y + 196, 110, 26}
	done = rectF{r.x + r.w - 96, r.y + 196, 80, 26}
	return
}

var scaleOptions = []float64{1, 1.5, 2}

// screenMarginY 是判斷「放得下」時替工作列保留的高度（DIP）。
const screenMarginY = 48

// scaleFits 判斷這個縮放比例的完整視窗（320×480 × scale）放不放得進 mw×mh 的螢幕。
// 螢幕大小未知（0）時一律視為放得下；100% 永遠可選。
func scaleFits(scale float64, mw, mh int) bool {
	if scale <= 1 || mw <= 0 || mh <= 0 {
		return true
	}
	return W*scale <= float64(mw) && H*scale <= float64(mh-screenMarginY)
}

// fitScale 回傳不超過 cur、且放得進螢幕的最大縮放比例。
func fitScale(cur float64, mw, mh int) float64 {
	best := scaleOptions[0]
	for _, v := range scaleOptions {
		if v <= cur && scaleFits(v, mw, mh) {
			best = v
		}
	}
	return best
}

func (g *Game) drawSettings(c canvas) {
	c.rect(0, 0, W, H, colOverlay)
	r := g.settingsRect()
	drawPanel(c, r)
	c.textMid(r.x+r.w/2, r.y, 28, "設定", 13, colGold, alignCenter)
	if g.version != "" {
		c.textMid(r.x+r.w-12, r.y, 28, g.version, 9, colMuted, alignRight)
	}
	scale, pin, reset, done := g.settingsRows()
	if g.win.Supported() {
		c.text(r.x+16, r.y+36, "視窗縮放", 11, colDim, alignLeft)
		mw, mh := g.win.ScreenSize()
		tooBig := false
		for i, b := range scale {
			on := g.s.Settings.Scale == scaleOptions[i]
			fits := scaleFits(scaleOptions[i], mw, mh)
			tooBig = tooBig || !fits
			c.button(b, fmt.Sprintf("%d%%", int(scaleOptions[i]*100)), 11, fits || on, on)
		}
		if tooBig {
			c.text(r.x+r.w-16, r.y+36, "這個螢幕放不下較大的比例", 9, colDim, alignRight)
		}
		c.text(r.x+16, r.y+92, "視窗置頂", 11, colDim, alignLeft)
		label := "關"
		if g.s.Settings.Pinned {
			label = "開"
		}
		c.button(pin, label, 11, true, g.s.Settings.Pinned)
	} else {
		c.text(r.x+16, r.y+40, "網頁版沒有視窗設定。", 11, colDim, alignLeft)
	}
	c.text(r.x+16, r.y+146, "存檔位置", 11, colDim, alignLeft)
	loc := "（不存檔）"
	if g.saver != nil {
		loc = g.saver.Location()
	}
	for i, ln := range fitLines(wrapPath(loc), 2) {
		c.text(r.x+16, r.y+162+float64(i)*14, ln, 9, colCream, alignLeft)
	}
	c.rect(reset.x, reset.y, reset.w, reset.h, colRed)
	c.textMid(reset.x+reset.w/2, reset.y, reset.h, "重置存檔", 12, colCream, alignCenter)
	c.button(done, "關閉", 12, true, true)
}

// ---- 點擊 ----

func (g *Game) click(x, y float64) {
	// 標題列按鈕一直畫在最上層，設定或對話框開著時也要能直接按（不必先關掉蓋在上面的東西）。
	// ✕ 永遠有效；📌 與 ▭ 在有對話框時不動作，避免藏起需要回答的問題。
	if !g.s.Settings.Mini && y < titleH && g.win.Supported() {
		switch {
		case rClose.has(x, y):
			g.logf("關閉：按下標題列的關閉鈕")
			g.tryClose()
			return
		case g.dialog == nil && rPin.has(x, y):
			g.togglePin()
			return
		case g.dialog == nil && rMiniBtn.has(x, y):
			g.settings = false
			g.setMini(true)
			return
		}
	}
	if g.dialog != nil {
		g.dialog.click(x, y, g.lh)
		return
	}
	if g.s.Settings.Mini {
		g.setMini(false)
		return
	}
	if g.settings {
		g.clickSettings(x, y)
		return
	}
	switch {
	case y < titleH:
		// 標題列的按鈕已在上面處理；其餘區域是拖動用。
	case rChip.has(x, y):
		if !g.stock.open || g.stock.low {
			g.tab, g.scroll = tabStock, 0
		} else {
			g.jumpToSuggestion()
		}
	case y >= sceneY && y < sceneY+sceneH:
		if g.clickVIP(x, y) {
			return
		}
		if tip, ok := g.s.CurrentTip(); ok && g.sc.tipRect(sceneY).has(x, y) {
			if v, err := g.s.CollectTip(tip.ID); err == nil {
				sr := g.sc.tipRect(sceneY)
				g.fx.burst(sr.x+sr.w/2, sr.y+sr.h/2, 12, colGold, g.sc.time)
				g.moneyPulse = 0.35
				r := g.sc.tipRect(0)
				g.sc.floats = append(g.sc.floats, floatText{x: r.x + r.w/2, y: r.y, s: "+" + Money(v), col: colGold})
			}
		}
	case y >= tabsY && y < listY:
		for i := range tabNames {
			if tabRect(i).has(x, y) && g.tab != i {
				g.tab, g.scroll = i, 0
			}
		}
	case y >= listY && y < listY+listH:
		g.clickList(x, y)
	case y >= bottomY:
		for i := range qtyOptions {
			if qtyRect(i).has(x, y) {
				g.s.Settings.BuyQty = int(qtyOptions[i])
				g.markDirty()
			}
		}
		if rSettings.has(x, y) {
			g.settings = true
		}
	}
}

// celebrate 是購買成功的回饋：按鈕噴出金色粒子、該列發光、金額跳一下。
func (g *Game) celebrate(b rectF, row int) {
	g.fx.burst(b.x+b.w/2, b.y+b.h/2, 10, colGold, g.sc.time)
	g.moneyPulse = 0.35
	g.glowRow, g.glowT = row, 0.45
}

func (g *Game) clickList(x, y float64) {
	switch g.tab {
	case tabUpgrade:
		for i, id := range sim.Upgrades {
			if b := rowButton(rowY(i) - g.scroll); b.has(x, y) {
				if _, err := g.s.Buy(id, g.buyQty()); err == nil {
					g.markDirty()
					g.celebrate(b, i)
				}
			}
		}
	case tabStock:
		if rRestock.has(x, y) {
			g.restock()
		}
	case tabQuest:
		g.clickQuests(x, y)
	case tabDecor:
		g.clickDecor(x, y)
	case tabMenu:
		g.clickFeatured(x, y)
		for i := range sim.Drinks {
			if b := rowButton(rowY(i+1) - g.scroll); b.has(x, y) {
				// 失敗時按鈕本來就顯示為停用或「已上架」，不另外提示。
				if err := g.s.UnlockDrink(sim.DrinkID(i)); err == nil {
					g.markDirty()
					g.celebrate(b, i+1)
				}
			}
		}
	}
}

// jumpToSuggestion 切到升級分頁並閃爍 Suggest 推薦的項目；全部升級完成時只切分頁。
func (g *Game) jumpToSuggestion() {
	g.tab = tabUpgrade
	target, ok := g.s.Suggest()
	if !ok {
		return
	}
	for i, id := range sim.Upgrades {
		if id == target {
			g.scroll = clampF(float64(i)*rowH-rowH, 0, g.maxScroll())
		}
	}
	g.flash, g.flashT = target, 1.2
}

func (g *Game) clickSettings(x, y float64) {
	scale, pin, reset, done := g.settingsRows()
	if g.win.Supported() {
		mw, mh := g.win.ScreenSize()
		for i, b := range scale {
			if b.has(x, y) && scaleFits(scaleOptions[i], mw, mh) {
				g.setScale(scaleOptions[i])
			}
		}
		if pin.has(x, y) {
			g.togglePin()
		}
	}
	switch {
	case done.has(x, y):
		g.settings = false
	case reset.has(x, y):
		g.confirmReset()
	case !g.settingsRect().has(x, y):
		g.settings = false
	}
}

// confirmReset 重置存檔：舊存檔改名保留，確認鈕 3 秒後才能按。
func (g *Game) confirmReset() {
	g.dialog = &dialog{title: "重置存檔", lines: []string{"所有進度會歸零。", "目前的存檔會改名保留，不會刪除。"}, buttons: []dialogButton{
		{label: "取消", act: func() { g.dialog = nil }},
		{label: "確定重置", danger: true, enabledAfter: 3, act: func() {
			g.dialog, g.settings = nil, false
			if g.saver != nil && !g.readOnly {
				where, err := g.saver.Reset()
				if err != nil {
					g.logf("重置時保留舊存檔失敗：%v", err)
					g.showToast("無法保留舊存檔，已取消重置")
					return
				}
				g.logf("舊存檔已保留為 %s", where)
			}
			keep := g.s.Settings
			g.s = sim.NewState(time.Now())
			g.s.Settings = keep
			g.sc = newScene()
			g.saveNow()
			g.showToast("已重置，舊存檔已保留")
		}},
	}}
}
