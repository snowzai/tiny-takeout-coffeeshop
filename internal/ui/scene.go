package ui

import (
	"image/color"
	"math"

	"tinytakeout/internal/sim"
)

// 店面版面見 iso.go；這裡是角色移動用的常數。
const (
	walkSpeed = 80.0
	bgTop     = 32.0 // 背景往上延伸到狀態列，金額卡片疊在上面
)

type actorKind int

const (
	aQueue actorKind = iota
	aCounter
	aLeave
	aLost
	aLostLeave
	aVIP // 店門口等待接單的 VIP
)

type actor struct {
	id     int64
	x, y   float64
	tx, ty float64
	kind   actorKind
	drink  sim.DrinkID
	cup    bool
	wait   float64
	vip    bool
	turn   bool // 排隊轉彎後的那段：面向左上
	// goal 是最後要到的位置，path 是 (tx, ty) 之後還要經過的點；goal 沒變就不重排路線。
	goal    pt
	hasGoal bool
	path    []pt
}

// walking 回傳客人是否還在走（還沒到 goal）。
func (a *actor) walking() bool {
	return len(a.path) > 0 || math.Hypot(a.tx-a.x, a.ty-a.y) > 1
}

// goTo 讓客人經過 via 走到 goal；goal 跟現在一樣就不動（每幀都會被叫到）。
func (a *actor) goTo(goal pt, via ...pt) {
	if a.hasGoal && a.goal == goal {
		return
	}
	a.goal, a.hasGoal = goal, true
	a.path = append(append([]pt(nil), via...), goal)
	a.tx, a.ty = a.path[0].x, a.path[0].y
	a.path = a.path[1:]
}

// routeLen 是從 (x, y) 經過 pts 的路線長度。
func routeLen(x, y float64, pts ...pt) float64 {
	n := 0.0
	for _, p := range pts {
		n += math.Hypot(p.x-x, p.y-y)
		x, y = p.x, p.y
	}
	return n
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
	tipY     float64
	tipBorn  float64
	vipBorn  float64
	time     float64
	rushFlag bool
}

func newScene() *scene {
	x, y := counterSpot(0)
	return &scene{actors: map[int64]*actor{}, tipX: x + 14, tipY: y - 52}
}

func (sc *scene) spawn(id int64, p pt, kind actorKind, d sim.DrinkID) *actor {
	a := &actor{id: id, x: p.x, y: p.y, tx: p.x, ty: p.y, kind: kind, drink: d}
	sc.actors[id] = a
	return a
}

// handle 處理模擬事件（飄字、杯子、流失客人）。
func (sc *scene) handle(evs []sim.Event, s *sim.State) {
	for _, e := range evs {
		switch e.Kind {
		case sim.EvCustomerLost:
			// 推門進來看到客滿，站一下就從門口離開
			a := sc.spawn(e.CustomerID, doorOutside(), aLost, e.Drink)
			a.goTo(doorInside())
		case sim.EvVIPSpawned:
			// 從門口進來，繞過等候區走到右下角等人接單；走到了泡泡才彈出
			d := doorOutside()
			a := sc.spawn(e.CustomerID, d, aVIP, e.Drink)
			a.vip = true
			a.goTo(vipSpot(), vipRoute()...)
			sc.vipBorn = sc.time + routeLen(d.x, d.y, append(vipRoute(), vipSpot())...)/walkSpeed
		case sim.EvOrderServed:
			if a, ok := sc.actors[e.CustomerID]; ok {
				sc.leave(a)
			}
			x, y := servePoint(e.BaristaIdx)
			if e.VIP {
				sc.floats = append(sc.floats, floatText{x: x, y: y - 8, s: "VIP +" + Money(e.Amount), col: lighten(colGold, 0.35)})
			} else if sc.budget >= 1 {
				sc.budget--
				sc.floats = append(sc.floats, floatText{x: x, y: y, s: "+" + Money(e.Amount), col: colGold})
			}
		case sim.EvTipSpawned:
			// 放在客人頭的右上方
			x, y := counterSpot(0)
			if a, ok := sc.actors[e.CustomerID]; ok {
				x, y = a.tx, a.ty
			}
			sc.tipX = clampF(x+14, 20, W-20)
			sc.tipY = clampF(y-52, 40, sceneH-20)
			sc.tipBorn = sc.time
		}
	}
}

// servePoint 是第 i 站出杯時飄字的位置（前櫃台檯面上方）。
func servePoint(i int) (x, y float64) {
	x, y = isoP(stationU(i), counterV+3, counterTopZ)
	return x + 6, y - 14
}

