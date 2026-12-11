//go:build js

// Package platform 封裝平台差異：視窗操作（置頂、迷你、拖動、位置）與單一實例鎖。
package platform

// Window 在 wasm 版不做任何事，UI 依 Supported() 隱藏視窗按鈕。
type Window struct{}

func (w *Window) Supported() bool                           { return false }
func (w *Window) SetPinned(bool)                            {}
func (w *Window) Resize(int, int)                           {}
func (w *Window) BeginDrag(float64, float64)                {}
func (w *Window) UpdateDrag(float64, float64)               {}
func (w *Window) EndDrag()                                  {}
func (w *Window) Dragging() bool                            { return false }
func (w *Window) Position() (int, int)                      { return 0, 0 }
func (w *Window) ScreenSize() (int, int)                    { return 0, 0 }
func (w *Window) Place(bool, int, int, int, int) (int, int) { return 0, 0 }
