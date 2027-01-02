// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import "testing"

// Cada versión trae sus novedades en los tres idiomas, la más nueva primero, y la de ahora está la primera.
func TestChangelogComplete(t *testing.T) {
	list := changelog()
	if len(list) == 0 || list[0].Version != releaseNumber() {
		t.Fatalf("faltan las novedades de la %s en novedades.json", releaseNumber())
	}
	for _, e := range list {
		if len(e.Es) == 0 || len(e.Es) != len(e.En) || len(e.Es) != len(e.Ja) {
			t.Errorf("%s: las novedades no están en los tres idiomas", e.Version)
		}
	}
}

// Sale tras actualizar; no la primera vez que se usa ni si ya se vio.
func TestShowChangelogAtStart(t *testing.T) {
	list := []changelogEntry{{Version: "0.3.13"}}
	for _, c := range []struct {
		seen, current string
		used, want    bool
	}{
		{"0.3.12", "0.3.13", true, true},  // actualizado
		{"", "0.3.13", true, true},        // venía de una versión sin novedades (0.3.12 o antes)
		{"", "0.3.13", false, false},      // recién instalado
		{"0.3.13", "0.3.13", true, false}, // ya vistas
		{"0.3.12", "0.3.14", true, false}, // esta versión no trae novedades
	} {
		if got := showChangelogAtStart(c.seen, c.current, c.used, list); got != c.want {
			t.Errorf("%+v: %v", c, got)
		}
	}
}
