// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

// Imagen de reserva por la tubería: cuando la escena no se puede dibujar (faltan los archivos de Wallpaper Engine,
// la escena está rota, la gráfica no deja…), mpv recibe su vista previa quieta en vez de quedarse esperando y dejar
// el fondo en negro. Sin gráfica: se escala y se pasa a YUV en el procesador, una sola vez.

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	_ "image/gif" // las vistas previas de las escenas son JPG, PNG o GIF (de un GIF, su primer fotograma)
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/LostXXI/wlselector/internal/jsonv"
)

// PreviewOf es la vista previa de la escena de esa carpeta (la que dice su project.json, o preview.*). "" si no hay.
func PreviewOf(dir string) string {
	var names []string
	if b, err := os.ReadFile(filepath.Join(dir, "project.json")); err == nil {
		if v, ok := jsonv.Parse(bytes.TrimPrefix(b, []byte("\ufeff"))); ok {
			if p := v.Get("preview").StrOr(""); p != "" && !strings.Contains(p, "..") {
				names = append(names, p)
			}
		}
	}
	names = append(names, "preview.jpg", "preview.png", "preview.gif", "preview.jpeg")
	for _, n := range names {
		if p := filepath.Join(dir, n); fileOK(p) {
			return p
		}
	}
	return ""
}

func fileOK(p string) bool {
	st, err := os.Stat(p)
	return err == nil && st.Mode().IsRegular() && st.Size() > 0
}

// StillFrame es la imagen img (cubriendo w×h, recortada al centro, como los fondos) en YUV 4:2:0 de rango limitado,
// con la misma matriz que la escena en vivo.
func StillFrame(img image.Image, w, h int) []byte {
	out := make([]byte, FifoFrameSize(w, h))
	kr, kb := 0.299, 0.114
	if w >= 1280 || h > 576 {
		kr, kb = 0.2126, 0.0722
	}
	kg := 1 - kr - kb
	b := img.Bounds()
	sw, sh := float64(b.Dx()), float64(b.Dy())
	scale := max(float64(w)/sw, float64(h)/sh)
	ox, oy := (sw-float64(w)/scale)/2, (sh-float64(h)/scale)/2
	// Un píxel de la imagen (bilineal) en el punto (x, y) de la pantalla, en 0..1.
	at := func(x, y float64) (r, g, bl float64) {
		fx := ox + (x+0.5)/scale - 0.5
		fy := oy + (y+0.5)/scale - 0.5
		x0, y0 := int(fx), int(fy)
		tx, ty := fx-float64(x0), fy-float64(y0)
		var c [4][3]float64
		for i, d := range [4][2]int{{0, 0}, {1, 0}, {0, 1}, {1, 1}} {
			px := min(max(x0+d[0], 0), b.Dx()-1) + b.Min.X
			py := min(max(y0+d[1], 0), b.Dy()-1) + b.Min.Y
			cr, cg, cb, _ := img.At(px, py).RGBA()
			c[i] = [3]float64{float64(cr) / 0xffff, float64(cg) / 0xffff, float64(cb) / 0xffff}
		}
		mix := func(k int) float64 {
			top := c[0][k]*(1-tx) + c[1][k]*tx
			bot := c[2][k]*(1-tx) + c[3][k]*tx
			return top*(1-ty) + bot*ty
		}
		return mix(0), mix(1), mix(2)
	}
	byteOf := func(v float64) byte { return byte(min(max(v, 0), 255) + 0.5) }
	cw, ch := w/2, h/2
	u, v := out[w*h:], out[w*h+cw*ch:]
	for cy := range ch {
		for cx := range cw {
			var sr, sg, sb float64
			for dy := range 2 {
				for dx := range 2 {
					x, y := cx*2+dx, cy*2+dy
					r, g, bl := at(float64(x), float64(y))
					out[y*w+x] = byteOf(16 + 219*(kr*r+kg*g+kb*bl))
					sr, sg, sb = sr+r, sg+g, sb+bl
				}
			}
			r, g, bl := sr/4, sg/4, sb/4
			y := kr*r + kg*g + kb*bl
			u[cy*cw+cx] = byteOf(128 + 224*(bl-y)/(2*(1-kb)))
			v[cy*cw+cx] = byteOf(128 + 224*(r-y)/(2*(1-kr)))
		}
	}
	return out
}

// RunStillFifo pone la imagen img quieta en la tubería path mientras alguien la lea (un fotograma por segundo: mpv
// la sigue mostrando y nota en seguida si se cierra). Como RunFifo: espera a otro lector si se cierra y vuelve si la
// tubería desaparece, si nadie la lee en idle o al cerrarse stop.
func RunStillFifo(path, img string, w, h int, idle time.Duration, stop <-chan struct{}) error {
	f, err := os.Open(img)
	if err != nil {
		return err
	}
	pic, _, err := image.Decode(f)
	f.Close()
	if err != nil {
		return fmt.Errorf("no se pudo leer %s: %w", img, err)
	}
	w, h = max(2, w&^1), max(2, h&^1)
	header := fmt.Appendf(nil, "YUV4MPEG2 W%d H%d F1:1 Ip A1:1 C420jpeg XYSCSS=420JPEG\n", w, h)
	buf := append([]byte("FRAME\n"), StillFrame(pic, w, h)...)
	for {
		f, err := waitReader(path, idle, stop)
		if f == nil {
			return err
		}
		_, err = f.Write(header)
		for err == nil {
			if _, err = f.Write(buf); err != nil {
				break
			}
			select {
			case <-stop:
				f.Close()
				return nil
			case <-time.After(time.Second):
			}
		}
		f.Close()
		if !errors.Is(err, syscall.EPIPE) {
			return err
		}
	}
}
