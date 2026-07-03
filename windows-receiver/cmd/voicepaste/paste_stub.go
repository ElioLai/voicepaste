//go:build !windows

package main

import "errors"

func writeClipboardText(_ string) error {
	return errors.New("clipboard paste is only implemented for Windows builds")
}

func readClipboardText() (string, bool, error) {
	return "", false, errors.New("clipboard read is only implemented for Windows builds")
}

func sendPasteShortcut() error {
	return errors.New("keyboard paste is only implemented for Windows builds")
}
