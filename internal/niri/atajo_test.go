// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package niri

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeNiri: carpetas de mentira, un config.kdl con lo que se pase y la versión de niri que se diga.
func fakeNiri(t *testing.T, version, config string) (main string) {
	t.Helper()
	d := t.TempDir()
	for _, v := range []string{"XDG_CONFIG_HOME", "XDG_DATA_HOME", "XDG_CACHE_HOME"} {
		t.Setenv(v, filepath.Join(d, v))
	}
	main = filepath.Join(d, "XDG_CONFIG_HOME/niri/config.kdl")
	os.MkdirAll(filepath.Dir(main), 0o755)
	os.WriteFile(main, []byte(config), 0o644)
	old := niriVersion
	niriVersion = func() string { return version }
	t.Cleanup(func() { niriVersion = old })
	return main
}

func read(t *testing.T, p string) string {
	t.Helper()
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	return string(b)
}

func TestNiriShortcutKeys(t *testing.T) {
	for k, ok := range map[string]bool{
		"Mod+Alt+W": true, "Mod+Shift+S": true, "Ctrl+Alt+Return": true, "F9": true, "Print": true, "Super+1": true,
		"W": false, "Shift+W": false, "Mod+": false, "": false, `Mod+W" { spawn "x"; }`: false, "Mod+Alt+W {": false,
	} {
		if err := CheckKey(k); (err == nil) != ok {
			t.Errorf("CheckKey(%q) = %v", k, err)
		}
	}
	if h := Human("Mod+Shift+s"); h != "Meta+Shift+S" {
		t.Errorf("Human = %s", h)
	}
	if combo("Mod+Alt+W") != combo("alt+Super+w") || combo("Mod+W") == combo("Mod+Shift+W") {
		t.Error("combo no compara bien")
	}
}

func TestReadsUserBinds(t *testing.T) {
	text := `input { keyboard { xkb { layout "es"; } } }
binds {
    // Mod+Q { close-window; }
    /-Mod+E { spawn "nautilus"; }
    Mod+T hotkey-overlay-title="Terminal" { spawn "foot"; }
    Mod+Shift+S {
        screenshot
    }
    Super+Alt+W { spawn "otra"; } /* comentario { */
    Mod+B { spawn "sh" "-c" "echo '}'"; }
}
layout { gaps 8; }
`
	keys := boundKeys(text)
	for _, k := range []string{"Mod+T", "Mod+Shift+S", "Mod+Alt+W", "Mod+B"} {
		if _, ok := keys[combo(k)]; !ok {
			t.Errorf("no ve %s en %v", k, keys)
		}
	}
	for _, k := range []string{"Mod+Q", "Mod+E", "screenshot", "gaps"} {
		if _, ok := keys[combo(k)]; ok {
			t.Errorf("ve %s, que no es un atajo", k)
		}
	}
}

// El atajo elegido llega a wlselector.kdl; uno que ya usa config.kdl no se pone y se queda el de antes.
func TestChangesNiriShortcut(t *testing.T) {
	main := fakeNiri(t, "niri 26.04 (unknown commit)", "binds {\n    Mod+T { spawn \"foot\"; }\n}\n")
	file := filepath.Join(filepath.Dir(main), "wlselector.kdl")
	if _, err := RegisterShortcut("/x/wlselector", "/x/wlselector-gui", ""); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(read(t, file), `Mod+Alt+W hotkey-overlay-title="WLSelector: selector rápido" { spawn "/x/wlselector-gui" "--hud"; }`) {
		t.Fatal(read(t, file))
	}
	msg, err := RegisterShortcut("/x/wlselector", "/x/wlselector-gui", "Mod+Shift+S")
	if err != nil || !strings.Contains(msg, "Meta+Shift+S") || !strings.Contains(read(t, file), "Mod+Shift+S hotkey") {
		t.Fatalf("%s %v\n%s", msg, err, read(t, file))
	}
	if Shortcut() != "Mod+Shift+S" {
		t.Fatal(Shortcut())
	}
	if _, err := RegisterShortcut("/x/wlselector", "/x/wlselector-gui", "Super+T"); err == nil || !strings.Contains(err.Error(), "Mod+T") {
		t.Fatalf("choca con Mod+T y no avisa: %v", err)
	}
	if Shortcut() != "Mod+Shift+S" || !strings.Contains(read(t, file), "Mod+Shift+S hotkey") {
		t.Fatalf("no volvió al de antes: %s\n%s", Shortcut(), read(t, file))
	}
	if _, err := RegisterShortcut("/x/wlselector", "/x/wlselector-gui", "W"); err == nil || Shortcut() != "Mod+Shift+S" {
		t.Fatalf("aceptó W sola: %v", err)
	}
}

