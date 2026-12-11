//go:build !windows && !js

package platform

// screenCursor 在非 Windows 桌面不提供，拖動改用視窗內相對位移。
func screenCursor() (x, y int, ok bool) { return 0, 0, false }
