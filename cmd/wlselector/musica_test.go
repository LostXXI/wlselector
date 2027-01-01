// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestScenePlaySetting(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := loadSceneSettings()
	changed, err := s.readOptions(options{"--play", "on", "--play-volume", "30"})
	if err != nil || !changed {
		t.Fatalf("readOptions: %v, %v", changed, err)
	}
	if err := saveSceneSettings(s); err != nil {
		t.Fatal(err)
	}
	if on, v := loadSceneSettings().playing(); !on || v != 30 {
		t.Fatalf("playing = %v, %d; quiero true, 30", on, v)
	}
	s = loadSceneSettings()
	if _, err := s.readOptions(options{"--play", "off"}); err != nil {
		t.Fatal(err)
	}
	if on, v := s.playing(); on || v != 30 {
		t.Fatalf("playing = %v, %d; quiero false, 30", on, v)
	}
	if _, err := s.readOptions(options{"--play-volume", "150"}); err == nil {
		t.Fatal("un volumen de 150 debería fallar")
	}
}

// Al guardar desde la ventana (--replace), se queda la imagen elegida en la terminal: la ventana aún no sabe cambiarla.
func TestSceneSetReplaceKeepsImages(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "files"), 0o755)
	os.WriteFile(filepath.Join(dir, "files", "gato.gif"), []byte("gif"), 0o644)
	os.WriteFile(filepath.Join(dir, "project.json"), []byte(`{"type": "scene", "workshopid": "123", "general": {"properties": {
		"customimageleft": {"type": "scenetexture", "text": "Left", "value": ""},
		"city": {"type": "textinput", "text": "City", "value": "TYO"}}}}`), 0o644)
	a := &app{}
	quiet := func(f func() error) error { // sin lo que escribe en la terminal
		old := os.Stdout
		os.Stdout, _ = os.Open(os.DevNull)
		defer func() { os.Stdout = old }()
		return f()
	}
	if err := quiet(func() error { return a.cmdScene(options{"set", dir, "customimageleft=files/gato.gif", "city=Lima"}) }); err != nil {
		t.Fatal(err)
	}
	if err := quiet(func() error { return a.cmdScene(options{"set", dir, "--replace", "city=Quito"}) }); err != nil {
		t.Fatal(err)
	}
	v := loadSceneValues(sceneKey(dir))
	if v["customimageleft"] != "files/gato.gif" || v["city"] != "Quito" {
		t.Fatal(v)
	}
	if err := quiet(func() error { return a.cmdScene(options{"set", dir, "customimageleft=../fuera.gif"}) }); err == nil {
		t.Fatal("un archivo fuera de la carpeta de la escena no se acepta")
	}
}
