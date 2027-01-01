// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package sys

import (
	"os"
	"path/filepath"
	"testing"
)

func fakeTools(t *testing.T, stamp string) string {
	t.Helper()
	src := filepath.Join(t.TempDir(), "herramientas")
	for _, d := range []string{"bin", "lib"} {
		if err := os.MkdirAll(filepath.Join(src, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	write := func(p, s string, mode os.FileMode) {
		if err := os.WriteFile(filepath.Join(src, p), []byte(s), mode); err != nil {
			t.Fatal(err)
		}
	}
	write(toolsStamp, stamp+"\n", 0o644)
	write("bin/mpv", "#!/bin/sh\n", 0o755)
	write("lib/libmpv.so.2", "elf", 0o644)
	if err := os.Symlink("libmpv.so.2", filepath.Join(src, "lib", "libmpv.so")); err != nil {
		t.Fatal(err)
	}
	return src
}

func TestInstallTools(t *testing.T) {
	base := filepath.Join(t.TempDir(), "herramientas")
	bin, err := installTools(fakeTools(t, "aaa"), base)
	if err != nil || bin != filepath.Join(base, "aaa", "bin") {
		t.Fatalf("installTools = %q, %v", bin, err)
	}
	if fi, err := os.Stat(filepath.Join(bin, "mpv")); err != nil || fi.Mode().Perm() != 0o755 {
		t.Fatalf("mpv copiado: %v %v", fi, err)
	}
	if l, err := os.Readlink(filepath.Join(base, "aaa", "lib", "libmpv.so")); err != nil || l != "libmpv.so.2" {
		t.Fatalf("enlace: %q %v", l, err)
	}
	// Otra vez, la misma: no se vuelve a copiar (un archivo añadido a la copia sigue ahí).
	mark := filepath.Join(base, "aaa", "bin", "marca")
	os.WriteFile(mark, nil, 0o644)
	if _, err := installTools(fakeTools(t, "aaa"), base); err != nil || !IsFile(mark) {
		t.Fatalf("la segunda vez se copió de nuevo: %v", err)
	}
	// Una versión nueva sustituye a la anterior.
	bin, err = installTools(fakeTools(t, "bbb"), base)
	if err != nil || !IsFile(filepath.Join(bin, "mpv")) || IsDir(filepath.Join(base, "aaa")) {
		t.Fatalf("versión nueva: %q %v (¿queda la anterior? %v)", bin, err, IsDir(filepath.Join(base, "aaa")))
	}
	if left, _ := os.ReadDir(base); len(left) != 1 {
		t.Fatalf("quedan %d carpetas, se esperaba 1", len(left))
	}
}

func TestInstallToolsWithout(t *testing.T) {
	base := filepath.Join(t.TempDir(), "herramientas")
	if bin, err := installTools(t.TempDir(), base); bin != "" || err != nil || IsDir(base) {
		t.Fatalf("sin programas: %q %v", bin, err)
	}
	src := fakeTools(t, "../x")
	if _, err := installTools(src, base); err == nil {
		t.Fatal("una marca con «..» se aceptó")
	}
}

func TestSystemHas(t *testing.T) {
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	sysBin, own := t.TempDir(), filepath.Join(ToolsDir(), "abc", "bin")
	os.MkdirAll(own, 0o755)
	os.WriteFile(filepath.Join(sysBin, "swaybg"), nil, 0o755)
	os.WriteFile(filepath.Join(own, "swaybg"), nil, 0o755)
	os.WriteFile(filepath.Join(own, "awww"), nil, 0o755)
	t.Setenv("PATH", sysBin+string(os.PathListSeparator)+own)
	if !SystemHas("swaybg") || SystemHas("awww") || !Has("awww") {
		t.Fatalf("SystemHas(swaybg)=%v SystemHas(awww)=%v Has(awww)=%v", SystemHas("swaybg"), SystemHas("awww"), Has("awww"))
	}
}
