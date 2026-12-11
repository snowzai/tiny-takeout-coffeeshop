package ui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
)

// ---- 形狀 ----
//
// 所有圓角、圓、橢圓、線都自己拆成三角形畫：凸形狀用扇形三角形填滿，外圍再加一圈 1px、
// 由實色漸變到全透明的邊（羽化）當反鋸齒。三角形都用同一張白色小圖當來源，
// Ebitengine 會把連續的繪製合併成少數幾次 draw call。
// 不用 vector.FillPath 的反鋸齒：它每個形狀都要一次 stencil 繪製、無法合併，
// 每幀幾百個形狀時圖形驅動會多吃 100 MB 以上的記憶體（實測 75 MB → 210 MB）。

type vpt struct{ x, y float32 }

// feather 是羽化邊往內、往外各延伸的實際像素。
const feather = 0.5

var (
	whiteImg = ebiten.NewImage(3, 3)
	whiteSub = whiteImg.SubImage(image.Rect(1, 1, 2, 2)).(*ebiten.Image)
	triOp    = ebiten.DrawTrianglesOptions{ColorScaleMode: ebiten.ColorScaleModePremultipliedAlpha}

	// 暫存緩衝：只在 Draw（單一 goroutine）裡使用，重複利用避免每幀配置。
	ptsBuf []vpt
	nrmBuf []vpt
	vtxBuf []ebiten.Vertex
	idxBuf []uint32
)

func init() { whiteImg.Fill(color.White) }

// ---- 建立輪廓點（邏輯座標進、實際像素出，放進 ptsBuf） ----

func (c canvas) beginPts() { ptsBuf = ptsBuf[:0] }

func (c canvas) addPt(x, y float64) {
	p := vpt{c.s(x), c.s(y)}
	if n := len(ptsBuf); n > 0 {
		q := ptsBuf[n-1]
		if abs32(p.x-q.x) < 0.01 && abs32(p.y-q.y) < 0.01 {
			return
		}
	}
	ptsBuf = append(ptsBuf, p)
}

// closePts 去掉和起點重複的終點。
func closePts() {
	if n := len(ptsBuf); n > 1 {
		a, b := ptsBuf[0], ptsBuf[n-1]
		if abs32(a.x-b.x) < 0.01 && abs32(a.y-b.y) < 0.01 {
			ptsBuf = ptsBuf[:n-1]
		}
	}
}

// addArc 加入一段圓弧（角度為弧度，從正右方往下為正）。
func (c canvas) addArc(cx, cy, r, from, to float64) {
	n := int(math.Ceil(math.Abs(to-from) * r * c.k / 2))
	n = max(1, min(n, 64))
	for i := 0; i <= n; i++ {
		a := from + (to-from)*float64(i)/float64(n)
		c.addPt(cx+math.Cos(a)*r, cy+math.Sin(a)*r)
	}
}

func (c canvas) addRound(x, y, w, h float64, r [4]float64) {
	lim := math.Min(w, h) / 2
	for i := range r {
		r[i] = math.Max(0, math.Min(r[i], lim))
	}
	corner := func(cx, cy, rr, from float64, px, py float64) {
		if rr <= 0 {
			c.addPt(px, py)
			return
		}
		c.addArc(cx, cy, rr, from, from+math.Pi/2)
	}
	corner(x+r[0], y+r[0], r[0], math.Pi, x, y)
	corner(x+w-r[1], y+r[1], r[1], -math.Pi/2, x+w, y)
	corner(x+w-r[2], y+h-r[2], r[2], 0, x+w, y+h)
	corner(x+r[3], y+h-r[3], r[3], math.Pi/2, x, y+h)
	closePts()
}

// ---- 公開的形狀 ----

func (c canvas) circle(x, y, r float64, col color.Color) {
	if r <= 0 {
		return
	}
	c.beginPts()
	c.addArc(x, y, r, 0, 2*math.Pi)
	closePts()
	c.fillConvex(col)
}

func (c canvas) ring(x, y, r, width float64, col color.Color) {
	if r <= 0 {
		return
	}
	c.beginPts()
	c.addArc(x, y, r, 0, 2*math.Pi)
	closePts()
	c.strokePts(true, width, col)
}

