// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package guard

import (
	"bytes"
	"encoding/binary"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func write(t *testing.T, path string, data []byte) {
	t.Helper()
	os.MkdirAll(filepath.Dir(path), 0o755)
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

// pkg arma un scene.pkg con esos archivos (el formato de Wallpaper Engine: PKGV, índice y datos).
func pkg(files map[string][]byte) []byte {
	var idx, data bytes.Buffer
	str := func(b *bytes.Buffer, s string) { binary.Write(b, binary.LittleEndian, int32(len(s))); b.WriteString(s) }
	str(&idx, "PKGV0001")
	binary.Write(&idx, binary.LittleEndian, int32(len(files)))
	names := make([]string, 0, len(files))
	for n := range files {
		names = append(names, n)
	}
	slices.Sort(names)
	for _, n := range names {
		str(&idx, n)
		binary.Write(&idx, binary.LittleEndian, int32(data.Len()))
		binary.Write(&idx, binary.LittleEndian, int32(len(files[n])))
		data.Write(files[n])
	}
	return append(idx.Bytes(), data.Bytes()...)
}

func TestCleanSceneHasNoPrograms(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "project.json"), []byte(`{"type": "scene"}`))
	write(t, filepath.Join(d, "preview.gif"), []byte("GIF89a"))
	write(t, filepath.Join(d, "scene.pkg"), pkg(map[string][]byte{"scene.json": []byte("{}"),
		"materials/a.tex": []byte("TEXV0005"), "shaders/a.frag": []byte("uniform float x;")}))
	if got := Programs(d); len(got) != 0 {
		t.Fatalf("una escena limpia trae %v", got)
	}
}

func TestFindsHiddenPrograms(t *testing.T) {
	d := t.TempDir()
	write(t, filepath.Join(d, "project.json"), []byte(`{"type": "scene"}`))
	write(t, filepath.Join(d, "extra", "setup.exe"), []byte("MZ\x90\x00"))
	write(t, filepath.Join(d, "fondo.mp4"), []byte("\x7fELF\x02")) // un «vídeo» que es un programa de Linux
	write(t, filepath.Join(d, "leeme.txt"), []byte("#!/bin/sh\n")) // un script
	write(t, filepath.Join(d, "scene.pkg"), pkg(map[string][]byte{"scene.json": []byte("{}"),
		"materials/tex.tex": []byte("MZ\x90\x00"), "run.bat": []byte("echo")}))
	got := Programs(d)
	want := []string{"extra/setup.exe", "fondo.mp4", "leeme.txt", "scene.pkg/materials/tex.tex", "scene.pkg/run.bat"}
	slices.Sort(got)
	if !slices.Equal(got, want) {
		t.Fatalf("Programs = %v", got)
	}
	if !File(filepath.Join(d, "fondo.mp4")) || File(filepath.Join(d, "project.json")) {
		t.Fatal("File no distingue un programa de un archivo normal")
	}
}
