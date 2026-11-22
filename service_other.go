//go:build !windows

package main

// backgroundService: systemd and launchd already collect the output.
func backgroundService() {}
