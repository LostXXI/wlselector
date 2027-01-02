// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package library

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

// project escribe el project.json de un proyecto de Wallpaper Engine.
func writeProject(t *testing.T, dir, json string) {
	t.Helper()
	touch(t, dir, "project.json")
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(json), 0o644); err != nil {
		t.Fatal(err)
	}
}

func paths(t *testing.T, lib *Library) []string {
	var out []string
	for _, e := range must(lib.List(Filter{})) {
		out = append(out, e.Path)
	}
	slices.Sort(out)
	return out
}

// Una carpeta como projects/myprojects de Wallpaper Engine: cada proyecto es un solo fondo (su escena o su vídeo); sus
// vistas previas, texturas y demás no entran en la biblioteca.
func TestWallpaperEngineProjects(t *testing.T) {
	d := tmp(t)
	// Escena hecha con el editor: en archivos sueltos (scene.json, sin scene.pkg).
	writeProject(t, filepath.Join(d, "miku"), `{"type":"scene","file":"scene.json","preview":"preview.jpg"}`)
	touch(t, d, "miku", "scene.json")
	touch(t, d, "miku", "preview.jpg")
	touch(t, d, "miku", "materials", "pelo.png")
	// Escena del editor sin «file» en su project.json.
	writeProject(t, filepath.Join(d, "teto"), `{"type":"Scene"}`)
	touch(t, d, "teto", "scene.json")
	touch(t, d, "teto", "preview.gif")
	// Vídeo: solo el vídeo.
	writeProject(t, filepath.Join(d, "lluvia"), `{"type":"video","file":"lluvia.mp4","preview":"preview.jpg"}`)
	touch(t, d, "lluvia", "lluvia.mp4")
	touch(t, d, "lluvia", "preview.jpg")
	// Web: no se pone; tampoco sus imágenes.
	writeProject(t, filepath.Join(d, "reloj"), `{"type":"web","file":"index.html"}`)
	touch(t, d, "reloj", "index.html")
	touch(t, d, "reloj", "preview.jpg")
	touch(t, d, "reloj", "img", "fondo.png")
	// Una imagen suelta de la carpeta sí.
	touch(t, d, "suelta.png")

	lib := memory(t)
	r := must(lib.Import(d))
	want := []string{filepath.Join(d, "lluvia", "lluvia.mp4"), filepath.Join(d, "miku", "project.json"),
		filepath.Join(d, "suelta.png"), filepath.Join(d, "teto", "project.json")}
	if got := paths(t, lib); !slices.Equal(got, want) {
		t.Fatalf("en la biblioteca:\n%v\nesperaba:\n%v", got, want)
	}
	if r.Added != 4 || r.Unsupported != 1 {
		t.Fatalf("%+v", r)
	}
}

// Bibliotecas de antes, que tenían las vistas previas de los proyectos como imágenes: al revisar la carpeta se van.
func TestSyncDropsProjectPreviews(t *testing.T) {
	d := tmp(t)
	writeProject(t, filepath.Join(d, "lluvia"), `{"type":"video","file":"lluvia.mp4"}`)
	video := touch(t, d, "lluvia", "lluvia.mp4")
	preview := touch(t, d, "lluvia", "preview.jpg")
	lib := memory(t)
	must(lib.Import(d))
	must(lib.Import(preview)) // como si la hubiera añadido una versión anterior
	if got := paths(t, lib); len(got) != 2 {
		t.Fatal(got)
	}
	r := must(lib.SyncFolders())
	if got := paths(t, lib); !slices.Equal(got, []string{video}) || r.Removed != 1 {
		t.Fatalf("%v %+v", got, r)
	}
}

// Una plantilla (preset) de myprojects entra como escena si su fondo base está al lado; sin él, no se puede poner.
func TestLocalPresetProjects(t *testing.T) {
	d := tmp(t)
	writeProject(t, filepath.Join(d, "3122339805"), `{"type":"scene","file":"scene.json","workshopid":"3122339805"}`)
	touch(t, d, "3122339805", "scene.json")
	writeProject(t, filepath.Join(d, "3237277686"), `{"dependency":"3122339805","preset":{"color":"1 0 1"},"title":"Kuromi"}`)
	touch(t, d, "3237277686", "files", "kuromi.gif")
	touch(t, d, "3237277686", "preview.jpg")
	writeProject(t, filepath.Join(d, "2849011459"), `{"dependency":"999000111","preset":{"a":1}}`) // su base no está
	touch(t, d, "2849011459", "preview.jpg")

	lib := memory(t)
	r := must(lib.Import(d))
	want := []string{filepath.Join(d, "3122339805", "project.json"), filepath.Join(d, "3237277686", "project.json")}
	if got := paths(t, lib); !slices.Equal(got, want) {
		t.Fatalf("biblioteca: %v\nquería: %v", got, want)
	}
	if r.Unsupported != 1 {
		t.Fatalf("la plantilla sin base debería contar como no soportada: %+v", r)
	}
}
