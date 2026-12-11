package ui

import (
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"

	"tinytakeout/internal/sim"
)

// 店面版面（場景內座標，0..W × 0..sceneH）。
const (
	backTop      = 82.0 // 後櫃台上緣（咖啡機放在上面）
	counterTop   = 130.0
	counterBot   = 142.0
	counterSpotY = 160.0 // 正在點餐的客人站位（腳底）
	queueY       = 190.0 // 排隊線（腳底）
	baristaFeetY = 128.0
	walkSpeed    = 90.0
	tipY         = 102.0 // 小費泡泡中心，在客人右上方，不蓋住咖啡師的臉
)

func stationX(i int) float64 { return 32 + float64(i)*64 }
func queueX(j int) float64   { return 24 + float64(j)*34 }

type actorKind int

const (
	aQueue actorKind = iota
	aCounter
	aLeave
	aLost
	aLostLeave
)

type actor struct {
	id     int64
	x, y   float64
	tx, ty float64
	kind   actorKind
	shirt  color.RGBA
	drink  sim.DrinkID
	cup    bool
	wait   float64
}

type floatText struct {
	x, y float64
	s    string
	t    float64
	col  color.RGBA
}

// scene 是店面的純視覺狀態，從 sim 的事件與排隊 / 咖啡師快照同步而來。
type scene struct {
	actors   map[int64]*actor
	floats   []floatText
	budget   float64 // 每秒最多 4 個收款飄字
	tipX     float64
	tipBorn  float64
	time     float64
	rushFlag bool

	// 牆面、層架、地板、櫃台都不會動，畫一次存起來；縮放改變時重畫。
	bg  *ebiten.Image
	bgK float64
}

// background 回傳目前縮放下的靜態背景（場景座標 0..W × 0..sceneH）。
func (sc *scene) background(c canvas) *ebiten.Image {
	if sc.bg != nil && sc.bgK == c.k {
		return sc.bg
	}
	if sc.bg != nil {
		sc.bg.Deallocate()
	}
	sc.bg = ebiten.NewImage(int(math.Ceil(W*c.k)), int(math.Ceil(sceneH*c.k)))
	sc.bgK = c.k
	bc := canvas{dst: sc.bg, k: c.k, f: c.f}
	drawWall(bc, 0)
	drawFloorAndCounter(bc, 0)
	return sc.bg
}

func newScene() *scene { return &scene{actors: map[int64]*actor{}, tipX: stationX(0)} }

func (sc *scene) spawn(id int64, x, y float64, kind actorKind, d sim.DrinkID) *actor {
	a := &actor{id: id, x: x, y: y, tx: x, ty: y, kind: kind, drink: d,
		shirt: shirtColors[int(uint64(id)*2654435761%uint64(len(shirtColors)))]}
	sc.actors[id] = a
	return a
}

// handle 處理模擬事件（飄字、杯子、流失客人）。
func (sc *scene) handle(evs []sim.Event, s *sim.State) {
	for _, e := range evs {
		switch e.Kind {
		case sim.EvCustomerLost:
			a := sc.spawn(e.CustomerID, W+16, queueY, aLost, e.Drink)
			a.tx = W - 24
		case sim.EvOrderServed:
			if a, ok := sc.actors[e.CustomerID]; ok {
				a.cup, a.kind = true, aLeave
				a.tx, a.ty = -24, queueY+4
			}
			if sc.budget >= 1 {
				sc.budget--
				sc.floats = append(sc.floats, floatText{x: stationX(e.BaristaIdx) + 22, y: counterTop - 22,
					s: "+" + Money(e.Amount), col: colGold})
			}
		case sim.EvTipSpawned:
			// 放在客人右邊、兩位咖啡師之間的空隙
			x := stationX(0)
			if a, ok := sc.actors[e.CustomerID]; ok {
				x = a.x
			}
			sc.tipX = clampF(x+26, 20, W-20)
			sc.tipBorn = sc.time
		}
	}
}