// niri anterior a 25.11 no entiende include ni (antes de 25.02) hotkey-overlay-title: todo va en config.kdl, el
// atajo dentro del binds del usuario. Al actualizar niri se pasa a wlselector.kdl.
func TestOldNiriWithoutInclude(t *testing.T) {
	before := "input {}\n\nbinds {\n    Mod+T { spawn \"foot\"; }\n}\n\n// WLSelector (fondos y atajo Meta+Alt+W)\n" + includeLine + "\n"
	main := fakeNiri(t, "niri 25.01 (abc)", before)
	dir := filepath.Dir(main)
	os.WriteFile(filepath.Join(dir, "wlselector.kdl"), []byte("// viejo\n"), 0o644)
	for range 2 {
		if _, err := RegisterShortcut("/x/wlselector", "/x/gui", ""); err != nil {
			t.Fatal(err)
		}
	}
	text := read(t, main)
	if strings.Contains(text, includeLine) || strings.Contains(text, "hotkey-overlay-title") || strings.Count(text, "binds {") != 1 ||
		strings.Count(text, legacyBegin) != 1 || strings.Count(text, `Mod+Alt+W { spawn "/x/gui" "--hud"; } `+legacyBind) != 1 ||
		!strings.Contains(text, `spawn-at-startup "/x/wlselector" "_niri-restore"`) {
		t.Fatal(text)
	}
	if _, err := os.Stat(filepath.Join(dir, "wlselector.kdl")); err == nil {
		t.Error("wlselector.kdl sigue ahí")
	}
	if err := validate(main); err != nil { // con el niri de verdad, si está
		t.Fatal(err)
	}
	// Sin binds propio: va en el bloque de WLSelector.
	os.WriteFile(main, []byte("input {}\n"), 0o644)
	writeConfig("/x/wlselector", "/x/gui")
	if text := read(t, main); strings.Count(text, "binds {") != 1 || !strings.Contains(text, "    Mod+Alt+W { spawn") {
		t.Fatal(text)
	}
	// niri nuevo: se quita lo de config.kdl y se usa el include.
	os.WriteFile(main, []byte(strings.Replace(before, includeLine, "", 1)), 0o644)
	writeConfig("/x/wlselector", "/x/gui")
	niriVersion = func() string { return "niri 25.11" }
	writeConfig("/x/wlselector", "/x/gui")
	if text := read(t, main); strings.Contains(text, "WLSelector: selector") || strings.Contains(text, legacyBegin) || strings.Count(text, includeLine) != 1 {
		t.Fatal(text)
	}
}

// Si niri no acepta la configuración nueva, no se toca nada.
func TestNiriRejectsConfig(t *testing.T) {
	main := fakeNiri(t, "niri 26.04", "input {}\n")
	old := validate
	t.Cleanup(func() { validate = old })
	validate = func(p string) error {
		if filepath.Base(p) == "config.kdl" {
			return nil
		}
		return errors.New("niri no acepta la configuración: unexpected property")
	}
	if _, err := writeConfig("/x/wlselector", "/x/gui"); err == nil {
		t.Fatal("no avisó")
	}
	entries, _ := os.ReadDir(filepath.Dir(main))
	if read(t, main) != "input {}\n" || len(entries) != 1 {
		t.Fatalf("tocó la configuración: %q, %d archivos", read(t, main), len(entries))
	}
}

func TestNiriVersions(t *testing.T) {
	old := niriVersion
	t.Cleanup(func() { niriVersion = old })
	for v, want := range map[string]features{
		"niri 26.04 (unknown commit)": {true, true}, "niri 25.11": {true, true}, "niri 25.08 (abc)": {false, true},
		"niri 25.01": {false, false}, "niri 0.1.10": {false, false}, "": {true, true}, "niri raro": {true, true},
	} {
		niriVersion = func() string { return v }
		if got := detectFeatures(); got != want {
			t.Errorf("%q → %+v", v, got)
		}
	}
}