// leave 讓客人拿著杯子從門口離開（繞到隊伍前方的走道，不穿過排隊的人）。
func (sc *scene) leave(a *actor) {
	a.cup, a.kind, a.turn = true, aLeave, false
	r := exitRoute(pt{a.x, a.y})
	a.goTo(r[len(r)-1], r[:len(r)-1]...)
}

// backOut 讓沒進隊伍的客人（客滿、沒接的 VIP）原路走回門外。
func backOut(a *actor) {
	a.kind = aLostLeave
	if a.vip {
		r := vipRoute()
		a.goTo(doorOutside(), r[1], r[0])
		return
	}
	a.goTo(doorOutside())
}

// fromVIP 是剛被接單的 VIP 走去排隊或櫃台的中途點（從右下角原路繞回來）。
func fromVIP(a *actor) []pt {
	if a.kind != aVIP {
		return nil
	}
	r := vipRoute()
	return []pt{r[1], r[0]}
}

// update 同步排隊 / 製作中的客人站位並移動角色。
func (sc *scene) update(dt float64, s *sim.State) {
	sc.time += dt
	sc.budget = math.Min(4, sc.budget+4*dt)

	present := map[int64]bool{}
	for j, q := range s.Queue() {
		present[q.CustomerID] = true
		a, ok := sc.actors[q.CustomerID]
		var via []pt
		if ok {
			via = fromVIP(a)
		} else {
			a = sc.spawn(q.CustomerID, doorOutside(), aQueue, q.Drink)
			via = queueEntry(j)
		}
		x, y := queueSpot(j)
		a.goTo(pt{x, y}, via...)
		a.kind, a.vip, a.turn = aQueue, q.VIP, j >= queueTurn
	}
	for i, b := range s.BaristaViews() {
		if !b.Busy {
			continue
		}
		present[b.CustomerID] = true
		a, ok := sc.actors[b.CustomerID]
		if !ok {
			x, y := queueSpot(0)
			a = sc.spawn(b.CustomerID, pt{x, y}, aCounter, b.Drink)
		}
		x, y := counterSpot(i)
		a.goTo(pt{x, y}, fromVIP(a)...)
		a.kind, a.vip, a.turn = aCounter, b.VIP, false
	}
	vip, hasVIP := s.CurrentVIP()
	for id, a := range sc.actors {
		if (a.kind == aQueue || a.kind == aCounter) && !present[id] {
			sc.leave(a)
		}
		// 沒接的 VIP（逾時或離線清掉）從門口離開
		if a.kind == aVIP && !present[id] && (!hasVIP || vip.ID != id) {
			backOut(a)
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
			if len(a.path) > 0 { // 到了中途點，往下一個點走
				a.tx, a.ty = a.path[0].x, a.path[0].y
				a.path = a.path[1:]
				continue
			}
			switch a.kind {
			case aLost:
				a.wait += dt
				if a.wait > 0.6 {
					backOut(a)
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

// draw 畫店面，oy 是場景在畫面上的 y 偏移。背景往上延伸到狀態列（金額卡片在上面）。
func (sc *scene) draw(c canvas, s *sim.State, oy float64) {
	t := sc.time
	_, rush := s.Rush()
	closed := !s.Open()
	decor := s.DecorOwned
	sp := loadSceneSprites()

	// 只畫在狀態列到店面底部之間（離開的客人會走出店面下緣）
	top := oy - bgTop
	clip := c.dst.SubImage(imageRect(0, top*c.k, W*c.k, (oy+sceneH)*c.k))
	c.dst = asImage(clip)

	sp.bg.draw(c, 0, oy, false, 1)

	// 牆上與地上的裝飾
	if decor > decorPaintings {
		sp.paintings.draw(c, 0, oy, false, 1)
	}
	if decor > decorGarland {
		sp.garland.draw(c, 0, oy, false, 1)
	}
	if decor > decorNeon && !rush && !closed {
		sp.neon.draw(c, 0, oy, false, float32(0.7+0.3*math.Sin(t*2.2)))
	}
	if decor > decorABoard {
		sp.aboard.draw(c, 0, oy, false, 1)
	}

	// 咖啡機與咖啡師（在前櫃台後面）
	views := s.BaristaViews()
	tier := machineTier(s.MachineLv)
	for i := 0; i < sim.MaxBaristas; i++ {
		if i >= len(views) {
			if i == len(views) {
				drawHireSign(c, i, oy)
			}
			continue
		}
		v := views[i]
		dx, dy := machineOffset(i)
		sp.machine[tier].draw(c, dx, oy+dy, false, 1)
		if v.Busy {
			drawBrewing(c, i, oy, drinkColors[v.Drink], t+float64(i)*0.7)
		}
		x, y := baristaPos(i)
		drawBarista(c, x, oy+y, i, v.Busy, t+float64(i))
	}

	// 前櫃台與檯面上的裝飾
	sp.counter.draw(c, 0, oy, false, 1)
	if decor > decorRegister {
		sp.register.draw(c, 0, oy, false, 1)
	}
	if decor > decorPastry {
		sp.pastry.draw(c, 0, oy, false, 1)
	}
	if decor > decorVase {
		sp.vase.draw(c, 0, oy, false, 1)
	}

	// 吊燈（買了金色吊燈就換掉）與光暈
	glow := withAlpha(lighten(colGold, 0.3), 0.05)
	if decor > decorChandelier {
		sp.chandeliers.draw(c, 0, oy, false, 1)
		glow = withAlpha(lighten(colGold, 0.3), 0.07)
	} else {
		sp.lamps.draw(c, 0, oy, false, 1)
	}
	if !closed {
		for _, u := range lampUs {
			x, y := isoP(u, lampV, lampZ-6)
			for _, r := range []float64{16, 10} {
				c.circle(x, oy+y, r, glow)
			}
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
	sc.drawVIPOffer(c, s, oy)

	// 休息中店面變暗；尖峰時加一層淡淡的暖色
	if closed {
		c.rect(0, top, W, sceneH+bgTop, withAlpha(rgb(0x10, 0x08, 0x04), 0.32))
	} else if rush {
		c.rect(0, top, W, sceneH+bgTop, withAlpha(rgb(0xFF, 0x70, 0x40), 0.05+0.03*math.Sin(t*4)))
	}

	// 製作進度條（畫在咖啡機上方，不會被客人蓋住）
	for i, v := range views {
		if v.Busy {
			drawProgress(c, i, oy, v.Progress, drinkColors[v.Drink])
		}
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
	return rectF{sc.tipX - 14, oy + sc.tipY - 14, 28, 28}
}

// drawHireSign 在下一個可雇用的工作站，後吧台上立一張徵人啟事。
func drawHireSign(c canvas, i int, oy float64) {
	x, y := isoP(stationU(i), 4.5, 15.2)
	y += oy
	c.line(x, y, x, y-6, 1, rgb(0x5A, 0x3E, 0x2E))
	c.roundRect(x-11, y-20, 22, 15, 2, withAlpha(colCream, 0.92))
	c.roundFrame(x-11, y-20, 22, 15, 2, 0.8, withAlpha(rgb(0x8A, 0x6A, 0x4A), 0.8))
	c.circle(x, y-19, 1.4, colRed)
	c.textMid(x, y-19, 14, "徵人", 8, colWallDk, alignCenter)
}

// drawBrewing 畫製作中的效果：沖煮頭下的杯子與機頂的蒸氣。
func drawBrewing(c canvas, i int, oy float64, drink color.RGBA, t float64) {
	u0 := stationU0 + stationDU*float64(i)
	// 沖煮頭（左邊那組）下方的杯子與咖啡流
	gx, gy := isoP(u0+machDU*0.34-0.3, machV+machDV+1.6, machZ)
	gy += oy
	if math.Mod(t*2, 1) < 0.7 {
		c.line(gx, gy-5.5, gx, gy-3, 0.7, rgb(0x5A, 0x34, 0x1E))
	}
	drawCup(c, gx, gy, 4.5, drink, false)
	// 蒸氣
	sx, sy := isoP(u0+machDU*0.7, machV+machDV/2, machZ+machH+1)
	sy += oy
	for k := 0; k < 3; k++ {
		ph := math.Mod(t*0.7+float64(k)/3, 1)
		px := sx + math.Sin(ph*6+float64(k)*2)*2.2
		c.circle(px, sy-ph*14, 1.4+ph*2.4, withAlpha(colCream, (1-ph)*0.5))
	}
}

// drawProgress 畫咖啡機上方的製作進度條與飲品杯。
func drawProgress(c canvas, i int, oy, p float64, drink color.RGBA) {
	x, y := isoP(stationU(i), machV+machDV/2, machZ+machH+10)
	y += oy
	p = clampF(p, 0, 1)
	c.roundRect(x-13, y-3, 30, 6, 3, rgb(0x1E, 0x14, 0x0E))
	c.roundFrame(x-13, y-3, 30, 6, 3, 0.8, withAlpha(colCream, 0.8))
	if p > 0 {
		c.roundRect(x-12, y-2, math.Max(4, 28*p), 4, 2, colGreen)
	}
	drawCup(c, x-18, y+4, 9, drink, false)
}

func sortActors(a []*actor) {
	for i := 1; i < len(a); i++ {
		for j := i; j > 0 && (a[j].y < a[j-1].y || (a[j].y == a[j-1].y && a[j].id < a[j-1].id)); j-- {
			a[j], a[j-1] = a[j-1], a[j]
		}
	}
}
