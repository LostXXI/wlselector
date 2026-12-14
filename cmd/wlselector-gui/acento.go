// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"fmt"
	"image"
	_ "image/jpeg" // las miniaturas son JPEG
	_ "image/png"
	"math"
	"os"
	"sync"
)

// El color de acento de la ventana sale del fondo de pantalla actual (de su miniatura), como un tema que lo acompaña.

var accents sync.Map // ruta de la miniatura → color (las miniaturas no cambian sin cambiar de versión)

// accentOf es el color de acento para una imagen: el tono vivo que más abunda, aclarado para que se lea sobre el fondo
// oscuro de la ventana. "" si no se puede leer o casi no tiene color (blanco y negro): entonces va el de siempre.
func accentOf(path string) string {
	if path == "" {
		return ""
	}
	if c, ok := accents.Load(path); ok {
		return c.(string)
	}
	c := ""
	if f, err := os.Open(path); err == nil {
		if img, _, err := image.Decode(f); err == nil {
			c = vividTone(img)
		}
		f.Close()
	}
	accents.Store(path, c)
	return c
}

// vividTone reparte los puntos de la imagen por tono (24 grupos), pesando más los vivos y luminosos, y devuelve el
// color medio del grupo más fuerte junto con sus dos vecinos, ya aclarado.
func vividTone(img image.Image) string {
	const groups = 24
	var weight [groups]float64
	var sum [groups][3]float64
	b := img.Bounds()
	step := max(1, max(b.Dx(), b.Dy())/96)
	samples := 0
	for y := b.Min.Y; y < b.Max.Y; y += step {
		for x := b.Min.X; x < b.Max.X; x += step {
			r16, g16, b16, _ := img.At(x, y).RGBA()
			r, g, bl := float64(r16)/65535, float64(g16)/65535, float64(b16)/65535
			h, s, v := toHSV(r, g, bl)
			samples++
			w := s * s * v
			if w < 0.03 {
				continue
			}
			k := int(h*groups) % groups
			weight[k] += w
			sum[k][0] += r * w
			sum[k][1] += g * w
			sum[k][2] += bl * w
		}
	}
	best, bestWeight := -1, 0.0
	for k := range groups {
		around := weight[(k+groups-1)%groups] + weight[k] + weight[(k+1)%groups]
		if around > bestWeight {
			best, bestWeight = k, around
		}
	}
	// Casi sin color: menos del 2 % de la imagen con un tono vivo.
	if best < 0 || bestWeight < 0.02*float64(samples) {
		return ""
	}
	var mix [3]float64
	for _, k := range [3]int{(best + groups - 1) % groups, best, (best + 1) % groups} {
		for i := range mix {
			mix[i] += sum[k][i] / bestWeight
		}
	}
	r, g, bl := mix[0], mix[1], mix[2]
	h, s, l := toHSL(r, g, bl)
	s = min(max(s, 0.45), 0.85)
	l = min(max(l, 0.66), 0.76) // con texto oscuro encima y sobre fondo oscuro, contraste de sobra (ISO 9241-303)
	r, g, bl = fromHSL(h, s, l)
	return fmt.Sprintf("#%02x%02x%02x", int(math.Round(r*255)), int(math.Round(g*255)), int(math.Round(bl*255)))
}

// toHSV pasa de RGB (0…1) a tono (0…1), saturación y valor.
func toHSV(r, g, b float64) (h, s, v float64) {
	hi, lo := max(r, g, b), min(r, g, b)
	if hi > 0 {
		s = (hi - lo) / hi
	}
	return hue(r, g, b, hi, lo), s, hi
}

// toHSL pasa de RGB (0…1) a tono (0…1), saturación y luminosidad.
func toHSL(r, g, b float64) (h, s, l float64) {
	hi, lo := max(r, g, b), min(r, g, b)
	l = (hi + lo) / 2
	if d := hi - lo; d > 0 {
		s = d / (1 - math.Abs(2*l-1))
	}
	return hue(r, g, b, hi, lo), s, l
}

func hue(r, g, b, hi, lo float64) float64 {
	d := hi - lo
	var h float64
	switch {
	case d == 0:
		return 0
	case hi == r:
		h = math.Mod((g-b)/d, 6)
	case hi == g:
		h = (b-r)/d + 2
	default:
		h = (r-g)/d + 4
	}
	h /= 6
	if h < 0 {
		h++
	}
	return h
}

// fromHSL pasa de tono (0…1), saturación y luminosidad a RGB (0…1).
func fromHSL(h, s, l float64) (r, g, b float64) {
	c := (1 - math.Abs(2*l-1)) * s
	x := c * (1 - math.Abs(math.Mod(h*6, 2)-1))
	m := l - c/2
	switch int(h*6) % 6 {
	case 0:
		r, g, b = c, x, 0
	case 1:
		r, g, b = x, c, 0
	case 2:
		r, g, b = 0, c, x
	case 3:
		r, g, b = 0, x, c
	case 4:
		r, g, b = x, 0, c
	default:
		r, g, b = c, 0, x
	}
	return r + m, g + m, b + m
}
