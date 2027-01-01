// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package gnome

import (
	"slices"
	"strings"

	"github.com/LostXXI/wlselector/internal/gvar"
)

// Atajos personalizados (efecto inmediato), los mismos que se crean en Ajustes → Teclado:
//   - GNOME y Budgie: la lista `custom-keybindings` de gnome-settings-daemon, con una ruta por atajo.
//   - Cinnamon: la lista `custom-list` de sus atajos, con un nombre por atajo; la combinación va en una lista.

// shortcut es un atajo de WLSelector.
type shortcut struct{ id, name, command, binding string }

func shortcuts(cli, gui string) []shortcut {
	q := func(s string) string { return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(s) + `"` }
	return []shortcut{
		{"wlselector", "WLSelector · Selector rápido", q(gui) + " --hud", "<Super><Alt>w"},
		{"wlselector-peek", "WLSelector · Mostrar escritorio", q(cli) + " peek", "<Super><Alt>d"},
	}
}

// keys son, para este escritorio, el esquema de la lista, su clave, el esquema de cada atajo y cómo se llama cada
// atajo en la lista.
func (b *Backend) keys() (listSchema, listKey, itemSchema string, entry func(id string) string) {
	if b.kind == "cinnamon" {
		return "org.cinnamon.desktop.keybindings", "custom-list", "org.cinnamon.desktop.keybindings.custom-keybinding",
			func(id string) string { return id }
	}
	return "org.gnome.settings-daemon.plugins.media-keys", "custom-keybindings",
		"org.gnome.settings-daemon.plugins.media-keys.custom-keybinding",
		func(id string) string {
			return "/org/gnome/settings-daemon/plugins/media-keys/custom-keybindings/" + id + "/"
		}
}

// itemPath es la ruta en dconf de un atajo.
func (b *Backend) itemPath(id string) string {
	if b.kind == "cinnamon" {
		return "/org/cinnamon/desktop/keybindings/custom-keybindings/" + id + "/"
	}
	_, _, _, entry := b.keys()
	return entry(id)
}

// parseList lee una lista de textos de gsettings («['a', 'b']» o «@as []»).
func parseList(s string) []string {
	s = strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(s), "@as"))
	s = strings.TrimSuffix(strings.TrimPrefix(s, "["), "]")
	var out []string
	for _, item := range strings.Split(s, ",") {
		if v := gvar.Parse(item); v != "" {
			out = append(out, v)
		}
	}
	return out
}

func formatList(items []string) string {
	if len(items) == 0 {
		return "@as []"
	}
	q := make([]string, len(items))
	for i, it := range items {
		q[i] = gvar.String(it)
	}
	return "[" + strings.Join(q, ", ") + "]"
}

// RegisterShortcut es `wlselector gnome-shortcut`: Meta+Alt+W → selector rápido, Meta+Alt+D → mostrar escritorio.
func RegisterShortcut(cli, gui string) (string, error) { return New("").registerShortcut(cli, gui) }

func (b *Backend) registerShortcut(cli, gui string) (string, error) {
	listSchema, listKey, itemSchema, entry := b.keys()
	raw, err := b.gsettings("get", listSchema, listKey)
	if err != nil {
		return "", err
	}
	list := parseList(raw)
	for _, s := range shortcuts(cli, gui) {
		item := itemSchema + ":" + b.itemPath(s.id)
		binding := gvar.String(s.binding)
		if b.kind == "cinnamon" {
			binding = formatList([]string{s.binding})
		}
		for _, kv := range [][2]string{{"name", gvar.String(s.name)}, {"command", gvar.String(s.command)}, {"binding", binding}} {
			if _, err := b.gsettings("set", item, kv[0], kv[1]); err != nil {
				return "", err
			}
		}
		if e := entry(s.id); !slices.Contains(list, e) {
			list = append(list, e)
		}
	}
	if _, err := b.gsettings("set", listSchema, listKey, formatList(list)); err != nil {
		return "", err
	}
	return "Atajos registrados: Meta+Alt+W (selector) y Meta+Alt+D (mostrar escritorio)", nil
}

// Unregister quita los atajos de WLSelector y nada más.
// Lo hace en GNOME y en Cinnamon (puede tener los dos); solo da error en el escritorio de la sesión.
func Unregister() error {
	var err error
	for _, kind := range []string{"gnome", "cinnamon"} {
		if e := New(kind).unregister(); e != nil && kind == Kind() {
			err = e
		}
	}
	return err
}

func (b *Backend) unregister() error {
	listSchema, listKey, itemSchema, entry := b.keys()
	raw, err := b.gsettings("get", listSchema, listKey)
	if err != nil {
		return err
	}
	list := parseList(raw)
	for _, s := range shortcuts("", "") {
		list = slices.DeleteFunc(list, func(e string) bool { return e == entry(s.id) })
		for _, k := range []string{"name", "command", "binding"} {
			b.gsettings("reset", itemSchema+":"+b.itemPath(s.id), k)
		}
	}
	_, err = b.gsettings("set", listSchema, listKey, formatList(list))
	return err
}

// SettingsCommand es la ventana de los atajos de este escritorio.
func SettingsCommand() []string {
	switch Kind() {
	case "cinnamon":
		return []string{"cinnamon-settings", "keyboard"}
	case "budgie":
		return []string{"budgie-control-center", "keyboard"}
	}
	return []string{"gnome-control-center", "keyboard"}
}
