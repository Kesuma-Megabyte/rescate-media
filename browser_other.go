//go:build !windows

package main

import (
	"os/exec"
	"runtime"
)

func openBrowser(address string) {
	name := "xdg-open"
	if runtime.GOOS == "darwin" {
		name = "open"
	}
	cmd := exec.Command(name, address)
	if cmd.Start() == nil {
		_ = cmd.Process.Release()
	}
}
