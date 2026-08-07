//go:build windows

package main

import (
	"syscall"
	"unsafe"
)

// showMessage is a variable so tests can silence the popup.
var showMessage = realShowMessage

// realShowMessage displays a native message box (Windows only).
func realShowMessage(title, text string) {
	user32 := syscall.NewLazyDLL("user32.dll")
	proc := user32.NewProc("MessageBoxW")
	titlePtr, _ := syscall.UTF16PtrFromString(title)
	textPtr, _ := syscall.UTF16PtrFromString(text)
	proc.Call(0,
		uintptr(unsafe.Pointer(textPtr)),
		uintptr(unsafe.Pointer(titlePtr)),
		0)
}