// update 同步排隊 / 製作中的客人站位並移動角色。
func (sc *scene) update(dt float64, s *sim.State) {
	sc.time += dt
	sc.budget = math.Min(4, sc.budget+4*dt)

	present := map[int64]bool{}
	for j, q := range s.Queue() {
		present[q.CustomerID] = true
		a, ok := sc.actors[q.CustomerID]
		if !ok {
			a = sc.spawn(q.CustomerID, W+16, queueY, aQueue, q.Drink)
		}
		a.kind, a.tx, a.ty = aQueue, queueX(j), queueY
	}
	for i, b := range s.BaristaViews() {
		if !b.Busy {
			continue
		}
		present[b.CustomerID] = true
		a, ok := sc.actors[b.CustomerID]
		if !ok {
			a = sc.spawn(b.CustomerID, queueX(0), queueY, aCounter, b.Drink)
		}
		a.kind, a.tx, a.ty = aCounter, stationX(i), counterSpotY
	}
	for id, a := range sc.actors {
		if (a.kind == aQueue || a.kind == aCounter) && !present[id] {
			a.kind, a.cup = aLeave, true
			a.tx, a.ty = -24, queueY+4
		}
		// 移動
		dx, dy := a.tx-a.x, a.ty-a.y
		dist := math.Hypot(dx, dy)
		speed := walkSpeed
		if a.kind == aLeave || a.kind == aLostLeave {
			speed *= 1.3
		}
		if step := speed * dt; dist > step {
			a.x += dx / dist * step
			a.y += dy / dist * step
		} else {
			a.x, a.y = a.tx, a.ty
			switch a.kind {
			case aLost:
				a.wait += dt
				if a.wait > 0.6 {
					a.kind, a.tx = aLostLeave, W+30
				}
			case aLeave, aLostLeave:
				delete(sc.actors, id)
			}
		}
	}
	// 飄字
	out := sc.floats[:0]
	for _, f := range sc.floats {
		f.t += dt
		if f.t < 1 {
			out = append(out, f)
		}
	}
	sc.floats = out
}

func clampF(v, lo, hi float64) float64 { return math.Max(lo, math.Min(hi, v)) }

