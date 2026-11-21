package main

// `llm-deckbuilder --install` (Linux only): copy this program to ~/.local/bin and
// add LLM Deckbuilder to the desktop's app menu with its icon. Everything
// goes in the user's own folders (no sudo); --uninstall removes it again
// (your cards stay where they are).

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
)

const desktopFile = `[Desktop Entry]
Type=Application
Name=LLM Deckbuilder
GenericName=LLM model rating
Comment=Rate and sort your local LLMs like trading cards
Exec="%s" --app
Icon=llm-deckbuilder
Terminal=false
Categories=Development;
Keywords=LLM;AI;models;llama;ollama;
StartupNotify=false
`

func dataHome() string {
	if d := os.Getenv("XDG_DATA_HOME"); d != "" {
		return d
	}
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".local", "share")
}

func installPaths() (bin, desktop string, icons map[string]string) {
	home, _ := os.UserHomeDir()
	share := dataHome()
	bin = filepath.Join(home, ".local", "bin", "llm-deckbuilder")
	desktop = filepath.Join(share, "applications", "llm-deckbuilder.desktop")
	icons = map[string]string{
		"icon.svg":     filepath.Join(share, "icons", "hicolor", "scalable", "apps", "llm-deckbuilder.svg"),
		"icon-512.png": filepath.Join(share, "icons", "hicolor", "512x512", "apps", "llm-deckbuilder.png"),
	}
	return
}

func installDesktop() error {
	bin, desktop, icons := installPaths()

	// Copy the program (via a temp file, so a running copy can be replaced)
	self, err := os.Executable()
	if err != nil {
		return err
	}
	if self, err = filepath.EvalSymlinks(self); err != nil {
		return err
	}
	if target, _ := filepath.EvalSymlinks(bin); target != self {
		if err := os.MkdirAll(filepath.Dir(bin), 0755); err != nil {
			return err
		}
		src, err := os.Open(self)
		if err != nil {
			return err
		}
		defer src.Close()
		tmp := bin + ".new"
		dst, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0755)
		if err != nil {
			return err
		}
		if _, err := io.Copy(dst, src); err != nil {
			dst.Close()
			return err
		}
		if err := dst.Close(); err != nil {
			return err
		}
		if err := os.Rename(tmp, bin); err != nil {
			return err
		}
	}

	for name, dest := range icons {
		data, err := staticFiles.ReadFile("static/" + name)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
			return err
		}
		if err := os.WriteFile(dest, data, 0644); err != nil {
			return err
		}
	}
	if err := os.MkdirAll(filepath.Dir(desktop), 0755); err != nil {
		return err
	}
	if err := os.WriteFile(desktop, []byte(fmt.Sprintf(desktopFile, bin)), 0644); err != nil {
		return err
	}
	fmt.Println("✓ Installed LLM Deckbuilder", version)
	fmt.Println("  program:  ", bin)
	fmt.Println("  app menu: ", desktop)
	fmt.Println("  Find it in your app menu (it may take a moment to appear). Started from there,")
	fmt.Println("  it quits by itself a few minutes after you close its last browser tab.")
	fmt.Println("  To remove:  llm-deckbuilder --uninstall   (your cards are kept)")
	return nil
}

func uninstallDesktop() error {
	bin, desktop, icons := installPaths()
	paths := []string{desktop, bin}
	for _, p := range icons {
		paths = append(paths, p)
	}
	for _, p := range paths {
		if err := os.Remove(p); err == nil {
			fmt.Println("  removed", p)
		} else if !os.IsNotExist(err) {
			return err
		}
	}
	fmt.Println("✓ LLM Deckbuilder removed from the app menu. Your cards are kept in", defaultDataDir())
	return nil
}
