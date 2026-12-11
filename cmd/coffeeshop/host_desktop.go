//go:build !js

package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"tinytakeout/internal/save"
	"tinytakeout/internal/ui"
)

const logLimit = 1 << 20 // 1 MB

func appDir() string {
	dir, err := save.AppDir()
	if err != nil {
		return os.TempDir()
	}
	return dir
}

// setupLog 寫入設定資料夾的 log.txt；超過 1 MB 時把舊的改名為 log.old.txt。
func setupLog() (func(string, ...any), func()) {
	path := filepath.Join(appDir(), "log.txt")
	if st, err := os.Stat(path); err == nil && st.Size() > logLimit {
		os.Rename(path, filepath.Join(appDir(), "log.old.txt"))
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return func(format string, args ...any) { fmt.Fprintf(os.Stderr, format+"\n", args...) }, func() {}
	}
	l := log.New(f, "", log.LstdFlags)
	return func(format string, args ...any) { l.Printf(format, args...) }, func() { f.Close() }
}

func hookHost(*ui.Game, func()) {}
