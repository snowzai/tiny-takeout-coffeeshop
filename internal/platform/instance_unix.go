//go:build !windows && !js

package platform

import (
	"errors"
	"os"
	"path/filepath"
	"syscall"
)

// AcquireInstanceLock 在設定資料夾的 instance.lock 上加 flock。
func AcquireInstanceLock(dir string) (release func(), err error) {
	f, err := os.OpenFile(filepath.Join(dir, "instance.lock"), os.O_CREATE|os.O_RDWR, 0o644)
	if err != nil {
		return nil, err
	}
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		f.Close()
		if errors.Is(err, syscall.EWOULDBLOCK) {
			return nil, ErrInstanceLocked
		}
		return nil, err
	}
	return func() { syscall.Flock(int(f.Fd()), syscall.LOCK_UN); f.Close() }, nil
}
