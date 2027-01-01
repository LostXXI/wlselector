// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package sys

import "strings"

// ── Gestor de paquetes ──────────────────────────────────────────────────────
// Para los mensajes de «instala tal programa»: la orden del sistema en el que se ejecuta, no la de Void.

// installers son las órdenes para instalar paquetes, por gestor (el primero que exista).
var installers = [][2]string{
	{"xbps-install", "sudo xbps-install -S"},
	{"apt-get", "sudo apt install"},
	{"dnf", "sudo dnf install"},
	{"zypper", "sudo zypper install"},
	{"pacman", "sudo pacman -S"},
	{"emerge", "sudo emerge"},
	{"apk", "sudo apk add"},
	{"eopkg", "sudo eopkg install"},
}

// InstallPrefix es la orden para instalar paquetes en este sistema («sudo apt install»), o "" si no se conoce.
func InstallPrefix() string {
	for _, i := range installers {
		if Has(i[0]) {
			return i[1]
		}
	}
	return ""
}

// InstallHint dice cómo instalar esos paquetes aquí: «sudo apt install mpv» o, si no se conoce el gestor, «con el
// gestor de paquetes de tu sistema». Los nombres pueden cambiar de una distribución a otra: es una pista.
func InstallHint(pkgs ...string) string {
	if p := InstallPrefix(); p != "" {
		return p + " " + strings.Join(pkgs, " ")
	}
	return "con el gestor de paquetes de tu sistema"
}
