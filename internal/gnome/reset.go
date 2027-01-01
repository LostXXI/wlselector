// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package gnome

import (
	"fmt"
	"strings"

	"github.com/LostXXI/wlselector/internal/gvar"
	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/xvideo"
)

// Reset para los vídeos, olvida los fondos por pantalla y deja la imagen original o la predeterminada del escritorio.
func (b *Backend) Reset(original string) error {
	b.StopAll()
	if original != "" && sys.IsFile(original) {
		for _, k := range b.uriKeys() {
			if err := b.set(k, gvar.String(fileURI(original))); err != nil {
				return err
			}
		}
	} else {
		for _, k := range b.uriKeys() {
			if _, err := b.gsettings("reset", b.schema(), k); err != nil {
				return err
			}
		}
	}
	// Cinnamon 6.8: la imagen original en todas las pantallas o, sin ella, su lista y su modo de antes de WLSelector.
	if list, ok := b.conf.Get("list_before"); ok {
		mode, _ := b.conf.Get("mode_before")
		b.conf.Remove("list_before")
		b.conf.Remove("mode_before")
		if original != "" && sys.IsFile(original) {
			list, mode = fmt.Sprintf("[{'picture-uri': <%s>, 'picture-options': <'zoom'>}]", gvar.String(fileURI(original))), "'mirror'"
		}
		if list == "" || list == "@aa{sv} []" {
			if _, err := b.gsettings("reset", b.schema(), "picture-uri-list"); err != nil {
				return err
			}
		} else if err := b.set("picture-uri-list", list); err != nil {
			return err
		}
		if mode == "" {
			mode = "'mirror'"
		}
		if err := b.set("background-mode", mode); err != nil {
			return err
		}
	}
	if back, ok := b.conf.Get("options_before"); ok && back != "spanned" && back != "" {
		b.conf.Remove("options_before")
		return b.set("picture-options", gvar.String(back))
	}
	return nil
}

// Claves que cambia WLSelector (la imagen y cómo se ajusta).
var trialKeys = []string{"picture-uri", "picture-uri-dark", "picture-options", "picture-uri-list", "background-mode"}

// RestoreScript (modo prueba): las órdenes de gsettings que dejan el fondo como está ahora.
func (b *Backend) RestoreScript() (string, error) {
	lines := []string{"# " + b.title() + ": el fondo"}
	for _, k := range trialKeys {
		v, err := b.gsettings("get", b.schema(), k)
		if err != nil {
			continue
		}
		lines = append(lines, "gsettings set "+b.schema()+" "+k+" "+sys.ShellQuote(strings.TrimSpace(v)))
	}
	if len(lines) == 1 {
		return "", nil
	}
	return strings.Join(lines, "\n"), nil
}

// StopAll cierra los vídeos de WLSelector y olvida sus fondos.
func (b *Backend) StopAll() {
	host().Stop()
	removeAutostart()
	b.conf.SaveAssignments(xvideo.Assignments{})
}

// ForgetSession quita el arranque de los vídeos (al desactivar «Mantener el fondo al iniciar sesión»).
func (b *Backend) ForgetSession() { removeAutostart() }
