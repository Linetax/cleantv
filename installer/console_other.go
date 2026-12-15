//go:build !windows

package main

import "os/exec"

func consoleUTF8() {}

func noWindow(*exec.Cmd) {}