// draw 畫店面，oy 是場景在畫面上的 y 偏移。
func (sc *scene) draw(c canvas, s *sim.State, oy float64) {
	t := sc.time
	_, rush := s.Rush()
	op := &ebiten.DrawImageOptions{}
	op.GeoM.Translate(0, oy*c.k)
	c.dst.DrawImage(sc.background(c), op)
	drawBoard(c, s, oy, t)

	// 咖啡機、咖啡師、進度條
	views := s.BaristaViews()
	for i := 0; i < sim.MaxBaristas; i++ {
		x := stationX(i)
		if i >= len(views) {
			if i == len(views) {
				// 下一個可雇用的位置貼一張徵人啟事
				c.roundRect(x-11, oy+60, 22, 15, 2, withAlpha(colCream, 0.85))
				c.circle(x, oy+61, 1.4, colRed)
				c.textMid(x, oy+61, 14, "徵人", 8, colWallDk, alignCenter)
			}
			continue
		}
		v := views[i]
		drawMachine(c, x, oy+56, s.MachineLv, v.Busy, drinkColors[v.Drink], t+float64(i)*0.7)
		drawBarista(c, x, oy+baristaFeetY, i, v.Busy, t+float64(i))
		if v.Busy {
			p := clampF(v.Progress, 0, 1)
			c.roundRect(x-18, oy+43, 38, 7, 3.5, rgb(0x1E, 0x14, 0x0E))
			c.roundFrame(x-18, oy+43, 38, 7, 3.5, 1, withAlpha(colCream, 0.8))
			if p > 0 {
				c.roundRect(x-17, oy+44, math.Max(5, 36*p), 5, 2.5, colGreen)
			}
			drawCup(c, x-24, oy+51, 10, drinkColors[v.Drink], false)
		}
	}

	// 客人：依 y 排序讓後面的先畫
	ids := make([]*actor, 0, len(sc.actors))
	for _, a := range sc.actors {
		ids = append(ids, a)
	}
	sortActors(ids)
	for _, a := range ids {
		drawCustomer(c, a, oy, t)
	}

	// 休息中店面變暗；尖峰時加一層淡淡的暖色
	if !s.Open() {
		c.rect(0, oy, W, sceneH, withAlpha(rgb(0x10, 0x08, 0x04), 0.28))
	} else if rush {
		c.rect(0, oy, W, sceneH, withAlpha(rgb(0xFF, 0x70, 0x40), 0.05+0.03*math.Sin(t*4)))
	}

	// 小費泡泡：彈出、上下浮動、外圈倒數
	if tip, ok := s.CurrentTip(); ok {
		r := sc.tipRect(oy)
		age := t - sc.tipBorn
		k := easeOutBack(clampF(age/0.25, 0, 1))
		cx, cy := r.x+r.w/2, r.y+r.h/2+math.Sin(t*4)*1.5
		c.circle(cx, cy, 14*k, withAlpha(colGold, 0.18))
		drawCoin(c, cx, cy, 10*k)
		if k > 0.9 { // 彈出動畫時不畫字，避免每幀換字級
			c.textMid(cx, cy-8, 16, "$", 12, darken(colGold, 0.55), alignCenter)
		}
		frac := tip.Remain / sim.TipLife
		c.ring(cx, cy, 13.5*k, 1.6, withAlpha(colCream, 0.2))
		c.arc(cx, cy, 13.5*k, -math.Pi/2, -math.Pi/2+2*math.Pi*frac, 1.8, withAlpha(colCream, 0.95))
		for j := 0; j < 2; j++ {
			a := t*1.6 + float64(j)*math.Pi
			drawSparkle(c, cx+math.Cos(a)*17*k, cy+math.Sin(a)*17*k, 2.5, withAlpha(lighten(colGold, 0.5), 0.6+0.4*math.Sin(t*6+float64(j))))
		}
	}

	for _, f := range sc.floats {
		a := 1 - f.t*f.t
		c.textShadow(f.x, oy+f.y-f.t*20, 12, f.s, 11, withAlpha(f.col, a), alignCenter)
	}
}

func easeOutBack(x float64) float64 {
	const c1 = 1.70158
	return 1 + (c1+1)*math.Pow(x-1, 3) + c1*math.Pow(x-1, 2)
}

func (sc *scene) tipRect(oy float64) rectF {
	return rectF{sc.tipX - 14, oy + tipY - 14, 28, 28}
}

