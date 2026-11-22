package main

import (
	"log"
	"os"
	"path/filepath"
	"syscall"
)

// backgroundService (Windows): a logon task gets a console window of its
// own. Detach from it so it closes, and log to a file instead.
func backgroundService() {
	f, err := os.OpenFile(filepath.Join(ensureDataDir(), "service.log"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0600)
	if err == nil {
		log.SetOutput(f)
		os.Stdout, os.Stderr = f, f
	}
	syscall.NewLazyDLL("kernel32.dll").NewProc("FreeConsole").Call()
}
