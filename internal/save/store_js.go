//go:build js

package save

import "syscall/js"

const (
	keyMain = "tts.save"
	keyBak  = "tts.save.bak"
)

type localStore struct{ ls js.Value }

// defaultStore 取得 localStorage；被瀏覽器拒絕（第三方 iframe、隱私模式）時回傳錯誤，遊戲改為不存檔。
func defaultStore() (st store, err error) {
	defer recoverJS(&err)
	ls := js.Global().Get("localStorage")
	if ls.IsUndefined() || ls.IsNull() {
		return nil, errNotFound
	}
	return &localStore{ls: ls}, nil
}

// recoverJS 把 JS 例外（SecurityError、配額不足）轉成 error，避免整個 wasm panic。
func recoverJS(err *error) {
	if r := recover(); r != nil {
		if je, ok := r.(js.Error); ok {
			*err = je
			return
		}
		panic(r)
	}
}

func (l *localStore) get(k string) (b []byte, err error) {
	defer recoverJS(&err)
	v := l.ls.Call("getItem", k)
	if v.IsNull() || v.IsUndefined() {
		return nil, errNotFound
	}
	return []byte(v.String()), nil
}

func (l *localStore) ReadMain() ([]byte, error)   { return l.get(keyMain) }
func (l *localStore) ReadBackup() ([]byte, error) { return l.get(keyBak) }
func (l *localStore) Location() string            { return "瀏覽器 localStorage（" + keyMain + "）" }

// WriteAtomic：先把舊主檔複製成 bak，再寫主檔。localStorage.setItem 本身是原子的。
func (l *localStore) WriteAtomic(b []byte) (err error) {
	defer recoverJS(&err)
	if old, e := l.get(keyMain); e == nil {
		l.ls.Call("setItem", keyBak, string(old))
	}
	l.ls.Call("setItem", keyMain, string(b))
	return nil
}

// QuarantineMain 只把主檔搬到 tts.save.<tag>。
func (l *localStore) QuarantineMain(tag string) (where string, err error) {
	defer recoverJS(&err)
	b, e := l.get(keyMain)
	if e != nil {
		return "", e
	}
	l.ls.Call("setItem", keyMain+"."+tag, string(b))
	l.ls.Call("removeItem", keyMain)
	return "localStorage：" + keyMain + "." + tag, nil
}

func (l *localStore) Quarantine(tag string) (where string, err error) {
	defer recoverJS(&err)
	moved := ""
	for _, p := range [][2]string{{keyMain, keyMain + "." + tag}, {keyBak, keyBak + "." + tag}} {
		if b, err := l.get(p[0]); err == nil {
			l.ls.Call("setItem", p[1], string(b))
			l.ls.Call("removeItem", p[0])
			if moved == "" {
				moved = "localStorage：" + p[1]
			}
		}
	}
	return moved, nil
}
