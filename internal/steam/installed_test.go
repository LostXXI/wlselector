// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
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
