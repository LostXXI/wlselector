// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/LostXXI/wlselector/internal/apps"
	"github.com/LostXXI/wlselector/internal/qml"
	"github.com/LostXXI/wlselector/internal/sys"
)

// AppImage: la primera vez (o mientras no esté integrado) la ventana ofrece integrarlo en el sistema: copiarlo a
// ~/Applications, el menú, el atajo, el fondo de escenas de KDE y los programas que falten. Lo hace install.sh --appimage
// (dentro del AppImage) en una terminal, porque puede pedir la contraseña para instalar paquetes.

// integratedAppImage es el AppImage integrado (lo apunta install.sh --appimage), o "".
func integratedAppImage() string {
	b, err := os.ReadFile(filepath.Join(sys.DataDir(), "instalador", "appimage"))
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// noAppImageQuestion es la marca de «No volver a preguntar».
func noAppImageQuestion() string { return filepath.Join(sys.LauncherDir(), "no-preguntar") }

// appImageOffer es lo que se ofrece: "" (nada: no es un AppImage, ya está integrado o no se quiere), "integrar" o
// "actualizar" (hay otro AppImage integrado: este lo sustituiría).
func appImageOffer() string {
	img := sys.AppImage()
	if img == "" || sys.IsFile(noAppImageQuestion()) {
		return ""
	}
	switch done := integratedAppImage(); {
	case done == "" || !sys.IsFile(done):
		return "integrar"
	case done != img:
		return "actualizar"
	}
	return ""
}

func (b *bridge) connectAppImage() {
	b.Do("integrateAppImage", func(qml.Args) {
		if img := sys.AppImage(); img != "" {
			b.integrateIn(img)
		}
	})
	b.Do("dismissAppImage", func(a qml.Args) {
		if a.Bool(0) { // «No volver a preguntar»
			if os.MkdirAll(sys.LauncherDir(), 0o755) == nil {
				os.WriteFile(noAppImageQuestion(), nil, 0o644)
			}
		}
		b.Set(map[string]any{"appImageOffer": ""})
	})
}

// integrateIn abre una terminal que integra ese AppImage (install.sh --appimage, que puede pedir la contraseña).
func (b *bridge) integrateIn(img string) {
	t := apps.Terminal("")
	if t == "" {
		b.problem("No encontré una terminal. Abre una y ejecuta:  %s --integrar", img)
		return
	}
	args := apps.InTerminal(t, img, "--integrar", "--ventana")
	if !apps.Start(os.Getenv("HOME"), args[0], args[1:]...) {
		b.problem("No se pudo abrir %s. Abre una terminal y ejecuta:  %s --integrar", t, img)
		return
	}
	b.notice("Sigue los pasos en la terminal. Cuando termine, abre WLSelector desde el menú de aplicaciones o con Meta+Alt+W.")
	b.Set(map[string]any{"appImageOffer": ""})
}

func (b *bridge) loadAppImage() { b.Set(map[string]any{"appImageOffer": appImageOffer()}) }
