//go:build windows

package main

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var procNomLocale = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetUserDefaultLocaleName")

// langueSysteme returns the Windows language name (for example "fr-FR"), or "" when unknown.
func langueSysteme() string {
	buf := make([]uint16, 85)
	n, _, _ := procNomLocale.Call(uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}
