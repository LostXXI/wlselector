// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package apps lee los programas instalados (archivos .desktop) y abre cosas con el predeterminado del usuario.
package apps

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/LostXXI/wlselector/internal/sys"
)

// Languages son los idiomas en que buscar un texto: «es_CL», «es» y sin idioma.
func Languages() []string {
	if l := os.Getenv("LANGUAGE"); l != "" { // varios, por orden de preferencia
		return append(strings.Split(l, ":"), "")
	}
	for _, v := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if l, _, _ := strings.Cut(os.Getenv(v), "."); l != "" {
			l, _, _ = strings.Cut(l, "@")
			short, _, _ := strings.Cut(l, "_")
			return []string{l, short, ""}
		}
	}
	return []string{""}
}

// Entry son las claves de [Desktop Entry] de un archivo .desktop.
type Entry map[string]string

// Read lee un archivo .desktop.
func Read(path string) Entry {
	e, in := Entry{}, false
	for _, l := range sys.Lines(sys.ReadText(path)) {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			in = l == "[Desktop Entry]"
		} else if k, v, ok := strings.Cut(l, "="); ok && in && !strings.HasPrefix(l, "#") {
			e[strings.TrimSpace(k)] = strings.TrimSpace(v)
		}
	}
	return e
}

// Local es el valor de una clave en el idioma del usuario.
func (e Entry) Local(key string) string {
	for _, l := range Languages() {
		k := key
		if l != "" {
			k += "[" + l + "]"
		}
		if v := e[k]; v != "" {
			return v
		}
	}
	return ""
}

// Split separa una línea Exec en argumentos, con las comillas y barras de los .desktop.
func Split(s string) []string {
	var out []string
	var cur strings.Builder
	quoted, started := false, false
	r := []rune(s)
	for i := 0; i < len(r); i++ {
		switch c := r[i]; {
		case c == '"':
			quoted, started = !quoted, true
		case c == '\\' && quoted && i+1 < len(r):
			i++
			cur.WriteRune(r[i])
		case (c == ' ' || c == '\t') && !quoted:
			if started {
				out = append(out, cur.String())
				cur.Reset()
			}
			started = false
		default:
			cur.WriteRune(c)
			started = true
		}
	}
	if started {
		out = append(out, cur.String())
	}
	return out
}

var (
	fileCode  = regexp.MustCompile(`%[fFuU]`)
	otherCode = regexp.MustCompile(`%[dDnNickvm]`)
)

// Expand pone el archivo en una línea Exec y quita los demás códigos.
func Expand(command, file string) []string {
	var out []string
	for _, a := range Split(command) {
		if len(a) == 2 && fileCode.MatchString(a) {
			if file != "" {
				out = append(out, file)
			}
			continue
		}
		a = fileCode.ReplaceAllLiteralString(a, file)
		a = strings.ReplaceAll(otherCode.ReplaceAllLiteralString(a, ""), "%%", "%")
		if a != "" {
			out = append(out, a)
		}
	}
	return out
}

// Dirs son las carpetas de programas; las del usuario, primero.
func Dirs() []string {
	dirs := []string{filepath.Join(sys.DataHome(), "applications")}
	data := os.Getenv("XDG_DATA_DIRS")
	if data == "" {
		data = "/usr/local/share:/usr/share"
	}
	for _, d := range filepath.SplitList(data) {
		dirs = append(dirs, filepath.Join(d, "applications"))
	}
	return dirs
}

// Find es la ruta del .desktop con ese identificador, o "".
func Find(id string) string {
	for _, d := range Dirs() {
		// «kde-dolphin.desktop» puede ser kde/dolphin.desktop.
		for _, name := range []string{id, strings.Replace(id, "-", "/", 1)} {
			if p := filepath.Join(d, name); sys.IsFile(p) {
				return p
			}
		}
	}
	return ""
}

// Default es el programa predeterminado para un tipo (su identificador), o "". Como manda el estándar: en cada carpeta, primero
// el mimeapps.list del escritorio y después el general; los programas que ya no están instalados se saltan.
func Default(mime string) string {
	for _, d := range append(configDirs(), Dirs()...) {
		for _, name := range mimeappsNames() {
			if id := defaultIn(filepath.Join(d, name), mime); id != "" {
				return id
			}
		}
	}
	return ""
}

// configDirs son las carpetas de configuración, de la del usuario a las del sistema.
func configDirs() []string {
	if d := os.Getenv("XDG_CONFIG_DIRS"); d != "" {
		return append([]string{sys.ConfigHome()}, filepath.SplitList(d)...)
	}
	return []string{sys.ConfigHome(), "/etc/xdg"}
}

