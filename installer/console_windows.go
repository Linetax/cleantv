package main

import (
	"os/exec"
	"syscall"
)

// consoleUTF8 makes the classic Windows console show and read accented French text.
func consoleUTF8() {
	k := syscall.NewLazyDLL("kernel32.dll")
	k.NewProc("SetConsoleOutputCP").Call(65001)
	k.NewProc("SetConsoleCP").Call(65001)
}

// noWindow keeps adb.exe from opening its own console window: the installer is built
// as a GUI program (-H windowsgui), so every console child would otherwise pop one up.
func noWindow(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000} // CREATE_NO_WINDOW
}
