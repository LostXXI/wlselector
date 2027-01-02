// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/LostXXI/wlselector/internal/sys"
)

// fakeEngine crea una instalación de Wallpaper Engine (solo lo que mira WLSelector) en dir.
func fakeEngine(t *testing.T, dir string) string {
	t.Helper()
	f := filepath.Join(dir, "assets", "shaders", "genericimage2.frag")
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		t.Fatal(err)
	}
	os.WriteFile(f, []byte("//"), 0o644)
	return dir
}

func TestSystemEngine(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	home := t.TempDir()
	root := filepath.Join(home, ".local", "share", "Steam")
	other := filepath.Join(home, "disco2", "SteamLibrary") // otra biblioteca, en otro disco
	os.MkdirAll(filepath.Join(root, "steamapps"), 0o755)
	os.MkdirAll(filepath.Join(other, "steamapps"), 0o755)
	os.Symlink(root, filepath.Join(home, ".steam-enlace")) // ~/.steam/steam suele ser un enlace: no se repite
	os.WriteFile(filepath.Join(root, "steamapps", "libraryfolders.vdf"), []byte(`"libraryfolders"
{
	"0" { "path" "`+root+`" }
	"1" { "path" "`+other+`" "apps" { "431960" "1" } }
}`), 0o644)
	old := steamRoots
	steamRoots = func() []string {
		return []string{root, filepath.Join(home, ".steam-enlace"), filepath.Join(home, "no-existe")}
	}
	t.Cleanup(func() { steamRoots = old })

	if src, dir := EngineSource(); src != "" || dir != "" || EngineAssets() != "" {
		t.Fatal("sin Wallpaper Engine:", src, dir)
	}
	if libs := steamLibraries(); !slices.Equal(libs, []string{root, other}) {
		t.Fatal("bibliotecas:", libs)
	}

	// Instalado en la otra biblioteca, con un proyecto propio y fondos del Workshop en Steam.
	we := fakeEngine(t, filepath.Join(other, "steamapps", "common", "wallpaper_engine"))
	os.MkdirAll(filepath.Join(we, "projects", "myprojects", "miku"), 0o755)
	os.MkdirAll(filepath.Join(other, "steamapps", "workshop", "content", AppID, "123"), 0o755)
	if src, dir := EngineSource(); src != "steam" || dir != we || EngineAssets() != filepath.Join(we, "assets") {
		t.Fatal("el de Steam:", src, dir, EngineAssets())
	}
	if p := EngineProjects(); !slices.Equal(p, []string{filepath.Join(we, "projects", "myprojects")}) {
		t.Fatal("proyectos:", p)
	}
	if w := SystemWorkshops(); !slices.Equal(w, []string{filepath.Join(other, "steamapps", "workshop", "content", AppID)}) {
		t.Fatal("Workshop:", w)
	}

	// Una carpeta elegida a mano (vale la suya o su carpeta assets) manda sobre la de Steam.
	mine := fakeEngine(t, filepath.Join(home, "mi-wallpaper-engine"))
	if root, err := SetCustomEngine(filepath.Join(mine, "assets")); err != nil || root != mine {
		t.Fatal(root, err)
	}
	if src, dir := EngineSource(); src != "custom" || dir != mine || EngineAssets() != filepath.Join(mine, "assets") {
		t.Fatal("la elegida:", src, dir)
	}
	if _, err := SetCustomEngine(home); err != ErrNotEngine {
		t.Fatal("una carpeta sin assets no vale:", err)
	}
	if src, _ := EngineSource(); src != "custom" {
		t.Fatal("un intento fallido no cambia la elegida")
	}
	// Volver a buscarlo solo.
	if _, err := SetCustomEngine(""); err != nil || CustomEngine() != "" {
		t.Fatal(err)
	}
	if src, _ := EngineSource(); src != "steam" {
		t.Fatal(src)
	}

	// El que instala WLSelector va antes que el de Steam (y solo ese se puede borrar desde WLSelector).
	fakeEngine(t, filepath.Dir(OwnAssets()))
	if src, _ := EngineSource(); src != "own" || EngineAssets() != OwnAssets() {
		t.Fatal(src, EngineAssets())
	}
	if err := RemoveEngine(); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(we, "assets")); err != nil {
		t.Fatal("borrar el de WLSelector no toca el de Steam:", err)
	}
}