// line 畫圓頭線段。
func (c canvas) line(x0, y0, x1, y1, width float64, col color.Color) {
	c.beginPts()
	c.addPt(x0, y0)
	c.addPt(x1, y1)
	c.strokePts(false, width, col)
	c.circle(x0, y0, width/2, col)
	c.circle(x1, y1, width/2, col)
}

// roundRect 畫圓角矩形。
func (c canvas) roundRect(x, y, w, h, r float64, col color.Color) {
	c.fillRound(x, y, w, h, [4]float64{r, r, r, r}, col)
}

// fillRound 畫四個角半徑各自指定的圓角矩形（順序：左上、右上、右下、左下）。
func (c canvas) fillRound(x, y, w, h float64, r [4]float64, col color.Color) {
	if w <= 0 || h <= 0 {
		return
	}
	c.beginPts()
	c.addRound(x, y, w, h, r)
	c.fillConvex(col)
}

// roundFrame 畫圓角矩形外框。
func (c canvas) roundFrame(x, y, w, h, r, width float64, col color.Color) {
	c.beginPts()
	c.addRound(x, y, w, h, [4]float64{r, r, r, r})
	c.strokePts(true, width, col)
}

// ellipse 畫橢圓。
func (c canvas) ellipse(cx, cy, rx, ry float64, col color.Color) {
	c.beginPts()
	n := max(12, min(64, int(math.Ceil(math.Max(rx, ry)*c.k))))
	for i := 0; i < n; i++ {
		a := 2 * math.Pi * float64(i) / float64(n)
		c.addPt(cx+math.Cos(a)*rx, cy+math.Sin(a)*ry)
	}
	c.fillConvex(col)
}

// arc 畫一段弧線（角度以弧度、從正右方順時針），平頭。
func (c canvas) arc(cx, cy, r, from, to, width float64, col color.Color) {
	if to-from < 0.01 {
		return
	}
	c.beginPts()
	c.addArc(cx, cy, r, from, to)
	c.strokePts(false, width, col)
}

// poly 畫填滿的多邊形；必須是凸多邊形，或從中心點看得到每條邊的星形（例如閃光）。
func (c canvas) poly(col color.Color, pts ...float64) {
	c.beginPts()
	for i := 0; i+1 < len(pts); i += 2 {
		c.addPt(pts[i], pts[i+1])
	}
	closePts()
	c.fillConvex(col)
}

// ---- 三角化 ----

