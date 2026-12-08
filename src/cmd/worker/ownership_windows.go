package main

import (
	"errors"
	"fmt"
	"syscall"
	"unsafe"
)

// All copies of this worker share these names on the Windows host.
func claimVCI() (func(), error) {
	kernel := syscall.NewLazyDLL("kernel32.dll")
	name, err := syscall.UTF16PtrFromString(`Global\MyToyotaDiagnostics-J2534-04.04`)
	if err != nil {
		return nil, err
	}
	h, _, callErr := kernel.NewProc("CreateMutexW").Call(0, 0, uintptr(unsafe.Pointer(name)))
	if h == 0 {
		return nil, fmt.Errorf("J2534 lock: %w", callErr)
	}
	closeLock := func() { syscall.CloseHandle(syscall.Handle(h)) }
	if errors.Is(callErr, syscall.ERROR_ALREADY_EXISTS) {
		closeLock()
		return nil, fmt.Errorf("J2534 worker уже работает")
	}
	return closeLock, nil
}