// Una escena dentro de una instalación de Wallpaper Engine (projects/myprojects/<id>) se dibuja con esa instalación
// aunque WLSelector no tenga otra, también si se llega a ella por un enlace.
func TestEngineAroundScene(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("WLSELECTOR_PORTABLE", "")
	old := steamRoots
	steamRoots = func() []string { return nil } // sin el Steam de verdad del equipo
	t.Cleanup(func() { steamRoots = old })
	we := fakeEngine(t, filepath.Join(home, "Wallpaper.Engine.v2.8.42"))
	scene := filepath.Join(we, "projects", "myprojects", "3362997197")
	if err := os.MkdirAll(scene, 0o755); err != nil {
		t.Fatal(err)
	}
	if EngineAssets() != "" {
		t.Fatal("no debería haber otro Wallpaper Engine")
	}
	want, _ := sys.Canonical(filepath.Join(we, "assets"))
	if got, _ := sys.Canonical(EngineAssetsFor(scene)); got != want {
		t.Fatalf("EngineAssetsFor = %q, quería %q", got, want)
	}
	link := filepath.Join(home, "workshop")
	if err := os.Symlink(filepath.Join(we, "projects", "myprojects"), link); err != nil {
		t.Fatal(err)
	}
	if got, _ := sys.Canonical(EngineAssetsFor(filepath.Join(link, "3362997197"))); got != want {
		t.Fatalf("por el enlace: %q, quería %q", got, want)
	}
	if got := EngineAssetsFor(t.TempDir()); got != "" {
		t.Fatalf("una carpeta cualquiera no tiene Wallpaper Engine: %q", got)
	}
}

// Una plantilla local se dibuja desde una carpeta que junta su base (enlazada) y lo suyo (copiado, sin seguir enlaces:
// uno que apunte fuera no entra). Solo se rehace si cambió la plantilla.
func TestLocalPresetScene(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))
	t.Setenv("XDG_CACHE_HOME", filepath.Join(home, ".cache"))
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, ".config"))
	t.Setenv("WLSELECTOR_PORTABLE", "")
	old := steamRoots
	steamRoots = func() []string { return nil }
	t.Cleanup(func() { steamRoots = old })

	projects := filepath.Join(home, "myprojects")
	base, preset := filepath.Join(projects, "3122339805"), filepath.Join(projects, "3237277686")
	write := func(p, data string) {
		t.Helper()
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(data), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(filepath.Join(base, "project.json"), `{"type":"scene","file":"scene.json","workshopid":"3122339805","title":"Pixels",
		"general":{"properties":{"color":{"type":"color","value":"0 0 0"},"img":{"type":"scenetexture","value":""}}}}`)
	write(filepath.Join(base, "scene.json"), `{"objects":[]}`)
	write(filepath.Join(base, "files", "del-autor.png"), "png")
	write(filepath.Join(preset, "project.json"), `{"dependency":"3122339805","title":"Kuromi","preview":"preview.jpg",
		"preset":{"color":"1 0 1","img":"files/kuromi.gif"}}`)
	write(filepath.Join(preset, "files", "kuromi.gif"), "gif")
	write(filepath.Join(preset, "preview.jpg"), "jpg")
	secret := filepath.Join(home, "secreto.txt")
	write(secret, "no")
	if err := os.Symlink(secret, filepath.Join(preset, "files", "trampa.gif")); err != nil {
		t.Fatal(err)
	}

	if got := PresetBase(preset); got != base {
		t.Fatalf("PresetBase = %q, quería %q", got, base)
	}
	if PresetBase(base) != "" {
		t.Fatal("el fondo base no es una plantilla")
	}
	merged, ok, err := PresetScene(preset)
	if !ok || err != nil {
		t.Fatal(ok, err)
	}
	if target, err := os.Readlink(filepath.Join(merged, "scene.json")); err != nil || target != filepath.Join(base, "scene.json") {
		t.Fatalf("scene.json debería enlazar al del fondo base: %q %v", target, err)
	}
	for _, f := range []string{"files/kuromi.gif", "preview.jpg"} {
		st, err := os.Lstat(filepath.Join(merged, f))
		if err != nil || !st.Mode().IsRegular() {
			t.Fatalf("%s debería estar copiado dentro: %v %v", f, st, err)
		}
	}
	if !sys.Exists(filepath.Join(merged, "files", "del-autor.png")) {
		t.Fatal("falta el archivo del fondo base en files/")
	}
	if sys.Exists(filepath.Join(merged, "files", "trampa.gif")) {
		t.Fatal("un enlace de la plantilla a un archivo de fuera no debe entrar")
	}
	p, err := ReadProject(merged)
	if err != nil || p.Title != "Kuromi" {
		t.Fatalf("project.json combinado: %+v %v", p, err)
	}
	data, _ := os.ReadFile(filepath.Join(merged, "project.json"))
	if !strings.Contains(string(data), `"value": "1 0 1"`) || !strings.Contains(string(data), `"files/kuromi.gif"`) {
		t.Fatalf("faltan los valores de la plantilla:\n%s", data)
	}

	mark := filepath.Join(merged, "files", "marca")
	write(mark, "x")
	if again, _, _ := PresetScene(preset); again != merged || !sys.Exists(mark) {
		t.Fatal("sin cambios no debería rehacerse")
	}
	later := time.Now().Add(time.Minute)
	os.Chtimes(filepath.Join(preset, "project.json"), later, later)
	if _, _, err := PresetScene(preset); err != nil || sys.Exists(mark) {
		t.Fatal("al cambiar la plantilla debería rehacerse:", err)
	}
}
