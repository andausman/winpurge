//go:build windows

// Package admin provides Windows privilege detection and elevation helpers.
package admin

import (
	"os"

	"golang.org/x/sys/windows"
)

// IsAdmin reports whether the current process is running with administrator privileges.
func IsAdmin() bool {
	var token windows.Token
	if err := windows.OpenProcessToken(windows.CurrentProcess(), windows.TOKEN_QUERY, &token); err != nil {
		return false
	}
	defer token.Close()
	return token.IsElevated()
}

// RelaunchAsAdmin relaunches the current executable with the Windows "runas"
// verb, which triggers a UAC elevation prompt.
func RelaunchAsAdmin() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	verb, _ := windows.UTF16PtrFromString("runas")
	exePtr, _ := windows.UTF16PtrFromString(exe)
	return windows.ShellExecute(0, verb, exePtr, nil, nil, windows.SW_NORMAL)
}
