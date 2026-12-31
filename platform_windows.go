package main

import (
	"os/exec"
	"syscall"
)

const engineName = "epub3-kindle.exe"

func hideConsole(cmd *exec.Cmd) { cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true} }
func reveal(path string) error {
	cmd := exec.Command("explorer.exe", "/select,", path)
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
