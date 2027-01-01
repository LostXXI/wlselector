// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package guard busca programas escondidos en los fondos (un .exe dentro de una escena del Workshop, un «vídeo» que en
// realidad es un ejecutable). WLSelector nunca ejecuta nada de un fondo, pero un fondo con programas no es de fiar: no se
// guarda, para que nadie los abra después sin querer (con Wine, por ejemplo).
package guard

import (
	"bytes"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/LostXXI/wlselector/internal/wepkg"
)

// Extensiones de programas y scripts que se abren con un doble clic (en Windows o en Linux).
var programExt = []string{".exe", ".dll", ".scr", ".com", ".bat", ".cmd", ".msi", ".ps1", ".vbs", ".vbe", ".wsf", ".hta",
	".lnk", ".jar", ".sh", ".run", ".appimage", ".desktop", ".so", ".elf", ".deb", ".rpm"}

// isProgram mira el nombre y los primeros bytes: MZ (Windows), ELF (Linux) o «#!» (un script).
func isProgram(name string, head []byte) bool {
	if slices.Contains(programExt, strings.ToLower(filepath.Ext(name))) {
		return true
	}
	return bytes.HasPrefix(head, []byte("MZ")) || bytes.HasPrefix(head, []byte("\x7fELF")) || bytes.HasPrefix(head, []byte("#!"))
}

// Programs da los programas que trae la carpeta de un fondo, también dentro de su scene.pkg (rutas relativas a la
// carpeta; «scene.pkg/…» para los del paquete). Vacío si no trae ninguno. No sigue enlaces simbólicos.
func Programs(dir string) []string {
	var out []string
	filepath.WalkDir(dir, func(p string, e fs.DirEntry, err error) error {
		if err != nil || !e.Type().IsRegular() {
			return nil
		}
		rel, _ := filepath.Rel(dir, p)
		if isProgram(rel, head(p)) {
			out = append(out, rel)
		}
		if strings.EqualFold(filepath.Ext(p), ".pkg") {
			out = append(out, inPackage(p, rel)...)
		}
		return nil
	})
	return out
}

// File dice si un archivo suelto (un vídeo descargado) es en realidad un programa.
func File(path string) bool { return isProgram(path, head(path)) }

func head(path string) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	b := make([]byte, 4)
	n, _ := io.ReadFull(f, b)
	return b[:n]
}

func inPackage(path, rel string) []string {
	p, err := wepkg.Open(path)
	if err != nil {
		return nil
	}
	defer p.Close()
	var out []string
	for _, n := range p.Names() {
		h, _ := p.Head(n, 4)
		if isProgram(n, h) {
			out = append(out, rel+"/"+n)
		}
	}
	return out
}

// Describe es el aviso para el usuario: qué trae (los tres primeros) y que no se guarda.
func Describe(found []string) string {
	list := found
	if len(list) > 3 {
		list = append(slices.Clone(list[:3]), "…")
	}
	return "trae programas (" + strings.Join(list, ", ") + "): por seguridad, WLSelector no lo guarda. " +
		"Un fondo no necesita programas para verse"
}
