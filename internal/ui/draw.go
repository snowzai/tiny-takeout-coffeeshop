package ui

import (
	"bytes"
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// 調色盤：暖色咖啡系。
var (
	colBG       = rgb(0x2B, 0x1D, 0x16)
	colPanel    = rgb(0x3A, 0x2A, 0x20)
	colPanel2   = rgb(0x4A, 0x36, 0x2A)
	colLine     = rgb(0x5C, 0x45, 0x36)
	colCream    = rgb(0xF3, 0xE5, 0xC8)
	colDim      = rgb(0xBF, 0xA9, 0x8A)
	colMuted    = rgb(0x8A, 0x77, 0x66)
	colGreen    = rgb(0x6D, 0xBE, 0x6A)
	colGreenDk  = rgb(0x3E, 0x7A, 0x3C)
	colGray     = rgb(0x6B, 0x5B, 0x4E)
	colRed      = rgb(0xE0, 0x60, 0x4F)
	colGold     = rgb(0xF2, 0xC1, 0x4E)
	colWall     = rgb(0x5A, 0x3E, 0x2E)
	colWallDk   = rgb(0x4B, 0x33, 0x26)
	colFloor    = rgb(0x7A, 0x56, 0x3E)
	colCounter  = rgb(0x8B, 0x5E, 0x3C)
	colCounterT = rgb(0xB0, 0x7D, 0x52)
	colWalk     = rgb(0xCF, 0xC6, 0xB8)
	colWalkLine = rgb(0xB9, 0xAF, 0xA0)
	colSkin     = rgb(0xF0, 0xC8, 0xA0)
	colApron    = rgb(0x2F, 0x5D, 0x50)
	colOverlay  = color.RGBA{0, 0, 0, 0xA0}
)

var shirtColors = []color.RGBA{
	rgb(0xD9, 0x6C, 0x4F), rgb(0x4F, 0x8F, 0xD9), rgb(0x8E, 0x6F, 0xC9), rgb(0x5F, 0xB0, 0x8A),
	rgb(0xE0, 0xA8, 0x3C), rgb(0xC9, 0x5F, 0x8F), rgb(0x60, 0x70, 0x80), rgb(0x9A, 0xB8, 0x4A),
}

// drinkColors 對應 sim.Drinks，用在進度條與杯子。
var drinkColors = []color.RGBA{
	rgb(0x5A, 0x3A, 0x22), rgb(0xC8, 0x9B, 0x6A), rgb(0xE6, 0xD2, 0xB0),
	rgb(0xD4, 0x8A, 0x3A), rgb(0x8A, 0x4A, 0x2A), rgb(0xD0, 0x5A, 0x7A),
}

func rgb(r, g, b uint8) color.RGBA { return color.RGBA{r, g, b, 0xFF} }

func withAlpha(c color.RGBA, a float64) color.RGBA {
	if a < 0 {
		a = 0
	} else if a > 1 {
		a = 1
	}
	return color.RGBA{uint8(float64(c.R) * a), uint8(float64(c.G) * a), uint8(float64(c.B) * a), uint8(255 * a)}
}

// fonts 依「邏輯字級 × 縮放」快取字面，讓任何縮放下文字都以原生解析度繪製。
type fonts struct {
	src   *text.GoTextFaceSource
	cache map[float64]*text.GoTextFace
}

func newFonts(ttf []byte) (*fonts, error) {
	src, err := text.NewGoTextFaceSource(bytes.NewReader(ttf))
	if err != nil {
		return nil, err
	}
	return &fonts{src: src, cache: map[float64]*text.GoTextFace{}}, nil
}

// face 回傳指定像素大小的字型。大小先取到 0.5px 的整數倍：每個大小都有自己的字形快取，
// 若大小每幀連續變化（例如動畫），快取會無限長大、吃掉上百 MB。
func (f *fonts) face(px float64) *text.GoTextFace {
	px = math.Max(1, math.Round(px*2)/2)
	if fc, ok := f.cache[px]; ok {
		return fc
	}
	fc := &text.GoTextFace{Source: f.src, Size: px}
	f.cache[px] = fc
	return fc
}

// canvas 以邏輯座標（320 寬）繪圖，內部乘上 k 轉成實際像素。
// mx, my 是游標的邏輯座標，down 表示正在按住（未拖動）；按鈕用來畫滑過與按下的樣子。
type canvas struct {
	dst    *ebiten.Image
	k      float64
	f      *fonts
	mx, my float64
	down   bool
}

// hover 判斷游標是否在 r 上。
func (c canvas) hover(r rectF) bool { return r.has(c.mx, c.my) }

func (c canvas) s(v float64) float32 { return float32(v * c.k) }

func (c canvas) rect(x, y, w, h float64, col color.Color) {
	vector.FillRect(c.dst, c.s(x), c.s(y), c.s(w), c.s(h), col, false)
}

func (c canvas) frame(x, y, w, h, width float64, col color.Color) {
	vector.StrokeRect(c.dst, c.s(x), c.s(y), c.s(w), c.s(h), c.s(width), col, false)
}

type align int

const (
	alignLeft align = iota
	alignCenter
	alignRight
)

// text 以 (x, y) 為文字框上緣繪製；align 決定 x 是左、中、右。
func (c canvas) text(x, y float64, str string, size float64, col color.Color, a align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x*c.k, y*c.k)
	op.ColorScale.ScaleWithColor(col)
	switch a {
	case alignCenter:
		op.PrimaryAlign = text.AlignCenter
	case alignRight:
		op.PrimaryAlign = text.AlignEnd
	}
	text.Draw(c.dst, str, c.f.face(size*c.k), op)
}

