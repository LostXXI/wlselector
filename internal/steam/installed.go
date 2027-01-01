// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"errors"
	"os"
	"path/filepath"
	"slices"

	"github.com/LostXXI/wlselector/internal/sys"
)

// Wallpaper Engine que ya está en el equipo: instalado con el cliente de Steam (en cualquiera de sus bibliotecas,
// también el de Flatpak o Snap) o una carpeta que eligió el usuario. WLSelector solo lee su carpeta assets: no la copia,
// no la cambia y no la borra (el botón «Borrar Wallpaper Engine» es solo para la que instala WLSelector).

// steamRoots son las carpetas donde suele estar el cliente de Steam. En una variable para las pruebas.
var steamRoots = func() []string {
	h, err := os.UserHomeDir()
	if err != nil {
		return nil
	}
	return []string{
		filepath.Join(h, ".local", "share", "Steam"),
		filepath.Join(h, ".steam", "steam"),
		filepath.Join(h, ".steam", "root"),
		filepath.Join(h, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam"), // Flatpak
		filepath.Join(h, ".var", "app", "com.valvesoftware.Steam", "data", "Steam"),
		filepath.Join(h, "snap", "steam", "common", ".local", "share", "Steam"), // Snap
	}
}

// steamLibraries son las bibliotecas de Steam del usuario: cada cliente y las que apunta su libraryfolders.vdf (otro
// disco, por ejemplo). Sin repetir (~/.steam/steam suele ser un enlace a ~/.local/share/Steam).
func steamLibraries() []string {
	var out []string
	add := func(p string) {
		if c, err := sys.Canonical(p); err == nil && sys.IsDir(filepath.Join(c, "steamapps")) && !slices.Contains(out, c) {
			out = append(out, c)
		}
	}
	for _, root := range steamRoots() {
		add(root)
		for _, f := range []string{filepath.Join(root, "steamapps", "libraryfolders.vdf"), filepath.Join(root, "config", "libraryfolders.vdf")} {
			libs, _ := parseVDF(sys.ReadText(f)).path("libraryfolders").(vdf)
			for _, v := range libs {
				switch lib := v.(type) {
				case vdf: // formato actual: "0" { "path" "/ruta" … }
					if p, ok := lib.path("path").(string); ok {
						add(p)
					}
				case string: // formato antiguo: "1" "/ruta"
					add(lib)
				}
			}
		}
	}
	return out
}

// SystemEngines son las instalaciones de Wallpaper Engine del cliente de Steam (su carpeta, con assets dentro).
func SystemEngines() []string {
	var out []string
	for _, lib := range steamLibraries() {
		if d := filepath.Join(lib, "steamapps", "common", "wallpaper_engine"); hasAssets(filepath.Join(d, "assets")) {
			out = append(out, d)
		}
	}
	return out
}

// SystemWorkshops son las carpetas del Workshop de Wallpaper Engine del cliente de Steam (los fondos a los que el
// usuario está suscrito en Steam), si tienen algo.
func SystemWorkshops() []string {
	var out []string
	for _, lib := range steamLibraries() {
		d := filepath.Join(lib, "steamapps", "workshop", "content", AppID)
		if ents, err := os.ReadDir(d); err == nil && len(ents) > 0 && d != ContentDir() {
			out = append(out, d)
		}
	}
	return out
}

// CustomEngine es la carpeta de Wallpaper Engine que eligió el usuario ("" si no eligió ninguna).
func CustomEngine() string { return sys.ReadState(settingsFile())["engine"] }

// ErrNotEngine: la carpeta elegida no es de Wallpaper Engine.
var ErrNotEngine = errors.New("esa carpeta no es de Wallpaper Engine: dentro tiene que estar su carpeta assets (con assets/shaders)")

// engineRootOf es la carpeta de Wallpaper Engine a partir de la elegida: la suya o su carpeta assets.
func engineRootOf(dir string) (string, error) {
	c, err := sys.Canonical(dir)
	if err != nil {
		return "", err
	}
	switch {
	case hasAssets(filepath.Join(c, "assets")):
		return c, nil
	case hasAssets(c):
		return filepath.Dir(c), nil
	}
	return "", ErrNotEngine
}

// SetCustomEngine guarda la carpeta de Wallpaper Engine elegida (la suya o su carpeta assets). "" vuelve a buscarla sola.
func SetCustomEngine(dir string) (string, error) {
	st := sys.ReadState(settingsFile())
	root := ""
	if dir != "" {
		r, err := engineRootOf(dir)
		if err != nil {
			return "", err
		}
		root = r
		st["engine"] = root
	} else {
		delete(st, "engine")
	}
	os.MkdirAll(filepath.Dir(settingsFile()), 0o755)
	return root, st.Write(settingsFile())
}

// EngineSource dice de dónde salen los archivos de Wallpaper Engine que usan las escenas: "custom" (la carpeta
// elegida), "own" (el que instaló WLSelector), "steam" (el del cliente de Steam) o "" (no hay); y su carpeta.
func EngineSource() (source, dir string) {
	if c := CustomEngine(); c != "" && hasAssets(filepath.Join(c, "assets")) {
		return "custom", c
	}
	if d := ownAssets(); d != "" {
		return "own", filepath.Dir(d)
	}
	if e := SystemEngines(); len(e) > 0 {
		return "steam", e[0]
	}
	return "", ""
}

// EngineAssetsFor es la carpeta assets con la que se dibuja la escena de la carpeta dir: la de EngineAssets o, si no
// hay, la del Wallpaper Engine donde está la escena (<WE>/projects/myprojects/<id>: las del editor de Wallpaper
// Engine o de otros programas, como waywallen, que usan una instalación suya). "" si no hay ninguna.
func EngineAssetsFor(dir string) string {
	if a := EngineAssets(); a != "" {
		return a
	}
	return engineAround(dir)
}

// engineAround busca la carpeta assets de Wallpaper Engine hasta tres carpetas por encima de la escena (projects/
// myprojects/<id>), siguiendo también los enlaces.
func engineAround(dir string) string {
	starts := []string{filepath.Clean(dir)}
	if c, err := sys.Canonical(dir); err == nil && c != starts[0] {
		starts = append(starts, c)
	}
	for _, d := range starts {
		for i := 0; i < 3; i++ {
			if d = filepath.Dir(d); d == filepath.Dir(d) {
				break
			}
			if a := filepath.Join(d, "assets"); hasAssets(a) {
				return a
			}
		}
	}
	return ""
}

// EngineProjects son las carpetas de proyectos propios (projects/myprojects: los que el usuario hizo o guardó con el
// editor de Wallpaper Engine) de las instalaciones de Wallpaper Engine, si tienen algo.
func EngineProjects() []string {
	var roots []string
	if c := CustomEngine(); c != "" {
		roots = append(roots, c)
	}
	roots = append(roots, SystemEngines()...)
	roots = append(roots, engineDir())
	var out []string
	for _, r := range roots {
		d := filepath.Join(r, "projects", "myprojects")
		if ents, err := os.ReadDir(d); err == nil && len(ents) > 0 && !slices.Contains(out, d) {
			out = append(out, d)
		}
	}
	return out
}
