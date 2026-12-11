//go:build windows

package platform

import (
	"syscall"
	"unsafe"
)

const errorAlreadyExists = 183

var (
	kernel32        = syscall.NewLazyDLL("kernel32.dll")
	procCreateMutex = kernel32.NewProc("CreateMutexW")
)

// AcquireInstanceLock 以具名 mutex 確保同一使用者只開一個實例。
// 程式結束時作業系統會自動釋放 mutex，當機也不會留下鎖。
func AcquireInstanceLock(string) (release func(), err error) {
	name, err := syscall.UTF16PtrFromString(`Local\TinyTakeoutCoffeeshop`)
	if err != nil {
		return nil, err
	}
	h, _, callErr := procCreateMutex.Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return nil, callErr
	}
	if errno, ok := callErr.(syscall.Errno); ok && errno == errorAlreadyExists {
		syscall.CloseHandle(syscall.Handle(h))
		return nil, ErrInstanceLocked
	}
	return func() { syscall.CloseHandle(syscall.Handle(h)) }, nil
}