// mimeappsNames son los mimeapps.list que se miran en cada carpeta: primero los del escritorio («kde-mimeapps.list»).
func mimeappsNames() []string {
	var names []string
	for _, d := range strings.Split(os.Getenv("XDG_CURRENT_DESKTOP"), ":") {
		if d != "" {
			names = append(names, strings.ToLower(d)+"-mimeapps.list")
		}
	}
	return append(names, "mimeapps.list")
}

// defaultIn es el primer programa instalado que un mimeapps.list pone como predeterminado para el tipo, o "".
func defaultIn(path, mime string) string {
	section := ""
	for _, l := range sys.Lines(sys.ReadText(path)) {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "[") {
			section = l
			continue
		}
		k, v, ok := strings.Cut(l, "=")
		if !ok || section != "[Default Applications]" || strings.TrimSpace(k) != mime {
			continue
		}
		for _, id := range strings.Split(v, ";") {
			if id = strings.TrimSpace(id); id != "" && Find(id) != "" {
				return id
			}
		}
	}
	return ""
}

// Start lanza un programa aparte, en esa carpeta.
func Start(dir, program string, args ...string) bool {
	c := exec.Command(program, args...)
	c.Dir, c.Env = dir, sys.ExternalEnv()
	_, err := sys.Detach(c)
	return err == nil
}

// Terminal es la terminal que hay que usar: la de $TERMINAL, `preferred` (la del escritorio, si se sabe) o la primera
// instalada; "" si no hay ninguna.
func Terminal(preferred string) string {
	for _, t := range []string{os.Getenv("TERMINAL"), preferred, "qterminal", "foot", "alacritty", "kitty", "xfce4-terminal",
		"konsole", "lxterminal", "mate-terminal", "gnome-terminal", "xterm"} {
		if t != "" && sys.Has(t) {
			return t
		}
	}
	return ""
}

// InTerminal es la orden que abre args en la terminal t (cada una lo pide a su manera).
func InTerminal(t string, args ...string) []string {
	pre := []string{t, "-e"}
	switch filepath.Base(t) {
	case "foot", "kitty":
		pre = []string{t}
	case "gnome-terminal":
		pre = []string{t, "--"}
	case "mate-terminal": // su -e quiere la orden entera en un solo argumento; -x, separada
		pre = []string{t, "-x"}
	}
	return append(pre, args...)
}

// FileManager es un gestor de archivos instalado.
type FileManager struct {
	ID, Name, Icon string // ID: el nombre de su .desktop («org.kde.dolphin.desktop»)
}

// FileManagers son los gestores de archivos instalados: los programas que abren carpetas (inode/directory) y se
// presentan como gestor de archivos (categoría FileManager). Sin repetir, por nombre.
func FileManagers() []FileManager {
	var out []FileManager
	seen := map[string]bool{}
	for _, d := range Dirs() {
		files, _ := filepath.Glob(filepath.Join(d, "*.desktop"))
		for _, f := range files {
			id := filepath.Base(f)
			if seen[id] {
				continue // el del usuario tapa al del sistema
			}
			seen[id] = true
			e := Read(f)
			if e["NoDisplay"] == "true" || e["Hidden"] == "true" || e["Terminal"] == "true" || e["Exec"] == "" ||
				!strings.Contains(";"+e["MimeType"]+";", ";inode/directory;") || !strings.Contains(";"+e["Categories"]+";", ";FileManager;") {
				continue
			}
			out = append(out, FileManager{id, e.Local("Name"), e["Icon"]})
		}
	}
	slices.SortFunc(out, func(a, b FileManager) int { return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)) })
	return out
}

// PreferredFileManager da el gestor de archivos que eligió el usuario en WLSelector (id de su .desktop), o "" para el
// predeterminado del sistema. Lo pone la interfaz.
var PreferredFileManager = func() string { return "" }

// OpenFolder abre una carpeta (o «trash:///») con el gestor de archivos elegido en WLSelector o, si no hay, el que el
// usuario tenga por defecto. Se lee directamente de sus ajustes porque xdg-open, según el escritorio que crea que hay,
// abre otro.
func OpenFolder(where string) bool {
	home := os.Getenv("HOME")
	id := PreferredFileManager()
	if id == "" || Find(id) == "" {
		id = Default("inode/directory")
	}
	if id != "" {
		if e := Read(Find(id)); e["Terminal"] != "true" {
			command := e["Exec"]
			if !fileCode.MatchString(command) {
				command += " %f"
			}
			if args := Expand(command, where); len(args) > 0 && Start(home, args[0], args[1:]...) {
				return true
			}
		}
	}
	return Start(home, "xdg-open", where)
}
