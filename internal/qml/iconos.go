// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package qml

import (
	"os"
	"path/filepath"
	"strings"
)

// Tema de iconos fuera de KDE. El Qt del AppImage no trae qt6ct ni el tema de plataforma de cada escritorio: sin ellos
// se queda con «hicolor», que casi no tiene iconos. Los botones salían sin icono y, peor, cada búsqueda fallida
// recorre todas las alternativas del nombre: en un PC con Wayfire, la ventana tardaba 11 s en abrirse (5 s solo en la
// lista de carpetas de Ajustes).

// commonThemes son temas completos habituales, en orden de preferencia (Breeze tiene casi todos los nombres que usa
// la ventana, con su índice icon-theme.cache).
var commonThemes = []string{"breeze", "breeze-dark", "Papirus", "Papirus-Dark", "Adwaita", "oxygen", "elementary", "gnome", "Tela"}

// PickIconTheme elige el tema del sistema (LXQt, GTK, qt6ct/qt5ct o KDE) si Qt no lo sabe y, de respaldo para los
// iconos que le falten a ese tema, otro tema completo instalado. Hay que llamarla después de Init.
func PickIconTheme() {
	installed := themesInstalled()
	chosen := ""
	if !HasIcon("folder") {
		for _, t := range append(userIconThemes(), commonThemes...) {
			if installed(t) {
				if SetIconTheme(t); HasIcon("folder") {
					chosen = t
					break
				}
			}
		}
	}
	for _, t := range commonThemes {
		if t != chosen && installed(t) {
			SetIconFallback(t)
			return
		}
	}
}

// themesInstalled dice si un tema está en alguna de las carpetas de temas de Qt.
func themesInstalled() func(string) bool {
	paths := IconPaths()
	return func(t string) bool {
		for _, p := range paths {
			if _, err := os.Stat(filepath.Join(p, t, "index.theme")); err == nil {
				return true
			}
		}
		return false
	}
}

// userIconThemes son los temas de iconos que el usuario eligió en la configuración de su escritorio.
func userIconThemes() []string {
	home := os.Getenv("XDG_CONFIG_HOME")
	if home == "" {
		h, _ := os.UserHomeDir()
		home = filepath.Join(h, ".config")
	}
	var out []string
	for _, f := range []struct{ file, section, key string }{
		{"lxqt/lxqt.conf", "", "icon_theme"},
		{"gtk-3.0/settings.ini", "", "gtk-icon-theme-name"},
		{"gtk-4.0/settings.ini", "", "gtk-icon-theme-name"},
		{"qt6ct/qt6ct.conf", "", "icon_theme"},
		{"qt5ct/qt5ct.conf", "", "icon_theme"},
		{"kdeglobals", "Icons", "Theme"},
	} {
		if v := iniValue(filepath.Join(home, f.file), f.section, f.key); v != "" {
			out = append(out, v)
		}
	}
	return out
}

// iniValue es el valor de una clave de un .ini (en esa sección, o en cualquiera si section es "").
func iniValue(file, section, key string) string {
	b, err := os.ReadFile(file)
	if err != nil {
		return ""
	}
	current := ""
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") && strings.HasSuffix(l, "]") {
			current = l[1 : len(l)-1]
			continue
		}
		if k, v, ok := strings.Cut(l, "="); ok && strings.TrimSpace(k) == key && (section == "" || current == section) {
			return strings.Trim(strings.TrimSpace(v), `"'`)
		}
	}
	return ""
}