// drawWall 畫後牆：木板、層架、吊燈、後櫃台。
func drawWall(c canvas, oy float64) {
	c.rect(0, oy, W, backTop, colWall)
	for i, x := 0, 0.0; x < W; i, x = i+1, x+20 {
		if i%2 == 1 {
			c.rect(x, oy, 20, backTop, withAlpha(rgb(0xFF, 0xF0, 0xE0), 0.03))
		}
		c.rect(x, oy, 1, backTop, withAlpha(colWallDk, 0.9))
	}
	c.rect(0, oy, W, 3, darken(colWall, 0.3))
	// 吊燈與光暈
	for _, x := range []float64{60, 260} {
		for i, r := range []float64{30, 22, 14} {
			c.circle(x, oy+16, r, withAlpha(colGold, 0.025+0.012*float64(i)))
		}
		c.line(x, oy, x, oy+9, 1, rgb(0x2A, 0x1C, 0x14))
		c.poly(rgb(0x3A, 0x5A, 0x4E), x-6, oy+15, x+6, oy+15, x+3, oy+9, x-3, oy+9)
		c.circle(x, oy+15.5, 2, lighten(colGold, 0.4))
	}
	// 左層架：杯子、咖啡豆罐、盆栽
	drawShelf(c, 6, 92, oy+32)
	for i := 0; i < 3; i++ {
		c.roundRect(12+float64(i)*7, oy+24, 6, 8, 1, colCream)
	}
	for i, col := range []color.RGBA{rgb(0x6B, 0x42, 0x26), rgb(0x8A, 0x5A, 0x34)} {
		x := 42 + float64(i)*13
		c.roundRect(x, oy+21, 10, 11, 2, withAlpha(rgb(0xE8, 0xF0, 0xF0), 0.35))
		c.roundRect(x+1, oy+25, 8, 7, 1.5, col)
		c.rect(x-0.5, oy+20, 11, 2.5, rgb(0x6A, 0x6A, 0x70))
	}
	drawPlant(c, 80, oy+32)
	// 右層架：咖啡豆袋、杯子
	drawShelf(c, 228, 92, oy+32)
	for i := 0; i < 2; i++ {
		x := 234 + float64(i)*17
		c.roundRect(x, oy+19, 14, 13, 3, rgb(0xC9, 0xA9, 0x7A))
		c.rect(x+3, oy+24, 8, 4, rgb(0x6B, 0x42, 0x26))
	}
	for i := 0; i < 3; i++ {
		c.roundRect(270+float64(i)*7, oy+24, 6, 8, 1, colCream)
	}
	drawPlant(c, 304, oy+32)
	// 櫃台後方地板（咖啡師站的地方）：棋盤磁磚
	fy := oy + backTop + 6
	c.rect(0, fy, W, counterTop-backTop-6, colFloor)
	for row, y := 0, fy; y < oy+counterTop; row, y = row+1, y+14 {
		for col, x := 0, 0.0; x < W; col, x = col+1, x+16 {
			if (row+col)%2 == 0 {
				c.rect(x, y, 16, math.Min(14, oy+counterTop-y), withAlpha(rgb(0, 0, 0), 0.07))
			}
		}
	}
	c.rect(0, fy, W, 3, withAlpha(rgb(0, 0, 0), 0.18))
	// 後櫃台（咖啡機放在上面）
	c.rect(0, oy+backTop, W, 6, colCounter)
	c.rect(0, oy+backTop, W, 1.5, colCounterT)
}

func drawShelf(c canvas, x, w, y float64) {
	c.rect(x, y, w, 3, colCounterT)
	c.rect(x, y+3, w, 1.5, withAlpha(rgb(0, 0, 0), 0.3))
	c.rect(x+6, y+3, 2, 4, colCounter)
	c.rect(x+w-8, y+3, 2, 4, colCounter)
}

func drawPlant(c canvas, x, bottom float64) {
	leaf, leafDk := rgb(0x5F, 0xA8, 0x5A), rgb(0x3E, 0x7A, 0x3C)
	c.circle(x-4, bottom-12, 4, leafDk)
	c.circle(x+4, bottom-13, 4, leafDk)
	c.circle(x, bottom-16, 4.5, leaf)
	c.circle(x-2, bottom-11, 3.5, leaf)
	c.poly(rgb(0xC0, 0x6A, 0x40), x-5, bottom-8, x+5, bottom-8, x+4, bottom, x-4, bottom)
	c.rect(x-5.5, bottom-9, 11, 2, rgb(0xD4, 0x7E, 0x52))
}

// drawBoard 畫中間的招牌；尖峰時改成閃爍的紅框與倒數。
func drawBoard(c canvas, s *sim.State, oy, t float64) {
	remain, rush := s.Rush()
	closed := !s.Open()
	if closed {
		rush = false
	}
	x, y, w, h := 104.0, oy+6, 112.0, 32.0
	frame := colCounterT
	if rush {
		pulse := 0.5 + 0.5*math.Sin(t*6)
		c.roundRect(x-4, y-3, w+8, h+6, 6, withAlpha(colRed, 0.15+0.2*pulse))
		frame = mix(colRed, colGold, pulse*0.4)
	}
	if closed {
		frame = darken(colRed, 0.25)
	}
	c.roundRect(x, y, w, h, 3, rgb(0x22, 0x18, 0x12))
	c.roundFrame(x, y, w, h, 3, 1.5, frame)
	switch {
	case closed:
		c.textMid(x+w/2, y+1, 15, "休息中 · 等待進貨", 9, lighten(colRed, 0.35), alignCenter)
	case rush:
		c.textMid(x+w/2, y+1, 15, "上班尖峰 ×2.5  "+ClockText(remain), 9, lighten(colRed, 0.35), alignCenter)
	default:
		c.textMid(x+w/2, y+1, 15, "TINY TAKEOUT", 9, colGold, alignCenter)
	}
	for i := range sim.Drinks {
		drawCup(c, x+22+float64(i)*13.6, y+h-3, 11, drinkColors[i], i >= s.DrinksUnlocked)
	}
}

