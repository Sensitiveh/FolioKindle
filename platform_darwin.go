package main

// #cgo LDFLAGS: -framework UniformTypeIdentifiers
import "C"

import "os/exec"

const engineName = "epub3-kindle"

func hideConsole(*exec.Cmd)    {}
func reveal(path string) error { return exec.Command("/usr/bin/open", "-R", path).Run() }
