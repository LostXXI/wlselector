// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package gnome

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LostXXI/wlselector/internal/backend"
	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/xvideo"
)

// fake simula gsettings (con un esquema que tiene o no `picture-uri-dark`) y xrandr con una pantalla.
type fake struct {
	values map[string]string
	dark   bool
	list   bool // Cinnamon 6.8: picture-uri-list y background-mode
	two    bool // dos pantallas: HDMI-1 a la derecha del portátil
	sets   [][]string
}

func (f *fake) run(prog string, args ...string) (string, string, error) {
	if prog == "xrandr" {
		if f.two {
			return "Monitors: 2\n 0: +*HDMI-1 1920/480x1080/270+1920+0  HDMI-1\n 1: +eDP-1 1920/340x1080/190+0+0  eDP-1\n", "", nil
		}
		return "Monitors: 1\n 0: +*eDP-1 1920/309x1080/174+0+0  eDP-1\n", "", nil
	}
	switch args[0] {
	case "range":
		if args[2] == "picture-uri-dark" && !f.dark ||
			(args[2] == "picture-uri-list" || args[2] == "background-mode") && !f.list {
			return "", "No existe la clave", &exec.ExitError{}
		}
		return "type s", "", nil
	case "reset":
		delete(f.values, args[2])
	case "get":
		return f.values[args[2]], "", nil
	case "set":
		f.sets = append(f.sets, args[1:])
		f.values[args[2]] = args[3]
	}
	return "", "", nil
}

func newBackend(t *testing.T, kind string, f *fake) *Backend {
	if f.values == nil {
		f.values = map[string]string{}
	}
	return &Backend{run: f.run, kind: kind, conf: xvideo.Conf{Path: filepath.Join(t.TempDir(), "gnome.conf")}}
}

func file(t *testing.T, name string) *backend.Wallpaper {
	p := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	return backend.FromPath(p)
}

func TestURIRoundTrip(t *testing.T) {
	for _, p := range []string{"/a/b.png", "/home/u/Mis fondos/l'été #1.jpg", "/x/100%.png"} {
		u := fileURI(p)
		if !strings.HasPrefix(u, "file:///") || uriPath(u) != p {
			t.Errorf("%q → %q → %q", p, u, uriPath(u))
		}
	}
	if uriPath("https://example.org/x.png") != "" || uriPath("") != "" {
		t.Fatal("solo file://")
	}
}

func TestGnomeSetsLightAndDark(t *testing.T) {
	f, w := &fake{dark: true, values: map[string]string{"picture-options": "'zoom'"}}, file(t, "fondo de prueba.png")
	b := newBackend(t, "gnome", f)
	if err := b.Apply(w, ""); err != nil {
		t.Fatal(err)
	}
	want := "'" + fileURI(w.Path) + "'"
	var keys []string
	for _, s := range f.sets {
		if s[0] != "org.gnome.desktop.background" {
			t.Fatalf("esquema %q", s[0])
		}
		if s[1] == "picture-uri" || s[1] == "picture-uri-dark" {
			if s[2] != want {
				t.Fatalf("%s = %s, quería %s", s[1], s[2], want)
			}
			keys = append(keys, s[1])
		}
	}
	if !slices.Equal(keys, []string{"picture-uri", "picture-uri-dark"}) {
		t.Fatalf("claves: %v", keys)
	}
	if c, err := b.Current(""); err != nil || c.Path != w.Path {
		t.Fatalf("Current = %v, %v", c, err)
	}
}

func TestCinnamonSchemaWithoutDark(t *testing.T) {
	f, w := &fake{values: map[string]string{"picture-options": "'zoom'"}}, file(t, "a.jpg")
	b := newBackend(t, "cinnamon", f)
	if err := b.Apply(w, ""); err != nil {
		t.Fatal(err)
	}
	if len(f.sets) != 1 || f.sets[0][0] != "org.cinnamon.desktop.background" || f.sets[0][1] != "picture-uri" {
		t.Fatalf("órdenes: %v", f.sets)
	}
}

// Cinnamon 6.8: cada pantalla su fondo en picture-uri-list (no una imagen ancha, que Cinnamon pondría entera en cada una).
func TestCinnamonListOneBackgroundPerScreen(t *testing.T) {
	before := "[{'picture-uri': <'file:///usr/share/backgrounds/suyo.jpg'>, 'picture-options': <'zoom'>}]"
	f := &fake{list: true, two: true, values: map[string]string{"background-mode": "'mirror'", "picture-uri-list": before}}
	b := newBackend(t, "cinnamon", f)
	left, right := file(t, "alas.jpg"), file(t, "chica.jpg")
	if err := b.Apply(left, "eDP-1"); err != nil {
		t.Fatal(err)
	}
	if err := b.Apply(right, "HDMI-1"); err != nil {
		t.Fatal(err)
	}
	list := f.values["picture-uri-list"]
	for _, want := range []string{"{'connector': <'HDMI-1'>, 'picture-uri': <'" + fileURI(right.Path) + "'>",
		"{'connector': <'eDP-1'>, 'picture-uri': <'" + fileURI(left.Path) + "'>"} {
		if !strings.Contains(list, want) {
			t.Fatalf("falta %s en %s", want, list)
		}
	}
	if f.values["background-mode"] != "'independent'" || f.values["picture-uri"] != "" {
		t.Fatalf("modo %s, picture-uri %q", f.values["background-mode"], f.values["picture-uri"])
	}
	// Al desinstalar, su lista y su modo de antes.
	if err := b.Reset(""); err != nil {
		t.Fatal(err)
	}
	if f.values["picture-uri-list"] != before || f.values["background-mode"] != "'mirror'" {
		t.Fatalf("no se restauró: %s / %s", f.values["picture-uri-list"], f.values["background-mode"])
	}
}

