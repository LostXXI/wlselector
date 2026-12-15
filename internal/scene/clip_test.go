// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"math"
	"testing"
)

func near(a, b box) bool {
	for i := range a {
		if math.Abs(a[i]-b[i]) > 1e-9 {
			return false
		}
	}
	return true
}

// La zona con imagen se mide solo dentro de la imagen (la textura puede ser más grande) y por la opacidad.
func TestAlphaBox(t *testing.T) {
	const stride, iw, ih = 6, 4, 3
	pix := make([]byte, stride*4*4)
	for i := range pix {
		pix[i] = 255 // todo opaco: lo de fuera de la imagen no debe contar
	}
	for y := range ih {
		for x := range iw {
			pix[(y*stride+x)*4+3] = 0
		}
	}
	if b := alphaBox(pix, stride, iw, ih); b[0] < b[2] && b[1] < b[3] {
		t.Fatalf("imagen transparente: %v", b)
	}
	pix[(1*stride+1)*4+3] = 1
	pix[(2*stride+2)*4+3] = 200
	if b, want := alphaBox(pix, stride, iw, ih), (box{1.0 / 4, 1.0 / 3, 3.0 / 4, 1}); !near(b, want) {
		t.Fatalf("%v, quería %v", b, want)
	}
}

// Lo que se ve de una capa del doble de la pantalla, centrada, es su mitad central; de una que la cubre justo, toda.
func TestVisibleBox(t *testing.T) {
	if b := visibleBox(affine{1, 0, 0, 0, 1, 0}); !near(b, wholeBox) {
		t.Fatal(b)
	}
	if b, want := visibleBox(affine{2, 0, 0, 0, 2, 0}), (box{0.25, 0.25, 0.75, 0.75}); !near(b, want) {
		t.Fatalf("%v, quería %v", b, want)
	}
	// movida a la derecha media pantalla: se ve su parte izquierda
	if b, want := visibleBox(affine{1, 0, 1, 0, 1, 0}), (box{0, 0, 0.5, 1}); !near(b, want) {
		t.Fatalf("%v, quería %v", b, want)
	}
}

// Lo que mueve cada efecto, con las cuentas de sus shaders.
func TestLocalEffectsReach(t *testing.T) {
	values := map[string]float64{"g_Amp": 0.5, "g_Strength": 0.3, "g_FlowAmp": 2, "g_Ratio": 1, "g_AudioMultiply": 2}
	at := func(n string) float64 { return values[n] }
	cases := []struct {
		effect string
		combos map[string]int
		want   float64
		ok     bool
	}{
		{"opacity", nil, 0, true},
		{"pulse", nil, 0, true},
		{"shake", nil, 0.25 * 1.004, true},
		{"shake", map[string]int{"AUDIOPROCESSING": 1}, 3 * 0.25 * 1.004, true},
		{"waterwaves", nil, 0.09, true},
		{"waterflow", nil, 1.004 * 2 * 0.05, true},
		{"foliagesway", nil, math.Sqrt2 * 4 * 0.09 * 0.005, true}, // búfer cuadrado: a = 1
		{"foliagesway", map[string]int{"MODE": 1}, 0, false},
	}
	for _, c := range cases {
		dx, dy, ok := localEffects[c.effect](at, c.combos, 100, 100)
		if ok != c.ok || ok && (math.Abs(dx-c.want) > 1e-12 || math.Abs(dy-c.want) > 1e-12) {
			t.Errorf("%s %v: %v %v %v, quería %v %v", c.effect, c.combos, dx, dy, ok, c.want, c.ok)
		}
	}
}
