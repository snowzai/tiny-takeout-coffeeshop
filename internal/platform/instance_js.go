//go:build js

package platform

import (
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"sync"
	"syscall/js"
	"time"
)

const (
	lockKey       = "tts.lock"
	tabKey        = "tts.tab"
	lockHeartbeat = 2 * time.Second
	lockStale     = 6 * time.Second
)

// AcquireInstanceLock 確保同一個瀏覽器只有一個分頁在跑遊戲。
// 優先用 Web Locks API：鎖由瀏覽器管理，分頁關閉或當掉時自動釋放，也不會被其他分頁搶走。
// 重新整理時舊頁面可能還沒釋放鎖，所以最多等 1.5 秒再判定為多開。
// 瀏覽器不支援 Web Locks 時退回 localStorage 心跳鎖。
func AcquireInstanceLock(string) (release func(), err error) {
	locks := js.Global().Get("navigator").Get("locks")
	if locks.IsUndefined() || locks.IsNull() {
		return acquireStorageLock()
	}
	return acquireWebLock(locks)
}

const webLockName = "tiny-takeout-coffeeshop"

func acquireWebLock(locks js.Value) (release func(), err error) {
	defer func() {
		if r := recover(); r != nil {
			release, err = nil, fmt.Errorf("Web Locks 失敗：%v", r)
		}
	}()
	result := make(chan bool, 1)
	var resolveHold js.Value
	// 取得鎖後回傳一個不會自己結束的 Promise，鎖會一直持有到 release 呼叫 resolve。
	executor := js.FuncOf(func(this js.Value, a []js.Value) any {
		resolveHold = a[0]
		return nil
	})
	onLock := js.FuncOf(func(this js.Value, a []js.Value) any {
		if len(a) == 0 || a[0].IsNull() { // ifAvailable 模式下沒拿到
			result <- false
			return nil
		}
		p := js.Global().Get("Promise").New(executor)
		result <- true
		return p
	})
	onFail := js.FuncOf(func(this js.Value, a []js.Value) any {
		select {
		case result <- false: // 等待逾時（AbortError）
		default:
		}
		return nil
	})
	opts := js.Global().Get("Object").New()
	if timeout := js.Global().Get("AbortSignal").Get("timeout"); timeout.Type() == js.TypeFunction {
		opts.Set("signal", js.Global().Get("AbortSignal").Call("timeout", 1500))
	} else {
		opts.Set("ifAvailable", true)
	}
	locks.Call("request", webLockName, opts, onLock).Call("catch", onFail)
	if !<-result {
		return nil, ErrInstanceLocked
	}
	var once sync.Once
	return func() {
		once.Do(func() {
			if resolveHold.Type() == js.TypeFunction {
				resolveHold.Invoke()
			}
		})
	}, nil
}

// acquireStorageLock 是不支援 Web Locks 時的備案：localStorage 放分頁 ID 與心跳時間，
// 超過 6 秒沒更新視為失效。分頁 ID 記在 sessionStorage，同一分頁重新整理時可直接接手。
// 限制：分頁長時間在背景、計時器被瀏覽器節流時，鎖可能被其他分頁取得。
func acquireStorageLock() (release func(), err error) {
	defer func() {
		if r := recover(); r != nil {
			release, err = nil, fmt.Errorf("localStorage 無法使用：%v", r)
		}
	}()
	ls := js.Global().Get("localStorage")
	ss := js.Global().Get("sessionStorage")
	prev := ""
	if v := ss.Call("getItem", tabKey); !v.IsNull() {
		prev = v.String()
	}
	id := fmt.Sprintf("%x", rand.Uint64())
	if v := ls.Call("getItem", lockKey); !v.IsNull() {
		owner, ts, ok := strings.Cut(v.String(), "|")
		if ok && owner != prev {
			if ms, e := strconv.ParseInt(ts, 10, 64); e == nil &&
				time.Since(time.UnixMilli(ms)) < lockStale {
				return nil, ErrInstanceLocked
			}
		}
	}
	write := func() { ls.Call("setItem", lockKey, id+"|"+strconv.FormatInt(time.Now().UnixMilli(), 10)) }
	ss.Call("setItem", tabKey, id)
	write()
	stop := make(chan struct{})
	go func() {
		t := time.NewTicker(lockHeartbeat)
		defer t.Stop()
		for {
			select {
			case <-t.C:
				write()
			case <-stop:
				return
			}
		}
	}()
	var once sync.Once
	return func() {
		once.Do(func() { close(stop) })
		if v := ls.Call("getItem", lockKey); !v.IsNull() && strings.HasPrefix(v.String(), id+"|") {
			ls.Call("removeItem", lockKey)
		}
	}, nil
}
