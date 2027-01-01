// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package gvar escribe y lee las cadenas de texto de GVariant, el formato de los valores de gsettings.
package gvar

import "strings"

// String escribe un texto como cadena GVariant entre comillas simples, para que gsettings nunca lo interprete como otro
// tipo de valor.
func String(s string) string {
	return "'" + strings.NewReplacer(`\`, `\\`, `'`, `\'`).Replace(s) + "'"
}

// Parse es la inversa, para lo que imprime `gsettings get` ('…' o "…"). "" si no es una cadena.
func Parse(s string) string {
	s = strings.TrimSpace(s)
	if len(s) < 2 || s[0] != '\'' && s[0] != '"' || s[len(s)-1] != s[0] {
		return ""
	}
	var out strings.Builder
	escaped := false
	for _, c := range s[1 : len(s)-1] {
		if c == '\\' && !escaped {
			escaped = true
			continue
		}
		escaped = false
		out.WriteRune(c)
	}
	return out.String()
}
