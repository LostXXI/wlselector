// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package wepkg

import (
	"image"
	"image/color"
	"image/draw"
	"testing"
)

// toNRGBA da lo mismo que pasar la imagen a NRGBA con image/draw (como antes), más rápido.
func TestToNRGBA(t *testing.T) {
	r := image.Rect(0, 0, 37, 23)
	fill := func(set func(x, y int)) {
		for y := range r.Dy() {
			for x := range r.Dx() {
				set(x, y)
			}
		}
	}
	nrgba := image.NewNRGBA(r)
	fill(func(x, y int) {
		nrgba.SetNRGBA(x, y, color.NRGBA{uint8(x * 7), uint8(y * 11), uint8(x + y), uint8(x * y)})
	})
	opaque := image.NewRGBA(r)
	fill(func(x, y int) { opaque.SetRGBA(x, y, color.RGBA{uint8(x * 7), uint8(y * 11), uint8(x ^ y), 255}) })
	translucent := image.NewRGBA(r)
	fill(func(x, y int) { translucent.SetRGBA(x, y, color.RGBA{uint8(x), uint8(y), 0, uint8(max(x, y) * 5)}) })
	gray := image.NewGray(r)
	fill(func(x, y int) { gray.SetGray(x, y, color.Gray{uint8(x * y)}) })
	pal := image.NewPaletted(r, color.Palette{color.NRGBA{255, 0, 0, 255}, color.NRGBA{0, 0, 255, 128}, color.NRGBA{}})
	fill(func(x, y int) { pal.SetColorIndex(x, y, uint8((x+y)%3)) })
	ycc := image.NewYCbCr(r, image.YCbCrSubsampleRatio420)
	for i := range ycc.Y {
		ycc.Y[i] = uint8(i * 3)
	}
	for i := range ycc.Cb {
		ycc.Cb[i], ycc.Cr[i] = uint8(i*5), uint8(255-i*2)
	}
	cases := map[string]image.Image{"nrgba": nrgba, "rgba opaca": opaque, "rgba translúcida": translucent, "gris": gray,
		"paleta": pal, "jpg": ycc, "recortada": nrgba.SubImage(image.Rect(3, 4, 30, 20))}
	for name, img := range cases {
		b := img.Bounds()
		want := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
		draw.Draw(want, want.Bounds(), img, b.Min, draw.Src)
		got := toNRGBA(img)
		if len(got) != len(want.Pix) {
			t.Fatalf("%s: %d bytes, quiero %d", name, len(got), len(want.Pix))
		}
		for i := range got {
			if d := int(got[i]) - int(want.Pix[i]); d > 1 || d < -1 { // (el JPG puede redondear distinto en 1)
				t.Fatalf("%s: byte %d = %d, quiero %d", name, i, got[i], want.Pix[i])
			}
		}
	}
}