// drawFloorAndCounter 畫前櫃台與外面走道（咖啡師腳底在櫃台上緣之上，不會被蓋到）。
func drawFloorAndCounter(c canvas, oy float64) {
	// 櫃台後的地板只露出一點，畫在咖啡師下方（被前櫃台蓋住的部分不影響）
	c.rect(0, oy+counterTop, W, counterBot-counterTop, colCounter)
	for x := 6.0; x < W; x += 64 {
		c.roundFrame(x, oy+counterTop+4, 52, 6, 1.5, 1, withAlpha(darken(colCounter, 0.3), 0.8))
	}
	c.rect(0, oy+counterTop, W, 3, colCounterT)
	c.rect(0, oy+counterTop+3, W, 1, withAlpha(rgb(0, 0, 0), 0.2))
	// 走道磁磚
	c.rect(0, oy+counterBot, W, sceneH-counterBot, colWalk)
	for x := 0.0; x < W; x += 32 {
		c.rect(x, oy+counterBot, 1, sceneH-counterBot, withAlpha(colWalkLine, 0.55))
	}
	c.rect(0, oy+172, W, 1, withAlpha(colWalkLine, 0.55))
	c.rect(0, oy+counterBot, W, 4, withAlpha(rgb(0, 0, 0), 0.16))
	for x := 12.0; x < W; x += 48 {
		c.roundRect(x, oy+queueY+6, 24, 1.5, 0.7, colWalkLine)
	}
}

func sortActors(a []*actor) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && (a[j].y < a[j-1].y || (a[j].y == a[j-1].y && a[j].id < a[j-1].id)); j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}

func drawMachine(c canvas, x, y float64, lv int, busy bool, drink color.RGBA, t float64) {
	body := rgb(0x70, 0x70, 0x74)
	switch {
	case lv >= sim.MachineMax:
		body = colGold
	case lv >= 30:
		body = rgb(0xB8, 0x73, 0x33)
	case lv >= 10:
		body = rgb(0xB0, 0xB4, 0xBA)
	}
	if busy {
		// 蒸氣
		for k := 0; k < 3; k++ {
			ph := math.Mod(t*0.7+float64(k)/3, 1)
			px := x - 4 + math.Sin(ph*6+float64(k)*2)*2.5
			c.circle(px, y+4-ph*16, 1.6+ph*2.6, withAlpha(colCream, (1-ph)*0.45))
		}
	}
	c.roundRect(x-13, y+5, 26, 21, 3, body)
	c.fillRound(x-13, y+5, 26, 4, [4]float64{3, 3, 0, 0}, darken(body, 0.25))
	c.rect(x-12, y+9, 1.5, 16, withAlpha(rgb(0xFF, 0xFF, 0xFF), 0.18))
	// 壓力錶與指示燈
	c.circle(x-6, y+12, 2.6, colCream)
	c.line(x-6, y+12, x-6+math.Cos(-2.2+float64(lv)*0.05)*2, y+12+math.Sin(-2.2+float64(lv)*0.05)*2, 0.8, colWallDk)
	light := darken(colGreen, 0.3)
	if busy && math.Mod(t*2, 1) < 0.6 {
		light = lighten(colGreen, 0.3)
	}
	c.circle(x+8, y+11, 1.5, light)
	// 沖煮頭、把手、滴水盤
	c.rect(x-4, y+15, 8, 3, rgb(0x2A, 0x2A, 0x2A))
	c.line(x+3, y+17, x+10, y+18.5, 2, rgb(0x2A, 0x2A, 0x2A))
	c.rect(x-9, y+24, 18, 2, darken(body, 0.45))
	if busy {
		c.line(x, y+18, x, y+19.5, 1, drink)
		c.roundRect(x-2.5, y+19.5, 5, 4.5, 1, colCream)
	}
}

