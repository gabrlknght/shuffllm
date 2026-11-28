package main

// `shuffllm --install` (Linux only): copy this program to ~/.local/bin and
// add ShuffLLM to the desktop's app menu with its icon. Everything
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
Name=ShuffLLM
GenericName=LLM model rating
Comment=Rate your LLMs like trading cards. Keep the best, drop the rest
Exec="%s" --app
Icon=%s
Terminal=false
Categories=Development;
Keywords=LLM;AI;models;llama;ollama;
StartupNotify=false
StartupWMClass=shuffllm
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
	bin = filepath.Join(home, ".local", "bin", "shuffllm")
	desktop = filepath.Join(share, "applications", "shuffllm.desktop")
	icons = map[string]string{
		"icon.svg":     filepath.Join(share, "icons", "hicolor", "scalable", "apps", "shuffllm.svg"),
		"icon-512.png": filepath.Join(share, "icons", "hicolor", "512x512", "apps", "shuffllm.png"),
	}
	return
}

func installDesktop() error {
	bin, desktop, icons := installPaths()

	if err := copySelf(bin); err != nil {
		return err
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
	if err := os.WriteFile(desktop, []byte(fmt.Sprintf(desktopFile, bin, icons["icon-512.png"])), 0644); err != nil {
		return err
	}
	os.Remove(windowEntryPath()) // the full entry replaces the window's hidden one
	removeLegacyInstall()
	fmt.Println("✓ Installed ShuffLLM", version)
	fmt.Println("  program:  ", bin)
	fmt.Println("  app menu: ", desktop)
	fmt.Println("  It may take a moment to appear in your app menu. Started from there, it opens")
	fmt.Println("  in its own window and quits when you close it.")
	fmt.Println("  To remove it: shuffllm --uninstall (keeps your cards)")
	return nil
}

func uninstallDesktop() error {
	bin, desktop, icons := installPaths()
	paths := []string{desktop, windowEntryPath(), flatpakEntryPath(), filepath.Join(flatpakShimDir(), "shuffllm"), flatpakShimDir(), bin}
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
	fmt.Println("✓ ShuffLLM removed from the app menu. Your cards are kept in", defaultDataDir())
	return nil
}

// copySelf copies this program to bin (via a temp file, so a running copy
// can be replaced). Nothing to do if bin already is this program.
func copySelf(bin string) error {
	self, err := selfPath()
	if err != nil {
		return err
	}
	if target, _ := filepath.EvalSymlinks(bin); target == self {
		return nil
	}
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
	return os.Rename(tmp, bin)
}

// The app window's own launcher entry, for when --install hasn't been run:
// hidden from the app menu (NoDisplay), it only tells the desktop which
// icon belongs to windows with our class, so the taskbar and Alt+Tab show
// ShuffLLM rather than the browser or a blank icon. --install
// replaces it with the full entry; --uninstall removes both.
const windowEntryFile = `[Desktop Entry]
Type=Application
Name=ShuffLLM
Comment=Rate your LLMs like trading cards. Keep the best, drop the rest
Exec="%s"
Icon=%s
Terminal=false
NoDisplay=true
Categories=Development;
StartupWMClass=shuffllm
`

func windowEntryPath() string {
	return filepath.Join(dataHome(), "applications", "shuffllm-window.desktop")
}

// ensureWindowEntry writes the icons and the hidden entry if the full
// launcher entry isn't installed. Best effort: a failure only costs the icon.
func ensureWindowEntry(flatpakBrowser bool) {
	bin, desktop, icons := installPaths()
	if flatpakBrowser {
		ensureFlatpakWindowEntry(icons["icon-512.png"])
	}
	for name, dest := range icons {
		if isFile(dest) {
			continue
		}
		if data, err := staticFiles.ReadFile("static/" + name); err == nil && os.MkdirAll(filepath.Dir(dest), 0755) == nil {
			os.WriteFile(dest, data, 0644)
		}
	}
	if old, err := os.ReadFile(desktop); err == nil {
		// Installed with --install. Entries from before the window had a
		// class don't name it, so nothing would claim our windows: bring
		// the entry up to date (same program path) and drop the hidden one.
		want := fmt.Sprintf(desktopFile, bin, icons["icon-512.png"])
		if string(old) != want {
			os.WriteFile(desktop, []byte(want), 0644)
		}
		os.Remove(windowEntryPath())
		return
	}
	self, err := selfPath()
	if err != nil {
		return
	}
	entry := fmt.Sprintf(windowEntryFile, self, icons["icon-512.png"])
	path := windowEntryPath()
	if old, err := os.ReadFile(path); err == nil && string(old) == entry {
		return
	}
	if os.MkdirAll(filepath.Dir(path), 0755) == nil {
		os.WriteFile(path, []byte(entry), 0644)
	}
}

// Cinnamon matches a Flatpak app's window (Zen from Flathub, say) only
// against entries it considers Flatpak entries, under "<class>:flatpak";
// it decides that from the Exec program's path containing "flatpak"
// (cinnamon-menus gmenu-desktopappinfo.c, cinnamon-window-tracker.c).
// So for a Flatpak browser, a second hidden entry runs this program
// through a link whose path says "flatpak". It still opens
// ShuffLLM, so pinning the window to the panel works.
func flatpakShimDir() string { return filepath.Join(dataHome(), "shuffllm-flatpak-window") }
func flatpakEntryPath() string {
	return filepath.Join(dataHome(), "applications", "shuffllm-flatpak-window.desktop")
}

func ensureFlatpakWindowEntry(icon string) {
	self, err := selfPath()
	if err != nil {
		return
	}
	link := filepath.Join(flatpakShimDir(), "shuffllm")
	if cur, err := os.Readlink(link); err != nil || cur != self {
		os.MkdirAll(flatpakShimDir(), 0755)
		os.Remove(link)
		if os.Symlink(self, link) != nil {
			return
		}
	}
	entry := fmt.Sprintf(windowEntryFile, link, icon)
	if old, err := os.ReadFile(flatpakEntryPath()); err == nil && string(old) == entry {
		return
	}
	if os.MkdirAll(filepath.Dir(flatpakEntryPath()), 0755) == nil {
		os.WriteFile(flatpakEntryPath(), []byte(entry), 0644)
	}
}

// removeLegacyInstall takes out what --install put in place under the
// app's old name, LLM Deckbuilder, so the menu doesn't show both.
func removeLegacyInstall() {
	home, _ := os.UserHomeDir()
	share := dataHome()
	old := "llm-deckbuilder"
	for _, p := range []string{
		filepath.Join(home, ".local", "bin", old),
		filepath.Join(share, "applications", old+".desktop"),
		filepath.Join(share, "applications", old+"-window.desktop"),
		filepath.Join(share, "applications", old+"-flatpak-window.desktop"),
		filepath.Join(share, old+"-flatpak-window", old),
		filepath.Join(share, old+"-flatpak-window"),
		filepath.Join(share, "icons", "hicolor", "scalable", "apps", old+".svg"),
		filepath.Join(share, "icons", "hicolor", "512x512", "apps", old+".png"),
	} {
		if os.Remove(p) == nil {
			fmt.Println("  removed the old LLM Deckbuilder entry", p)
		}
	}
}