// textMid 讓文字在 [y, y+h] 垂直置中。
func (c canvas) textMid(x, y, h float64, str string, size float64, col color.Color, a align) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x*c.k, (y+h/2)*c.k)
	op.ColorScale.ScaleWithColor(col)
	op.SecondaryAlign = text.AlignCenter
	switch a {
	case alignCenter:
		op.PrimaryAlign = text.AlignCenter
	case alignRight:
		op.PrimaryAlign = text.AlignEnd
	}
	text.Draw(c.dst, str, c.f.face(size*c.k), op)
}

// button 畫一個圓角按鈕。enabled=false 時為灰色；hot=true 為亮綠（主要動作、已選取）。
// 滑過時變亮，按住時往下沉 1px。
func (c canvas) button(r rectF, label string, size float64, enabled, hot bool) {
	c.buttonFill(r, label, size, enabled, hot, -1)
}

// buttonFill 同 button；fill ∈ [0, 1) 時在灰色按鈕上畫出存錢進度。
func (c canvas) buttonFill(r rectF, label string, size float64, enabled, hot bool, fill float64) {
	bg, fg := colGreenDk, colCream
	switch {
	case !enabled:
		bg, fg = colGray, colDim
	case hot:
		bg = colGreen
	}
	pressed := enabled && c.down && c.hover(r)
	if enabled && c.hover(r) && !pressed {
		bg = lighten(bg, 0.12)
	}
	y := r.y
	if pressed {
		y++
	} else {
		c.roundRect(r.x, r.y+1.5, r.w, r.h, 4, darken(bg, 0.4))
	}
	c.roundRect(r.x, y, r.w, r.h, 4, bg)
	if !enabled && fill > 0 {
		w := math.Max(8, r.w*clampF(fill, 0, 1))
		c.fillRound(r.x, y, w, r.h, [4]float64{4, 0, 0, 4}, withAlpha(colGreenDk, 0.55))
		if w < r.w {
			c.rect(r.x+w-1, y, 1, r.h, withAlpha(colGreen, 0.7))
		}
	}
	c.rect(r.x+3, y+1, r.w-6, 1, withAlpha(rgb(0xFF, 0xFF, 0xFF), 0.18))
	c.textMid(r.x+r.w/2, y, r.h-1, label, size, fg, alignCenter)
}

// ghostButton 是次要按鈕（例如「取消」）：外框、無底色。
func (c canvas) ghostButton(r rectF, label string, size float64) {
	bg := colPanel2
	if c.hover(r) {
		bg = lighten(bg, 0.08)
	}
	y := r.y
	if c.down && c.hover(r) {
		y++
	}
	c.roundRect(r.x, y, r.w, r.h, 4, bg)
	c.roundFrame(r.x, y, r.w, r.h, 4, 1, colDim)
	c.textMid(r.x+r.w/2, y, r.h-1, label, size, colCream, alignCenter)
}

// rectF 是邏輯座標的矩形，用於繪圖與點擊判定。
type rectF struct{ x, y, w, h float64 }

func (r rectF) has(px, py float64) bool {
	return px >= r.x && px < r.x+r.w && py >= r.y && py < r.y+r.h
}

// imageRect 把實際像素座標轉成 image.Rectangle（用於 SubImage 裁切）。
func imageRect(x0, y0, x1, y1 float64) image.Rectangle {
	return image.Rect(int(math.Floor(x0)), int(math.Floor(y0)), int(math.Ceil(x1)), int(math.Ceil(y1)))
}

func asImage(img image.Image) *ebiten.Image { return img.(*ebiten.Image) }
