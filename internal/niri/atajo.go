// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package niri

import (
	"errors"
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"github.com/LostXXI/wlselector/internal/sys"
)

// El atajo del selector rápido. Se guarda con la sintaxis de niri (`Mod+Alt+W`): Mod es Super, o Alt si niri va
// dentro de una ventana.

// DefaultKey es el atajo si no se eligió otro.
const DefaultKey = "Mod+Alt+W"

var (
	keyPattern = regexp.MustCompile(`^(?:(?:Mod|Super|Win|Ctrl|Control|Alt|Shift|ISO_Level3_Shift|Mod5)\+)*([A-Za-z0-9_]+)$`)
	aloneKey   = regexp.MustCompile(`^(?:F[0-9]{1,2}|Print)$`) // las únicas que valen sin Mod, Ctrl ni Alt
)

// Shortcut es el atajo elegido (o el de siempre).
func Shortcut() string {
	if k := sys.ReadState(statePath())["key"]; CheckKey(k) == nil {
		return k
	}
	return DefaultKey
}

// CheckKey dice si niri entendería el atajo y si sirve: hace falta Mod, Ctrl o Alt (si no, una tecla normal dejaría
// de escribir), salvo con las teclas F y Imprimir pantalla.
func CheckKey(k string) error {
	m := keyPattern.FindStringSubmatch(k)
	if m == nil {
		return fmt.Errorf("«%s» no es un atajo válido", k)
	}
	mods := combo(k)
	if !aloneKey.MatchString(m[1]) && !strings.Contains(mods, "mod+") && !strings.Contains(mods, "ctrl+") && !strings.Contains(mods, "alt+") {
		return fmt.Errorf("«%s» necesita Meta, Ctrl o Alt (si no, esa tecla dejaría de escribir)", Human(k))
	}
	return nil
}

// Human es el atajo como se ve en la ventana: Meta en vez de Mod.
func Human(k string) string {
	parts := strings.Split(k, "+")
	for i, p := range parts {
		switch p {
		case "Mod", "Super", "Win":
			parts[i] = "Meta"
		case "Control":
			parts[i] = "Ctrl"
		case "ISO_Level3_Shift", "Mod5":
			parts[i] = "AltGr"
		}
	}
	if last := parts[len(parts)-1]; len(last) == 1 {
		parts[len(parts)-1] = strings.ToUpper(last)
	}
	return strings.Join(parts, "+")
}

// combo es el atajo normalizado para compararlo: modificadores ordenados y tecla en minúsculas (niri no distingue). Mod
// y Super cuentan como la misma: lo son fuera de una ventana.
func combo(k string) string {
	parts := strings.Split(k, "+")
	var mods []string
	for _, p := range parts[:len(parts)-1] {
		switch strings.ToLower(p) {
		case "mod", "super", "win":
			p = "mod"
		case "ctrl", "control":
			p = "ctrl"
		case "iso_level3_shift", "mod5":
			p = "altgr"
		default:
			p = strings.ToLower(p)
		}
		if !slices.Contains(mods, p) {
			mods = append(mods, p)
		}
	}
	slices.Sort(mods)
	return strings.Join(append(mods, strings.ToLower(parts[len(parts)-1])), "+")
}

// ── Leer config.kdl ─────────────────────────────────────────────────────────

// kdlLine es una línea de config.kdl sin comentarios, con la profundidad de llaves al empezar.
type kdlLine struct {
	code  string
	depth int
}

// scanKDL quita los comentarios `//` y `/* */` (fuera de las comillas) y cuenta las llaves. No es un lector completo
// de KDL, pero basta para encontrar `binds { … }` y las teclas que tiene.
func scanKDL(text string) []kdlLine {
	var out []kdlLine
	depth, inBlock := 0, false
	for _, l := range strings.Split(text, "\n") {
		var b strings.Builder
		start, quoted := depth, false
		for i := 0; i < len(l); i++ {
			c := l[i]
			switch {
			case inBlock:
				if strings.HasPrefix(l[i:], "*/") {
					inBlock = false
					i++
				}
				continue
			case quoted:
				if c == '\\' {
					i++
				} else if c == '"' {
					quoted = false
				}
				continue
			case c == '"':
				quoted = true
			case strings.HasPrefix(l[i:], "//"):
				i = len(l)
				continue
			case strings.HasPrefix(l[i:], "/*"):
				inBlock = true
				i++
				continue
			case c == '{':
				depth++
			case c == '}':
				depth--
			}
			b.WriteByte(c)
		}
		out = append(out, kdlLine{strings.TrimSpace(b.String()), start})
	}
	return out
}

// bindsLine es el índice de la línea que abre `binds {` (fuera de todo bloque), o -1.
func bindsLine(lines []kdlLine) int {
	for i, l := range lines {
		if l.depth == 0 && (l.code == "binds{" || strings.HasPrefix(l.code, "binds ") && strings.Contains(l.code, "{")) {
			return i
		}
	}
	return -1
}

