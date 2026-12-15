// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package sys

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestAppImageLauncher(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	t.Setenv("WLSELECTOR_PORTABLE", "")
	dir := t.TempDir()
	// Un «AppImage» falso con comilla y espacio en el nombre, que dice cómo lo llamaron.
	img := filepath.Join(dir, "WL's Selector.AppImage")
	if err := os.WriteFile(img, []byte("#!/bin/sh\necho \"$@\"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	path, err := appImageLauncher(img, "wlselector-gui")
	if err != nil {
		t.Fatal(err)
	}
	if path != filepath.Join(LauncherDir(), "wlselector-gui") {
		t.Fatalf("ruta %q", path)
	}
	out, err := exec.Command(path, "--hud", "a b").Output()
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(out)); got != "gui --hud a b" {
		t.Fatalf("el lanzador pasó %q", got)
	}
	// Si el AppImage se mueve, se reescribe.
	moved := filepath.Join(dir, "otro.AppImage")
	if err := os.Rename(img, moved); err != nil {
		t.Fatal(err)
	}
	if _, err := appImageLauncher(moved, "wlselector"); err != nil {
		t.Fatal(err)
	}
	out, err = exec.Command(filepath.Join(LauncherDir(), "wlselector"), "status").Output()
	if err != nil || strings.TrimSpace(string(out)) != "cli status" {
		t.Fatalf("lanzador de la línea de órdenes: %q, %v", out, err)
	}
}

func TestAppImageOutside(t *testing.T) {
	// Variables heredadas de otro AppImage: este programa no está dentro, así que no cuenta.
	t.Setenv("APPIMAGE", "/x/Otro.AppImage")
	t.Setenv("APPDIR", "/tmp/.mount_nada")
	if AppImage() != "" {
		t.Fatal("se tomó por AppImage un programa de fuera")
	}
	exe, _ := os.Executable()
	if s, err := Self(); err != nil || s != exe {
		t.Fatalf("Self() = %q, %v; quería %q", s, err, exe)
	}
}
