//go:build !js

package save

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// AppDirName 是設定資料夾名稱（%AppData%\tiny-takeout-coffeeshop）。
const AppDirName = "tiny-takeout-coffeeshop"

// AppDir 回傳存檔、log、實例鎖所在的資料夾，必要時建立。
func AppDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, AppDirName)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	return dir, nil
}

type fileStore struct{ dir string }

func defaultStore() (store, error) {
	dir, err := AppDir()
	if err != nil {
		return nil, err
	}
	return &fileStore{dir: dir}, nil
}

// NewDirManager 建立使用指定資料夾的 Manager（測試與工具用）。
func NewDirManager(dir string) *Manager {
	return &Manager{st: &fileStore{dir: dir}, now: timeNow}
}

func (f *fileStore) main() string { return filepath.Join(f.dir, "save.json") }
func (f *fileStore) bak() string  { return filepath.Join(f.dir, "save.bak.json") }
func (f *fileStore) tmp() string  { return filepath.Join(f.dir, "save.json.tmp") }

func readFile(p string) ([]byte, error) {
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, errNotFound
	}
	return b, err
}

func (f *fileStore) ReadMain() ([]byte, error)   { return readFile(f.main()) }
func (f *fileStore) ReadBackup() ([]byte, error) { return readFile(f.bak()) }
func (f *fileStore) Location() string            { return f.dir }

// writeFileSync 寫入 path 並 fsync。
func writeFileSync(path string, b []byte) error {
	f, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}
	if _, err := f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err := f.Sync(); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// WriteAtomic：寫 tmp → 把目前主檔「複製」成 bak（經 bak.tmp 改名）→ tmp 改名覆蓋主檔。
// 主檔在任何時間點都存在且完整；任一步中斷，最壞情況是主檔仍為上一次的存檔。
func (f *fileStore) WriteAtomic(b []byte) error {
	if err := writeFileSync(f.tmp(), b); err != nil {
		return err
	}
	if old, err := os.ReadFile(f.main()); err == nil {
		bakTmp := f.bak() + ".tmp"
		if err := writeFileSync(bakTmp, old); err != nil {
			return fmt.Errorf("保留舊存檔為備份失敗：%w", err)
		}
		if err := os.Rename(bakTmp, f.bak()); err != nil {
			return fmt.Errorf("保留舊存檔為備份失敗：%w", err)
		}
	} else if !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("讀取舊存檔失敗：%w", err)
	}
	return os.Rename(f.tmp(), f.main())
}

// QuarantineMain 只把主檔改名為 save.<tag>.json。
func (f *fileStore) QuarantineMain(tag string) (string, error) {
	to := filepath.Join(f.dir, "save."+tag+".json")
	if err := os.Rename(f.main(), to); err != nil {
		return "", err
	}
	return to, nil
}

// Quarantine 把主檔與備份改名為 save.<tag>.json / save.bak.<tag>.json，不刪除。
func (f *fileStore) Quarantine(tag string) (string, error) {
	moved := ""
	for _, p := range []struct{ from, to string }{
		{f.main(), filepath.Join(f.dir, "save."+tag+".json")},
		{f.bak(), filepath.Join(f.dir, "save.bak."+tag+".json")},
	} {
		if _, err := os.Stat(p.from); err != nil {
			continue
		}
		if err := os.Rename(p.from, p.to); err != nil {
			return moved, err
		}
		if moved == "" {
			moved = p.to
		}
	}
	if moved == "" {
		return f.dir, nil
	}
	return moved, nil
}
