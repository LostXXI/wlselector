// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package qml

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// El tema de iconos que eligió el usuario, en la configuración de cada escritorio.
func TestUserIconThemes(t *testing.T) {
	d := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", d)
	write := func(name, text string) {
		os.MkdirAll(filepath.Dir(filepath.Join(d, name)), 0o755)
		os.WriteFile(filepath.Join(d, name), []byte(text), 0o644)
	}
	write("gtk-3.0/settings.ini", "[Settings]\ngtk-theme-name=Adwaita\ngtk-icon-theme-name = Newaita-reborn\n")
	write("qt6ct/qt6ct.conf", "[Appearance]\nicon_theme=Papirus-Dark\n")
	write("kdeglobals", "[KDE]\nTheme=no-es-de-iconos\n\n[Icons]\nTheme=breeze-dark\n")
	got := userIconThemes()
	if want := []string{"Newaita-reborn", "Papirus-Dark", "breeze-dark"}; !slices.Equal(got, want) {
		t.Fatalf("%v, quería %v", got, want)
	}
}
