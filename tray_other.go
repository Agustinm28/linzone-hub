//go:build !linux

package main

import (
	linzoneapp "github.com/patyhank/linzone-hub/internal/app"
)

type noopTray struct{}

func runTrayHost(_ bool, _ []byte) bool {
	return false
}

func startTray(_ *linzoneapp.Service, _ []byte, _ func(), _ func()) *noopTray {
	return &noopTray{}
}

func (n *noopTray) Stop() {}
