//go:build windows

package fileopen

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	shell32       = syscall.NewLazyDLL("shell32.dll")
	shellExecuteW = shell32.NewProc("ShellExecuteW")
)

// Open asks Windows to perform the same default "open" action used by Explorer.
func Open(path string) error {
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return err
	}
	file, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return err
	}

	result, _, callErr := shellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(file)),
		0,
		0,
		1, // SW_SHOWNORMAL
	)
	if result <= 32 {
		if callErr != syscall.Errno(0) {
			return fmt.Errorf("Windows could not open %q: %w", path, callErr)
		}
		return fmt.Errorf("Windows could not open %q (ShellExecute code %d)", path, result)
	}
	return nil
}
