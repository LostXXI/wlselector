// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package wlr

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/LostXXI/wlselector/internal/sys"
)

// cosmicHome hace que las pruebas usen carpetas temporales (nunca las de verdad).
func cosmicHome(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_CURRENT_DESKTOP", "COSMIC")
}

func TestCosmicDetected(t *testing.T) {
	cosmicHome(t)
	if !Cosmic() || videoLayer() != "bottom" {
		t.Fatalf("COSMIC no se reconoce: %q %q", compositor(), videoLayer())
	}
}

func TestRonStrings(t *testing.T) {
	odd := `/home/u/Imágenes/"raro"\a.jpg`
	if got := parseRonStrings(ronList([]string{"eDP-1", odd})); !slices.Equal(got, []string{"eDP-1", odd}) {
		t.Fatalf("ida y vuelta: %q", got)
	}
	if got := parseRonStrings(`["eDP-1","HDMI-A-1"]`); !slices.Equal(got, []string{"eDP-1", "HDMI-A-1"}) {
		t.Fatalf("lista de cosmic-bg: %q", got)
	}
	if !strings.Contains(cosmicEntry("all", odd), `source: Path("/home/u/Imágenes/\"raro\"\\a.jpg")`) {
		t.Fatal(cosmicEntry("all", odd))
	}
}

func TestCosmicImagesAndReset(t *testing.T) {
	cosmicHome(t)
	dark := cosmicDir("Dark")
	// El usuario ya tenía un fondo propio y otro ajuste que no es de WLSelector.
	os.MkdirAll(dark, 0o755)
	os.WriteFile(filepath.Join(dark, "all"), []byte("(antes)"), 0o644)
	os.WriteFile(filepath.Join(dark, "otra-cosa"), []byte("x"), 0o644)

	if err := cosmicSetImage("/a.jpg", []string{"eDP-1", "HDMI-A-1"}, true); err != nil {
		t.Fatal(err)
	}
	for _, mode := range cosmicModes {
		if got := sys.ReadText(filepath.Join(cosmicDir(mode), "all")); !strings.Contains(got, `Path("/a.jpg")`) {
			t.Fatalf("%s/all: %q", mode, got)
		}
		if got := sys.ReadText(filepath.Join(cosmicDir(mode), "same-on-all")); got != "true" {
			t.Fatalf("%s/same-on-all: %q", mode, got)
		}
	}
	// Solo una pantalla: su propia entrada; `all` sigue para la otra.
	if err := cosmicSetImage("/b.jpg", []string{"HDMI-A-1"}, false); err != nil {
		t.Fatal(err)
	}
	if got := sys.ReadText(filepath.Join(dark, "output.HDMI-A-1")); !strings.Contains(got, `output: "HDMI-A-1"`) ||
		!strings.Contains(got, `Path("/b.jpg")`) {
		t.Fatalf("output.HDMI-A-1: %q", got)
	}
	if got := parseRonStrings(sys.ReadText(filepath.Join(dark, "backgrounds"))); !slices.Equal(got, []string{"HDMI-A-1"}) {
		t.Fatalf("backgrounds: %q", got)
	}
	if sys.ReadText(filepath.Join(dark, "same-on-all")) != "false" || !strings.Contains(sys.ReadText(filepath.Join(dark, "all")), "/a.jpg") {
		t.Fatal("same-on-all o all mal")
	}
	if m, _ := filepath.Glob(filepath.Join(dark, ".atomicwrite*")); len(m) > 0 {
		t.Fatalf("quedaron temporales: %v", m)
	}
	// La copia es la de la primera vez, no la de la segunda.
	if got := sys.ReadText(filepath.Join(cosmicBackupDir(), "Dark", "all")); got != "(antes)" {
		t.Fatalf("copia: %q", got)
	}

	if err := cosmicReset(); err != nil {
		t.Fatal(err)
	}
	names := func(dir string) (out []string) {
		es, _ := os.ReadDir(dir)
		for _, e := range es {
			out = append(out, e.Name())
		}
		return
	}
	if got := names(dark); !slices.Equal(got, []string{"all", "otra-cosa"}) || sys.ReadText(filepath.Join(dark, "all")) != "(antes)" {
		t.Fatalf("Dark tras desinstalar: %v %q", got, sys.ReadText(filepath.Join(dark, "all")))
	}
	if got := names(cosmicDir("Light")); len(got) != 0 {
		t.Fatalf("Light no tenía nada y quedó: %v", got)
	}
	if sys.IsDir(cosmicBackupDir()) {
		t.Fatal("la copia sigue")
	}
}
