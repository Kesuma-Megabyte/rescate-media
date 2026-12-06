package main

import (
	"fmt"
	"syscall"
	"unsafe"
)

func openBrowser(address string) {
	verb, _ := syscall.UTF16PtrFromString("open")
	url, _ := syscall.UTF16PtrFromString(address)
	shell := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW")
	outcome, _, _ := shell.Call(0, uintptr(unsafe.Pointer(verb)), uintptr(unsafe.Pointer(url)), 0, 0, 1)
	if outcome <= 32 {
		fmt.Println("Abre manualmente la dirección mostrada / Open the address in your browser.")
	}
}
