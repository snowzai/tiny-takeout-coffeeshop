//go:build !js

// Package platform 封裝平台差異：視窗操作（置頂、迷你、拖動、位置）與單一實例鎖。
package platform

import "github.com/hajimehoshi/ebiten/v2"

// Window 是桌面視窗操作。座標單位皆為 device-independent pixels（DIP），
// 且依 Ebitengine 的定義以「視窗目前所在螢幕」的左上角為原點。
type Window struct {
	dragging bool
	ox, oy   float64 // 按下時游標在視窗內的位置（DIP），相對模式用
	abs      bool    // true = 用螢幕絕對游標位置（Windows）
	sx, sy   int     // 上一個 tick 的螢幕游標位置（實體像素）
	fx, fy   float64 // 尚未套用的小數位移（DIP）
}

// Supported 表示是否支援視窗操作（wasm 為 false）。
func (w *Window) Supported() bool { return true }

// SetPinned 設定是否置頂。
func (w *Window) SetPinned(on bool) { ebiten.SetWindowFloating(on) }

// Resize 調整視窗大小並維持下緣位置（迷你條往上展開、往下收合），
// 之後把整個視窗夾回目前螢幕內，避免標題列跑到螢幕外而無法再拖動。
func (w *Window) Resize(width, height int) {
	x, y := ebiten.WindowPosition()
	_, oldH := ebiten.WindowSize()
	ebiten.SetWindowSize(width, height)
	if oldH > 0 {
		y += oldH - height
	}
	x, y = clampToMonitor(x, y, width, height)
	ebiten.SetWindowPosition(x, y)
}

// clampToMonitor 把視窗夾進目前螢幕；取不到螢幕大小時原樣回傳。
func clampToMonitor(x, y, width, height int) (int, int) {
	m := ebiten.Monitor()
	if m == nil {
		return x, y
	}
	mw, mh := m.Size()
	if mw <= 0 || mh <= 0 {
		return x, y
	}
	return clampRect(x, y, width, height, mw, mh)
}

// clampRect 讓 (x, y, w, h) 完整落在 (0, 0, mw, mh) 內；視窗比螢幕大時靠左上。
func clampRect(x, y, w, h, mw, mh int) (int, int) {
	x = max(0, min(x, mw-w))
	y = max(0, min(y, mh-h))
	return x, y
}

// BeginDrag 開始拖動。cx, cy 為游標在視窗內的 DIP 座標。
func (w *Window) BeginDrag(cx, cy float64) {
	w.dragging, w.ox, w.oy = true, cx, cy
	w.sx, w.sy, w.abs = screenCursor()
	w.fx, w.fy = 0, 0
}

// UpdateDrag 依游標位移移動視窗。
func (w *Window) UpdateDrag(cx, cy float64) {
	if !w.dragging {
		return
	}
	if w.abs {
		// 每個 tick 以「目前視窗位置 + 本 tick 的螢幕游標位移」累加：
		// 游標位移用絕對座標，不受視窗移動影響；視窗位置每次重讀，跨螢幕時原點改變也不會跳位。
		x, y, ok := screenCursor()
		if !ok {
			return
		}
		dsf := 1.0
		if m := ebiten.Monitor(); m != nil {
			dsf = m.DeviceScaleFactor()
		}
		w.fx += float64(x-w.sx) / dsf
		w.fy += float64(y-w.sy) / dsf
		w.sx, w.sy = x, y
		dx, dy := int(w.fx), int(w.fy)
		if dx == 0 && dy == 0 {
			return
		}
		w.fx -= float64(dx)
		w.fy -= float64(dy)
		wx, wy := ebiten.WindowPosition()
		ebiten.SetWindowPosition(wx+dx, wy+dy)
		return
	}
	dx, dy := int(cx-w.ox), int(cy-w.oy)
	if dx == 0 && dy == 0 {
		return
	}
	x, y := ebiten.WindowPosition()
	ebiten.SetWindowPosition(x+dx, y+dy)
}

// EndDrag 結束拖動。若標題列被拖出螢幕上緣，拉回 y = 0（左右與下方允許部分出界）。
func (w *Window) EndDrag() {
	w.dragging = false
	if x, y := ebiten.WindowPosition(); y < 0 {
		ebiten.SetWindowPosition(x, 0)
	}
}

// Dragging 表示是否正在拖動。
func (w *Window) Dragging() bool { return w.dragging }

// Position 回傳視窗左上角位置（相對目前螢幕）。
func (w *Window) Position() (int, int) { return ebiten.WindowPosition() }

// Place 把視窗放到 (x, y)；若 placed 為 false 或位置有一半以上在螢幕外，改放右下角。
// 回傳實際放置的位置。需在主迴圈開始後呼叫（Monitor 才有值）。
func (w *Window) Place(placed bool, x, y, width, height int) (int, int) {
	mw, mh := 0, 0
	if m := ebiten.Monitor(); m != nil {
		mw, mh = m.Size()
	}
	if mw == 0 || mh == 0 {
		if placed {
			ebiten.SetWindowPosition(x, y)
		}
		return x, y
	}
	if !placed || !mostlyVisible(x, y, width, height, mw, mh) {
		// 右邊留 16，下面多留工作列的高度。
		x, y = mw-width-16, mh-height-64
	}
	ebiten.SetWindowPosition(x, y)
	return x, y
}

// ScreenSize 回傳視窗目前所在螢幕的大小（DIP）；取不到時回傳 0, 0。
func (w *Window) ScreenSize() (int, int) {
	if m := ebiten.Monitor(); m != nil {
		return m.Size()
	}
	return 0, 0
}

// mostlyVisible 判斷視窗矩形是否至少一半落在螢幕內。
func mostlyVisible(x, y, w, h, mw, mh int) bool {
	ix := max(0, min(x+w, mw)-max(x, 0))
	iy := max(0, min(y+h, mh)-max(y, 0))
	return ix*iy*2 >= w*h
}