func premul(col color.Color) [4]float32 {
	r, g, b, a := col.RGBA()
	return [4]float32{float32(r) / 0xffff, float32(g) / 0xffff, float32(b) / 0xffff, float32(a) / 0xffff}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func (c canvas) vertex(p vpt, cl [4]float32) {
	vtxBuf = append(vtxBuf, ebiten.Vertex{DstX: p.x, DstY: p.y, SrcX: 1.5, SrcY: 1.5,
		ColorR: cl[0], ColorG: cl[1], ColorB: cl[2], ColorA: cl[3]})
}

func (c canvas) flush() {
	if len(idxBuf) > 0 {
		c.dst.DrawTriangles32(vtxBuf, idxBuf, whiteSub, &triOp)
	}
	vtxBuf, idxBuf = vtxBuf[:0], idxBuf[:0]
}

// computeNormals 依 ptsBuf 算出每個點往外的斜接法向量（長度已含斜接倍率），放進 nrmBuf。
// closed=false 時兩端點只看相鄰那條邊。
func computeNormals(closed bool) {
	n := len(ptsBuf)
	nrmBuf = nrmBuf[:0]
	// 依多邊形方向決定哪一側是外面（螢幕座標 y 向下）
	sign := float32(1)
	if closed {
		var area float32
		for i := 0; i < n; i++ {
			a, b := ptsBuf[i], ptsBuf[(i+1)%n]
			area += a.x*b.y - b.x*a.y
		}
		if area < 0 {
			sign = -1
		}
	}
	edge := func(i int) vpt { // 第 i 條邊（i → i+1）的單位外法向量
		a, b := ptsBuf[i], ptsBuf[(i+1)%n]
		dx, dy := b.x-a.x, b.y-a.y
		l := float32(math.Hypot(float64(dx), float64(dy)))
		if l < 1e-6 {
			return vpt{}
		}
		return vpt{sign * dy / l, -sign * dx / l}
	}
	for i := 0; i < n; i++ {
		var e0, e1 vpt
		switch {
		case closed:
			e0, e1 = edge((i-1+n)%n), edge(i)
		case i == 0:
			e0, e1 = edge(0), edge(0)
		case i == n-1:
			e0, e1 = edge(n-2), edge(n-2)
		default:
			e0, e1 = edge(i-1), edge(i)
		}
		mx, my := e0.x+e1.x, e0.y+e1.y
		l := float32(math.Hypot(float64(mx), float64(my)))
		if l < 1e-6 {
			nrmBuf = append(nrmBuf, e1)
			continue
		}
		mx, my = mx/l, my/l
		// 斜接倍率 1/cos(θ/2)，限制在 4 倍以內避免尖角拉得太長
		scale := 1 / float32(math.Max(0.25, float64(mx*e1.x+my*e1.y)))
		nrmBuf = append(nrmBuf, vpt{mx * scale, my * scale})
	}
}

// fillConvex 把 ptsBuf 當成凸（或星形）多邊形填滿，外圍加羽化邊。
func (c canvas) fillConvex(col color.Color) {
	n := len(ptsBuf)
	if n < 3 {
		return
	}
	cl := premul(col)
	if cl[3] <= 0 {
		return
	}
	computeNormals(true)
	var cx, cy float32
	for _, p := range ptsBuf {
		cx += p.x
		cy += p.y
	}
	cx, cy = cx/float32(n), cy/float32(n)
	zero := [4]float32{}
	c.vertex(vpt{cx, cy}, cl) // 0：中心
	for i, p := range ptsBuf {
		m := nrmBuf[i]
		c.vertex(vpt{p.x - m.x*feather, p.y - m.y*feather}, cl)   // 1+2i：內圈（實色）
		c.vertex(vpt{p.x + m.x*feather, p.y + m.y*feather}, zero) // 2+2i：外圈（透明）
	}
	for i := 0; i < n; i++ {
		j := (i + 1) % n
		in0, out0 := uint32(1+2*i), uint32(2+2*i)
		in1, out1 := uint32(1+2*j), uint32(2+2*j)
		idxBuf = append(idxBuf, 0, in0, in1, in0, out0, out1, in0, out1, in1)
	}
	c.flush()
}

// strokePts 沿 ptsBuf 畫寬 width（邏輯單位）的線，兩側都有羽化邊。
func (c canvas) strokePts(closed bool, width float64, col color.Color) {
	n := len(ptsBuf)
	if n < 2 {
		return
	}
	cl := premul(col)
	half := float32(width*c.k) / 2
	if half < feather { // 比 1px 細：用透明度表現粗細
		for i := range cl {
			cl[i] *= 2 * half / (2 * feather)
		}
		half = feather
	}
	if cl[3] <= 0 {
		return
	}
	computeNormals(closed)
	zero := [4]float32{}
	offs := [4]float32{-(half + feather), -(half - feather), half - feather, half + feather}
	for i, p := range ptsBuf {
		m := nrmBuf[i]
		for k, o := range offs {
			cc := cl
			if k == 0 || k == 3 {
				cc = zero
			}
			c.vertex(vpt{p.x + m.x*o, p.y + m.y*o}, cc)
		}
	}
	segs := n - 1
	if closed {
		segs = n
	}
	for i := 0; i < segs; i++ {
		j := (i + 1) % n
		for k := uint32(0); k < 3; k++ {
			a0, a1 := uint32(4*i)+k, uint32(4*i)+k+1
			b0, b1 := uint32(4*j)+k, uint32(4*j)+k+1
			idxBuf = append(idxBuf, a0, b0, b1, a0, b1, a1)
		}
	}
	c.flush()
}

// textShadow 畫帶 1px 陰影的文字，用在疊在場景上的字。
func (c canvas) textShadow(x, y, h float64, str string, size float64, col color.RGBA, a align) {
	shadow := color.RGBA{0x1A, 0x10, 0x0A, col.A}
	c.textMid(x+0.8, y+0.8, h, str, size, shadow, a)
	c.textMid(x, y, h, str, size, col, a)
}

// mix 在兩個顏色間線性內插（t = 0 為 a，1 為 b）。
func mix(a, b color.RGBA, t float64) color.RGBA {
	t = clampF(t, 0, 1)
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), l(a.A, b.A)}
}

