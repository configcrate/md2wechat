//go:build !windows

package main

// showMessage is a no-op on non-Windows platforms.
var showMessage = func(title, text string) {}
