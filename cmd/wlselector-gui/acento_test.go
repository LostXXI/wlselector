// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"image"
	"image/color"
	"strconv"
	"testing"
)

func filled(w, h int, at func(x, y int) color.RGBA) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := range h {
		for x := range w {
			img.SetRGBA(x, y, at(x, y))
		}
	}
	return img
}

func TestVividTone(t *testing.T) {
	// Gris: sin acento.
	if c := vividTone(filled(64, 36, func(x, y int) color.RGBA { return color.RGBA{90, 90, 90, 255} })); c != "" {
		t.Errorf("gris: %q, quería vacío", c)
	}
	// Casi todo oscuro con una franja roja viva: el acento es rojo y claro.
	c := vividTone(filled(64, 36, func(x, y int) color.RGBA {
		if x < 12 {
			return color.RGBA{220, 30, 40, 255}
		}
		return color.RGBA{20, 22, 30, 255}
	}))
	if len(c) != 7 {
		t.Fatalf("rojo: %q", c)
	}
	r, _ := strconv.ParseUint(c[1:3], 16, 8)
	g, _ := strconv.ParseUint(c[3:5], 16, 8)
	b, _ := strconv.ParseUint(c[5:7], 16, 8)
	if r <= g || r <= b || r < 200 {
		t.Errorf("rojo: %s no es un rojo claro", c)
	}
	// Azul abundante y un poco de amarillo: gana el azul.
	c = vividTone(filled(64, 36, func(x, y int) color.RGBA {
		if x < 50 {
			return color.RGBA{40, 90, 200, 255}
		}
		return color.RGBA{230, 200, 40, 255}
	}))
	b, _ = strconv.ParseUint(c[5:7], 16, 8)
	r, _ = strconv.ParseUint(c[1:3], 16, 8)
	if b <= r {
		t.Errorf("azul: %s, quería azul", c)
	}
}

func TestHSLRoundTrip(t *testing.T) {
	for _, c := range [][3]float64{{1, 0, 0}, {0.2, 0.6, 0.9}, {0.5, 0.5, 0.1}, {0.9, 0.3, 0.7}} {
		h, s, l := toHSL(c[0], c[1], c[2])
		r, g, b := fromHSL(h, s, l)
		for i, v := range [3]float64{r, g, b} {
			if d := v - c[i]; d > 1e-9 || d < -1e-9 {
				t.Errorf("%v → %v,%v,%v → %v", c, h, s, l, [3]float64{r, g, b})
				break
			}
		}
	}
}