// 角色外觀依 id 決定，同一位客人每次看起來都一樣。
var (
	skinTones  = []color.RGBA{rgb(0xF5, 0xD0, 0xAE), rgb(0xE2, 0xAE, 0x82), rgb(0xB9, 0x82, 0x5A)}
	hairColors = []color.RGBA{rgb(0x2E, 0x1F, 0x16), rgb(0x5A, 0x38, 0x20), rgb(0x8A, 0x5A, 0x2E), rgb(0xC9, 0xA0, 0x5A), rgb(0x55, 0x55, 0x60)}
	hairStyles = []int{0, 1, 2, 3, 0, 1} // 0 瀏海、1 長髮、2 包頭、3 鴨舌帽
	pantsCols  = []color.RGBA{rgb(0x33, 0x3A, 0x55), rgb(0x40, 0x34, 0x2C), rgb(0x2E, 0x2E, 0x32), rgb(0x5A, 0x6A, 0x7A)}
)

func pick[T any](list []T, id int64, salt uint64) T {
	h := (uint64(id)+salt)*2654435761 + salt*40503
	return list[int((h>>7)%uint64(len(list)))]
}

func drawBarista(c canvas, x, feet float64, idx int, busy bool, t float64) {
	bob := 0.0
	if busy {
		bob = math.Sin(t*10) * 0.8
	}
	y := feet + bob
	skin := skinTones[idx%len(skinTones)]
	hair := hairColors[(idx*2)%len(hairColors)]
	// 手臂（先畫在身體後面）
	arm := withAlpha(lighten(colCream, 0.2), 1)
	c.line(x-7, y-21, x-10, y-11, 3.2, arm)
	if busy {
		hy := y - 15 + math.Sin(t*9)*3
		c.line(x+7, y-21, x+12, hy, 3.2, arm)
		c.circle(x+12, hy, 1.8, skin)
	} else {
		c.line(x+7, y-21, x+10, y-11, 3.2, arm)
	}
	// 身體：白襯衫 + 綠圍裙
	c.roundRect(x-8, y-26, 16, 26, 4, colCream)
	c.roundRect(x-6, y-19, 12, 19, 2, colApron)
	c.line(x-5, y-19, x-3, y-25, 1.2, colApron)
	c.line(x+5, y-19, x+3, y-25, 1.2, colApron)
	c.rect(x-3, y-12, 6, 4, darken(colApron, 0.25))
	// 頭
	c.circle(x, y-34, 7.2, hair)
	c.circle(x, y-32.2, 6.3, skin)
	c.fillRound(x-6.6, y-39, 13.2, 4.5, [4]float64{4, 4, 1, 1}, hair)
	ey := y - 32
	if busy {
		ey += 0.8
	}
	if math.Mod(t*0.37, 1) > 0.04 { // 偶爾眨眼
		c.circle(x-2.3, ey, 0.85, rgb(0x2A, 0x1C, 0x14))
		c.circle(x+2.3, ey, 0.85, rgb(0x2A, 0x1C, 0x14))
	}
	c.circle(x-3.8, ey+2, 1, withAlpha(rgb(0xF0, 0x90, 0x80), 0.5))
	c.circle(x+3.8, ey+2, 1, withAlpha(rgb(0xF0, 0x90, 0x80), 0.5))
}

