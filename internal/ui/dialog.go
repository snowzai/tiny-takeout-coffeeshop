package ui

import (
	"math"
	"strconv"
	"strings"
	"unicode/utf8"
)

// dialog 是置中的對話框。report = true 為非阻擋型（離線報告），遊戲照跑。
type dialog struct {
	title   string
	lines   []string
	buttons []dialogButton
	report  bool
}

type dialogButton struct {
	label   string
	primary bool
	danger  bool
	act     func()
	// enabledAfter > 0 時按鈕要等倒數結束才能按（重置存檔的防呆）。
	enabledAfter float64
}

const (
	dlgW     = 272.0
	dlgLineH = 17.0
	dlgBtnH  = 26.0
)

func (d *dialog) rect(lh float64) rectF {
	h := 36 + float64(len(d.lines))*dlgLineH + 12
	if len(d.buttons) > 0 {
		h += dlgBtnH + 10
	}
	if lh < h+8 { // 迷你條放不下時，呼叫端會先展開
		return rectF{(W - dlgW) / 2, 4, dlgW, h}
	}
	return rectF{(W - dlgW) / 2, (lh - h) / 2, dlgW, h}
}

func (d *dialog) buttonRects(lh float64) []rectF {
	r := d.rect(lh)
	n := float64(len(d.buttons))
	if n == 0 {
		return nil
	}
	gap := 8.0
	bw := (r.w - 24 - gap*(n-1)) / n
	out := make([]rectF, len(d.buttons))
	for i := range d.buttons {
		out[i] = rectF{r.x + 12 + float64(i)*(bw+gap), r.y + r.h - dlgBtnH - 10, bw, dlgBtnH}
	}
	return out
}

func (d *dialog) draw(c canvas, lh float64) {
	c.rect(0, 0, W, lh, colOverlay)
	r := d.rect(lh)
	drawPanel(c, r)
	c.textMid(r.x+r.w/2, r.y, 28, d.title, 13, colGold, alignCenter)
	for i, ln := range d.lines {
		c.textMid(r.x+r.w/2, r.y+36+float64(i)*dlgLineH, dlgLineH, ln, 11, colCream, alignCenter)
	}
	for i, br := range d.buttonRects(lh) {
		b := d.buttons[i]
		label := b.label
		enabled := b.enabledAfter <= 0
		if !enabled {
			label += "（" + strconv.Itoa(int(math.Ceil(b.enabledAfter))) + "）"
		}
		if b.danger && enabled {
			bg := colRed
			if c.hover(br) {
				bg = lighten(bg, 0.12)
			}
			c.roundRect(br.x, br.y+1.5, br.w, br.h, 4, darken(colRed, 0.4))
			c.roundRect(br.x, br.y, br.w, br.h, 4, bg)
			c.textMid(br.x+br.w/2, br.y, br.h, label, 12, colCream, alignCenter)
			continue
		}
		if enabled && !b.primary {
			c.ghostButton(br, label, 12)
			continue
		}
		c.button(br, label, 12, enabled, b.primary)
	}
}

// drawPanel 畫對話框 / 設定的底板：陰影、圓角、標題列。
func drawPanel(c canvas, r rectF) {
	c.roundRect(r.x+2, r.y+4, r.w, r.h, 8, withAlpha(rgb(0, 0, 0), 0.35))
	c.roundRect(r.x, r.y, r.w, r.h, 8, colPanel)
	c.fillRound(r.x, r.y, r.w, 28, [4]float64{8, 8, 0, 0}, colPanel2)
	c.roundFrame(r.x, r.y, r.w, r.h, 8, 1, colLine)
}

// update 讓有倒數的按鈕前進。
func (d *dialog) update(dt float64) {
	for i := range d.buttons {
		if d.buttons[i].enabledAfter > 0 {
			d.buttons[i].enabledAfter -= dt
		}
	}
}

// click 回傳是否點到按鈕（並執行）。
func (d *dialog) click(x, y, lh float64) bool {
	for i, br := range d.buttonRects(lh) {
		if br.has(x, y) && d.buttons[i].enabledAfter <= 0 {
			d.buttons[i].act()
			return true
		}
	}
	return false
}

// fitLines 把 wrapPath 的結果限制在 max 行：超過時最後一行改成「…」加原路徑的結尾，
// 讓最後的資料夾或檔名一定看得到。
func fitLines(lines []string, max int) []string {
	if len(lines) <= max || max < 1 {
		return lines
	}
	tail := []rune(strings.Join(lines[max-1:], ""))
	const n = 34
	if len(tail) > n-1 {
		tail = tail[len(tail)-(n-1):]
	}
	out := append([]string{}, lines[:max-1]...)
	return append(out, "…"+string(tail))
}

// wrapPath 把長路徑切成每行約 34 字元，放得進對話框。
func wrapPath(p string) []string {
	const n = 34
	if p == "" {
		return nil
	}
	var out []string
	for utf8.RuneCountInString(p) > n {
		r := []rune(p)
		cut := n
		if i := strings.LastIndexAny(string(r[:n]), `\/`); i > n/2 {
			cut = utf8.RuneCountInString(string(r[:n])[:i+1])
		}
		out = append(out, string(r[:cut]))
		p = string(r[cut:])
	}
	return append(out, p)
}
