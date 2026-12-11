//go:build js

package main

import (
	"fmt"
	"syscall/js"

	"tinytakeout/internal/ui"
)

func appDir() string { return "" }

func setupLog() (func(string, ...any), func()) {
	console := js.Global().Get("console")
	return func(format string, args ...any) {
		console.Call("log", "[tiny-takeout] "+fmt.Sprintf(format, args...))
	}, func() {}
}

// hookHost 在分頁隱藏或關閉時立即存檔（之後 rAF 會停，Update 不會再跑），
// 關頁時再釋放分頁鎖，讓重新整理或新分頁不必等鎖過期。
func hookHost(g *ui.Game, release func()) {
	doc := js.Global().Get("document")
	onHide := js.FuncOf(func(this js.Value, args []js.Value) any {
		if doc.Get("visibilityState").String() == "hidden" {
			g.SaveFromHost()
		}
		return nil
	})
	onPageHide := js.FuncOf(func(this js.Value, args []js.Value) any {
		g.SaveFromHost()
		release()
		return nil
	})
	// 從往返快取（bfcache）還原時鎖已釋放、心跳已停，重新載入以重新取得鎖。
	onPageShow := js.FuncOf(func(this js.Value, args []js.Value) any {
		if len(args) > 0 && args[0].Get("persisted").Truthy() {
			js.Global().Get("location").Call("reload")
		}
		return nil
	})
	doc.Call("addEventListener", "visibilitychange", onHide)
	js.Global().Call("addEventListener", "pagehide", onPageHide)
	js.Global().Call("addEventListener", "pageshow", onPageShow)
}
