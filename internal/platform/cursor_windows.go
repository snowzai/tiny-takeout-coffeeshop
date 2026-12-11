//go:build windows

package platform

import (
	"syscall"
	"unsafe"
)

var (
	user32           = syscall.NewLazyDLL("user32.dll")
	procGetCursorPos = user32.NewProc("GetCursorPos")
)

// screenCursor 回傳游標在整個桌面上的位置（實體像素）。
// 拖動視窗時用絕對位置計算位移，視窗移動不會影響讀值。
func screenCursor() (x, y int, ok bool) {
	var pt struct{ X, Y int32 }
	r, _, _ := procGetCursorPos.Call(uintptr(unsafe.Pointer(&pt)))
	if r == 0 {
		return 0, 0, false
	}
	return int(pt.X), int(pt.Y), true
}