func drawCustomer(c canvas, a *actor, oy, t float64) {
	feet := oy + a.y
	dx := a.tx - a.x
	walking := math.Hypot(dx, a.ty-a.y) > 0.5
	ph := 0.0
	if walking {
		ph = math.Sin(t*12 + float64(a.id))
	}
	bob := math.Abs(ph) * 1.2
	if !walking {
		bob = math.Sin(t*2+float64(a.id)) * 0.4 // 站著時輕微呼吸
	}
	dir := 0.0
	if walking && math.Abs(dx) > 0.5 {
		dir = math.Copysign(1, dx)
	}
	skin := pick(skinTones, a.id, 3)
	hair := pick(hairColors, a.id, 5)
	pants := pick(pantsCols, a.id, 7)
	style := pick(hairStyles, a.id, 11)
	shoe := rgb(0x2A, 0x22, 0x20)

	c.ellipse(a.x, feet, 7.5, 2.2, withAlpha(rgb(0, 0, 0), 0.18))
	// 腿（走路時交替抬起）
	l1, l2 := math.Max(0, ph)*2, math.Max(0, -ph)*2
	c.rect(a.x-4.5, feet-9-bob, 3.5, 9-l1, pants)
	c.rect(a.x+1, feet-9-bob, 3.5, 9-l2, pants)
	c.rect(a.x-5, feet-1.5-l1, 4.5, 1.5, shoe)
	c.rect(a.x+0.5, feet-1.5-l2, 4.5, 1.5, shoe)
	// 手臂
	swing := ph * 2.5
	sleeve := darken(a.shirt, 0.15)
	by := feet - bob
	c.line(a.x-6, by-19, a.x-8-swing*0.4, by-11+math.Abs(swing)*0.2, 3, sleeve)
	c.line(a.x+6, by-19, a.x+8+swing*0.4, by-11+math.Abs(swing)*0.2, 3, sleeve)
	// 身體
	c.roundRect(a.x-7, by-22, 14, 14, 3.5, a.shirt)
	c.rect(a.x-7, by-11, 14, 2, darken(a.shirt, 0.12))
	c.poly(lighten(a.shirt, 0.25), a.x-2.5, by-22, a.x+2.5, by-22, a.x, by-19.5)
	// 頭與髮型
	hx, hy := a.x, by-27
	if style == 1 { // 長髮：先畫在頭後面
		c.roundRect(hx-7, hy-4, 14, 12, 4, hair)
	}
	c.circle(hx, hy-1, 6.4, hair)
	c.circle(hx+dir*0.6, hy+0.6, 5.6, skin)
	switch style {
	case 0, 1: // 瀏海
		c.fillRound(hx-6, hy-6.5, 12, 4, [4]float64{3.5, 3.5, 1, 1}, hair)
	case 2: // 包頭
		c.circle(hx, hy-7.5, 2.8, hair)
		c.fillRound(hx-6, hy-6.5, 12, 3.5, [4]float64{3.5, 3.5, 1, 1}, hair)
	case 3: // 鴨舌帽
		capCol := pick(shirtColors, a.id, 13)
		c.fillRound(hx-6.2, hy-7.5, 12.4, 5.5, [4]float64{4, 4, 0, 0}, capCol)
		c.rect(hx-1+dir*2-3, hy-2.5, 9, 1.6, darken(capCol, 0.25))
	}
	ex := hx + dir*1.4
	c.circle(ex-2.1, hy+0.8, 0.8, rgb(0x2A, 0x1C, 0x14))
	c.circle(ex+2.1, hy+0.8, 0.8, rgb(0x2A, 0x1C, 0x14))
	// 拿著外帶杯
	if a.cup {
		side := 1.0
		if dir < 0 {
			side = -1
		}
		drawCup(c, a.x+side*9, by-8, 9, drinkColors[a.drink], false)
	}
	// 沒位子而離開的客人：紅色對話框
	if a.kind == aLost && !walking {
		c.roundRect(a.x-7, feet-49, 14, 13, 4, colRed)
		c.poly(colRed, a.x-2, feet-36.5, a.x+2, feet-36.5, a.x, feet-33)
		c.textMid(a.x, feet-49, 13, "!", 11, colCream, alignCenter)
	}
}
