// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"os"

	"github.com/LostXXI/wlselector/internal/qml"
)

// El diseño de las ventanas (Ajustes → UI): el de siempre (WLEstilo: hexágonos y el fondo de pantalla detrás) o
// «Dark Aero» (WLAero: plástico oscuro con brillo, inspirado en SkeuoCord; lo diseñó un amigo de Lost). Se elige al
// abrir la ventana: cambiarlo la reinicia, y también el selector rápido que está preparado.
const themeKey = "ui/theme"

// aeroTheme dice si va el diseño Dark Aero. WLSELECTOR_THEME=aero|clasico manda sobre lo guardado (para probarlo).
func aeroTheme() bool {
	switch os.Getenv("WLSELECTOR_THEME") {
	case "aero":
		return true
	case "clasico":
		return false
	}
	return qml.Setting(themeKey, "") == "aero"
}

func (b *bridge) connectTheme() {
	b.Set(map[string]any{"theme": map[bool]string{true: "aero", false: ""}[aeroTheme()]})
	b.Do("setTheme", func(a qml.Args) {
		theme := a.Str(0)
		if theme != "aero" {
			theme = ""
		}
		qml.SetSetting(themeKey, theme)
		closeHiddenHud() // el preparado sigue con el diseño de antes: el siguiente Meta+Alt+W abre uno nuevo
		b.restartApp()
	})
}
