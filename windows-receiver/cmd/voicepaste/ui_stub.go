//go:build !windows

package main

import "errors"

func runWindowsUI(host string, port int, token string, autoPaste, restoreClipboard, dryRun, discovery bool) error {
	return errors.New("Windows UI is only supported on Windows")
}
