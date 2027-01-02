// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package pause

import (
	"os"
	"path/filepath"
	"testing"
)

// TestReasons: se guardan, se leen y se borran; el de un programa que ya no está no cuenta (y se borra).
func TestReasons(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	if len(Reasons()) != 0 {
		t.Fatal("sin motivos al empezar")
	}
	SetReason(ScreenKey("HDMI-A-1"), WindowReason(WhenBig, "vivaldi-stable  (ventana)"))
	SetReason("juego", Reason{Kind: ByGame, Who: "RetroArch"})
	got := Reasons()
	if got["pantalla-HDMI-A-1"] != (Reason{ByBig, "vivaldi-stable (ventana)"}) || got["juego"] != (Reason{ByGame, "RetroArch"}) {
		t.Fatalf("motivos: %+v", got)
	}
	if k := ReasonKeys(got); len(k) != 2 || k[0] != "juego" {
		t.Fatalf("claves: %v", k)
	}
	SetReason("juego", Reason{})
	if _, ok := Reasons()["juego"]; ok {
		t.Fatal("el motivo borrado sigue")
	}
	// uno de un programa que ya terminó
	dead := reasonPath("pantalla-WL-1")
	if err := os.WriteFile(dead, []byte("999999999\nbateria\n\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if _, ok := Reasons()["pantalla-WL-1"]; ok {
		t.Fatal("cuenta el motivo de un programa que ya no está")
	}
	if _, err := os.Stat(dead); !os.IsNotExist(err) {
		t.Fatal("no se borró el motivo viejo")
	}
	// una clave con caracteres raros no sale de la carpeta
	SetReason("pantalla-../../x", Reason{Kind: ByBattery})
	if m, _ := filepath.Glob(filepath.Join(os.Getenv("XDG_RUNTIME_DIR"), "wlselector", "motivo-*")); len(m) != 2 {
		t.Fatalf("archivos: %v", m)
	}
}
