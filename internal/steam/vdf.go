// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"io/fs"
	"path/filepath"
	"strings"
)

// vdf es un bloque de un archivo VDF de Valve ("clave" "valor" y "clave" { … }).
type vdf map[string]any

// parseVDF lee un archivo VDF de texto (config.vdf). Lo que no entiende lo salta.
func parseVDF(text string) vdf {
	tokens := vdfTokens(text)
	pos := 0
	var block func() vdf
	block = func() vdf {
		out := vdf{}
		for pos < len(tokens) {
			t := tokens[pos]
			pos++
			if t == "}" {
				return out
			}
			if !strings.HasPrefix(t, "\x00") || pos >= len(tokens) {
				continue
			}
			key, next := t[1:], tokens[pos]
			pos++
			switch {
			case next == "{":
				out[key] = block()
			case strings.HasPrefix(next, "\x00"):
				out[key] = next[1:]
			}
		}
		return out
	}
	return block()
}

// vdfTokens separa un VDF en «{», «}» y textos entre comillas (marcados con un \x00 delante), sin los comentarios.
func vdfTokens(text string) []string {
	var tokens []string
	for i := 0; i < len(text); i++ {
		switch c := text[i]; {
		case c == '{' || c == '}':
			tokens = append(tokens, string(c))
		case c == '"':
			var s string
			s, i = vdfQuoted(text, i+1)
			tokens = append(tokens, "\x00"+s)
		case c == '/' && i+1 < len(text) && text[i+1] == '/':
			for i < len(text) && text[i] != '\n' {
				i++
			}
		}
	}
	return tokens
}

// vdfQuoted lee el texto entre comillas que empieza en text[i] y da también dónde está la comilla que lo cierra.
func vdfQuoted(text string, i int) (string, int) {
	var b strings.Builder
	for ; i < len(text) && text[i] != '"'; i++ {
		if text[i] == '\\' && i+1 < len(text) {
			i++
		}
		b.WriteByte(text[i])
	}
	return b.String(), i
}

// path baja por los bloques (sin distinguir mayúsculas, como Steam). nil si no existe.
func (v vdf) path(keys ...string) any {
	var cur any = v
	for _, k := range keys {
		m, ok := cur.(vdf)
		if !ok {
			return nil
		}
		cur = nil
		for name, val := range m {
			if strings.EqualFold(name, k) {
				cur = val
				break
			}
		}
	}
	return cur
}

// dirSize es lo que ocupan los archivos de una carpeta (0 si no existe).
func dirSize(dir string) int64 {
	var n int64
	filepath.WalkDir(dir, func(_ string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			if i, err := d.Info(); err == nil {
				n += i.Size()
			}
		}
		return nil
	})
	return n
}