// boundKeys son las teclas de `binds { … }` de config.kdl (sin las de WLSelector), normalizadas con combo.
func boundKeys(text string) map[string]string {
	keys := map[string]string{}
	lines := scanKDL(stripLegacy(text))
	in := false
	for _, l := range lines {
		switch {
		case l.depth == 0 && bindsLine([]kdlLine{l}) == 0:
			in = true
		case l.depth == 0:
			in = false
		case in && l.depth == 1 && l.code != "" && !strings.HasPrefix(l.code, "/-"):
			k, _, _ := strings.Cut(strings.Fields(l.code)[0], "{")
			if k != "" && k != "}" {
				keys[combo(k)] = k
			}
		}
	}
	return keys
}

// ── Versión de niri ─────────────────────────────────────────────────────────

// features dice qué entiende el niri instalado: `include` (desde 25.11) y `hotkey-overlay-title` (desde 25.02). Un
// niri más viejo rechaza la configuración entera si las ve, y se queda sin fondo al iniciar sesión y sin atajo.
type features struct{ include, title bool }

var niriVersion = func() string {
	out, _ := sys.Run("niri", "--version")
	return out
}

func detectFeatures() features {
	f := strings.Fields(niriVersion()) // «niri 26.04 (unknown commit)»
	if len(f) < 2 {
		return features{true, true} // no se sabe: el niri de ahora
	}
	v := strings.Split(f[1], ".")
	major, err1 := strconv.Atoi(v[0])
	minor, err2 := 0, error(nil)
	if len(v) > 1 {
		minor, err2 = strconv.Atoi(v[1])
	}
	if err1 != nil || err2 != nil {
		return features{true, true}
	}
	n := major*100 + minor
	return features{include: n >= 2511, title: n >= 2502}
}

// ── Sin include (niri anterior a 25.11) ─────────────────────────────────────

// En config.kdl va un bloque entre marcas (arranque y regla de la ventana) y el atajo, dentro del `binds` del
// usuario: niri no admite dos `binds` en el mismo archivo.
const (
	legacyBegin = "// >>> WLSelector: generado automáticamente (niri sin «include»)"
	legacyEnd   = "// <<< WLSelector"
	legacyBind  = "// WLSelector: selector rápido"
)

// stripLegacy quita lo que puso WLSelector en config.kdl sin include.
func stripLegacy(text string) string {
	var out []string
	skip := false
	for _, l := range strings.Split(text, "\n") {
		t := strings.TrimSpace(l)
		switch {
		case t == legacyBegin:
			skip = true
		case skip && t == legacyEnd:
			skip = false
		case skip, strings.HasSuffix(t, legacyBind):
		default:
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// withLegacy añade el bloque de WLSelector y, si hay atajo, su línea dentro de `binds` (o un `binds` propio).
func withLegacy(text, block, bind string) string {
	if bind != "" {
		lines := strings.Split(text, "\n")
		if i := bindsLine(scanKDL(text)); i >= 0 {
			lines = slices.Insert(lines, i+1, "    "+bind+" "+legacyBind)
			text = strings.Join(lines, "\n")
		} else {
			block += "\nbinds {\n    " + bind + "\n}\n"
		}
	}
	return appendBlock(text, legacyBegin+"\n"+strings.TrimRight(block, "\n")+"\n"+legacyEnd)
}

// appendBlock pone el bloque al final, separado por una sola línea en blanco.
func appendBlock(text, block string) string {
	body := strings.TrimRight(text, "\n")
	if body != "" {
		body += "\n\n"
	}
	return body + block + "\n"
}

// ── Comprobar con niri ──────────────────────────────────────────────────────

// validate es `niri validate -c config.kdl`; nil si niri no está (pruebas).
var validate = func(main string) error {
	if !sys.Has("niri") {
		return nil
	}
	_, stderr, err := sys.Exec("niri", "validate", "-c", main)
	if err == nil {
		return nil
	}
	ansi := regexp.MustCompile(`\x1b\[[0-9;]*m`)
	var msgs []string
	for _, l := range strings.Split(ansi.ReplaceAllString(stderr, ""), "\n") {
		_, m, ok := strings.Cut(l, "× ")
		m = strings.TrimSpace(m)
		generic := m == "error loading config" || strings.HasPrefix(m, "keybind first defined") ||
			strings.HasPrefix(m, "error parsing") || strings.HasPrefix(m, "failed to parse")
		if ok && !generic {
			msgs = append(msgs, m)
		}
	}
	if len(msgs) == 0 {
		return errors.New("niri no acepta la configuración")
	}
	return errors.New("niri no acepta la configuración: " + strings.Join(msgs, "; "))
}