// Si la lista de antes es la imagen compuesta de una versión anterior, al desinstalar va el fondo predeterminado.
func TestCinnamonListForgetsOwnComposite(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	span := "[{'picture-uri': <'" + fileURI(filepath.Join(sys.CacheDir(), "span-1.jpg")) + "'>, 'picture-options': <'zoom'>}]"
	f := &fake{list: true, two: true, values: map[string]string{"background-mode": "'mirror'", "picture-uri-list": span}}
	b := newBackend(t, "cinnamon", f)
	if err := b.Apply(file(t, "a.jpg"), ""); err != nil {
		t.Fatal(err)
	}
	if err := b.Reset(""); err != nil {
		t.Fatal(err)
	}
	if v, ok := f.values["picture-uri-list"]; ok {
		t.Fatalf("queda %s", v)
	}
}

// Las pantallas que aún no tienen fondo de WLSelector toman el que mostraba Cinnamon (la entrada de «mirror»).
func TestCinnamonListFillsFromWhatItShowed(t *testing.T) {
	f := &fake{list: true, two: true, values: map[string]string{"background-mode": "'mirror'",
		"picture-uri-list": "[{'picture-uri': <'file:///usr/share/backgrounds/Mi%20fondo.jpg'>, 'picture-options': <'zoom'>}]"}}
	b := newBackend(t, "cinnamon", f)
	if err := b.Apply(file(t, "a.jpg"), "HDMI-1"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(f.values["picture-uri-list"], "{'connector': <'eDP-1'>, 'picture-uri': <'file:///usr/share/backgrounds/Mi%20fondo.jpg'>") {
		t.Fatal(f.values["picture-uri-list"])
	}
}

func TestCurrentReadsWhatTheDesktopShows(t *testing.T) {
	f := &fake{values: map[string]string{"picture-uri": "'file:///usr/share/backgrounds/Mi%20fondo.jpg'"}}
	b := newBackend(t, "gnome", f)
	c, err := b.Current("")
	if err != nil || c.Path != "/usr/share/backgrounds/Mi fondo.jpg" {
		t.Fatalf("Current = %v, %v", c, err)
	}
}

func TestVideoOnWaylandExplains(t *testing.T) {
	b := newBackend(t, "gnome", &fake{})
	err := b.Apply(file(t, "v.mp4"), "")
	var be *backend.Error
	if !errors.As(err, &be) || !strings.Contains(err.Error(), "Wayland") {
		t.Fatalf("error = %v", err)
	}
}

func TestSingleScreenUndoesSpanned(t *testing.T) {
	f := &fake{values: map[string]string{"picture-options": "'spanned'"}}
	b := newBackend(t, "gnome", f)
	b.conf.Set("options_before", "scaled")
	if err := b.Apply(file(t, "a.png"), ""); err != nil {
		t.Fatal(err)
	}
	if f.values["picture-options"] != "'scaled'" {
		t.Fatalf("picture-options = %s", f.values["picture-options"])
	}
}

func TestShortcutsKeepTheUsersOwn(t *testing.T) {
	for _, kind := range []string{"gnome", "cinnamon"} {
		f := &fake{}
		b := newBackend(t, kind, f)
		listSchema, listKey, _, entry := b.keys()
		f.values[listKey] = "['" + entry("custom0") + "']"
		if _, err := b.registerShortcut("/usr/bin/wlselector", "/opt/Mis apps/wlselector-gui"); err != nil {
			t.Fatal(err)
		}
		if _, err := b.registerShortcut("/usr/bin/wlselector", "/opt/Mis apps/wlselector-gui"); err != nil { // otra vez: sin duplicar
			t.Fatal(err)
		}
		want := []string{entry("custom0"), entry("wlselector"), entry("wlselector-peek")}
		if got := parseList(f.values[listKey]); !slices.Equal(got, want) {
			t.Fatalf("%s: lista %v, quería %v", kind, got, want)
		}
		var cmd, binding string
		for _, s := range f.sets {
			if strings.HasSuffix(s[0], b.itemPath("wlselector")) && s[1] == "command" {
				cmd = s[2]
			}
			if strings.HasSuffix(s[0], b.itemPath("wlselector")) && s[1] == "binding" {
				binding = s[2]
			}
			if s[0] != listSchema && !strings.Contains(s[0], ":/org/") {
				t.Fatalf("%s: esquema sin ruta %q", kind, s[0])
			}
		}
		if cmd != `'"/opt/Mis apps/wlselector-gui" --hud'` {
			t.Fatalf("%s: orden %s", kind, cmd)
		}
		if kind == "cinnamon" && binding != "['<Super><Alt>w']" || kind == "gnome" && binding != "'<Super><Alt>w'" {
			t.Fatalf("%s: combinación %s", kind, binding)
		}
		if err := b.unregister(); err != nil {
			t.Fatal(err)
		}
		if got := parseList(f.values[listKey]); !slices.Equal(got, []string{entry("custom0")}) {
			t.Fatalf("%s: tras quitar, %v", kind, got)
		}
	}
	if parseList("@as []") != nil || formatList(nil) != "@as []" {
		t.Fatal("lista vacía")
	}
}