func lighten(c color.RGBA, t float64) color.RGBA { return mix(c, rgb(0xFF, 0xFF, 0xFF), t) }
func darken(c color.RGBA, t float64) color.RGBA  { return mix(c, rgb(0, 0, 0), t) }

// ---- 粒子特效 ----

type particle struct {
	x, y, vx, vy float64
	life, max    float64
	size         float64
	col          color.RGBA
	star         bool
}

// fx 是畫面上的短暫粒子（購買閃光、收小費），座標為整個畫面的邏輯座標。
type fx struct{ ps []particle }

// burst 從 (x, y) 向外噴出 n 顆粒子。
func (f *fx) burst(x, y float64, n int, col color.RGBA, seed float64) {
	for i := 0; i < n; i++ {
		a := seed + float64(i)*2*math.Pi/float64(n)
		sp := 40 + 30*math.Mod(float64(i)*0.618+seed, 1)
		f.ps = append(f.ps, particle{x: x, y: y, vx: math.Cos(a) * sp, vy: math.Sin(a)*sp - 20,
			max: 0.7, size: 2.2, col: col, star: i%2 == 0})
	}
}

func (f *fx) update(dt float64) {
	out := f.ps[:0]
	for _, p := range f.ps {
		p.life += dt
		if p.life >= p.max {
			continue
		}
		p.x += p.vx * dt
		p.y += p.vy * dt
		p.vy += 90 * dt
		p.vx *= 1 - 2*dt
		out = append(out, p)
	}
	f.ps = out
}

func (f *fx) draw(c canvas) {
	for _, p := range f.ps {
		a := 1 - p.life/p.max
		col := withAlpha(p.col, a)
		s := p.size * (0.6 + 0.4*a)
		if p.star {
			drawSparkle(c, p.x, p.y, s*1.6, col)
		} else {
			c.circle(p.x, p.y, s, col)
		}
	}
}

// drawSparkle 畫四角星形的閃光。
func drawSparkle(c canvas, x, y, r float64, col color.Color) {
	w := r * 0.3
	c.poly(col, x, y-r, x+w, y-w, x+r, y, x+w, y+w, x, y+r, x-w, y+w, x-r, y, x-w, y-w)
}

// ---- 小圖示 ----

// drawCoin 畫一枚金幣。
func drawCoin(c canvas, x, y, r float64) {
	c.circle(x, y+r*0.15, r, darken(colGold, 0.35))
	c.circle(x, y, r, colGold)
	c.ring(x, y, r*0.68, r*0.16, darken(colGold, 0.2))
	c.circle(x-r*0.35, y-r*0.35, r*0.18, lighten(colGold, 0.6))
}

// drawCup 畫外帶杯：杯身、杯蓋、杯套（杯套用飲品顏色）。(x, bottom) 是杯底中心。
func drawCup(c canvas, x, bottom, h float64, drink color.RGBA, locked bool) {
	w := h * 0.62
	body, lid, sleeve := colCream, rgb(0xE8, 0xE2, 0xD8), drink
	if locked {
		body, lid, sleeve = colGray, darken(colGray, 0.15), darken(colGray, 0.25)
	}
	top := bottom - h
	c.poly(body, x-w/2, top+h*0.18, x+w/2, top+h*0.18, x+w*0.38, bottom, x-w*0.38, bottom)
	c.poly(sleeve, x-w*0.47, top+h*0.42, x+w*0.47, top+h*0.42, x+w*0.43, top+h*0.72, x-w*0.43, top+h*0.72)
	c.roundRect(x-w*0.56, top+h*0.06, w*1.12, h*0.16, h*0.06, lid)
	c.rect(x-w*0.2, top, w*0.4, h*0.08, lid)
}
