// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"bytes"
	"encoding/binary"
	"image/png"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/LostXXI/wlselector/internal/sys"
)

// rawTex es un .tex RGBA8888 sin comprimir, de una imagen de w×h con todos los píxeles de ese color.
func rawTex(w, h int, c [4]byte) []byte {
	var b bytes.Buffer
	i32 := func(v int) { binary.Write(&b, binary.LittleEndian, int32(v)) }
	b.WriteString("TEXV0005\x00TEXI0001\x00")
	for _, v := range []int{0, 0, w, h, w, h, 0} { // formato 0 = RGBA8888
		i32(v)
	}
	b.WriteString("TEXB0002\x00")
	i32(1) // imágenes
	i32(1) // mipmaps de la imagen
	i32(w)
	i32(h)
	i32(0) // sin LZ4
	i32(w * h * 4)
	i32(w * h * 4)
	for range w * h {
		b.Write(c[:])
	}
	return b.Bytes()
}

func TestPrefetch(t *testing.T) {
	dir := t.TempDir()
	os.MkdirAll(filepath.Join(dir, "materials"), 0o755)
	os.WriteFile(filepath.Join(dir, "materials", "a.tex"), rawTex(4, 2, [4]byte{1, 2, 3, 255}), 0o644)
	os.WriteFile(filepath.Join(dir, "materials", "b.tex"), rawTex(2, 2, [4]byte{9, 8, 7, 6}), 0o644)
	s := &Scene{assets: &assets{dir: dir}, objects: []*object{{textureName: "a"}, {textureName: "b"}, {textureName: "a"},
		{textureName: "no-existe"}}}
	r := &renderer{s: s}
	r.startPrefetch()
	if n := len(r.prefetch.items); n != 3 {
		t.Fatal("cada textura, una vez:", n)
	}
	a := r.prefetch.take("|a")
	if a == nil || a.w != 4 || a.h != 2 || a.ch != 4 || !bytes.Equal(a.pix[:4], []byte{1, 2, 3, 255}) {
		t.Fatal("a:", a)
	}
	if r.prefetch.take("|a") != nil {
		t.Fatal("se usa una vez (la segunda, ya está subida)")
	}
	if b := r.prefetch.take("|b"); b == nil || !bytes.Equal(b.pix[4:8], []byte{9, 8, 7, 6}) {
		t.Fatal("b:", b)
	}
	if r.prefetch.take("|no-existe") != nil || r.prefetch.take("|otra") != nil {
		t.Fatal("lo que no se pudo leer (o no se pidió) se lee como siempre")
	}
	if r.prefetch.used != 0 {
		t.Fatal("lo usado se descuenta de la memoria de la espera:", r.prefetch.used)
	}

	// Sin sitio en la memoria de la espera: no se descomprime antes (se lee al usarla).
	old := prefetchBudget
	prefetchBudget = 8
	defer func() { prefetchBudget = old }()
	r.startPrefetch()
	if r.prefetch.take("|a") != nil {
		t.Fatal("no cabía: no se descomprime antes")
	}
}

// La escena en vivo guarda lo que dibuja (para ponerlo debajo la próxima vez, sin esperar a dibujarla antes).
func TestLiveSavesStill(t *testing.T) {
	s := fakeScene(t, lluvia, `{}`)
	defer s.Close()
	l, err := s.NewLive(320, 180, 30)
	if err != nil {
		t.Skip("sin OpenGL:", err)
	}
	defer l.Close()
	out := filepath.Join(t.TempDir(), "cache", "frame-x.png")
	pix := make([]byte, 320*180*4)
	l.Draw(3, pix)
	l.saveStill(out)
	for i := 0; i < 100 && !sys.NotEmpty(out); i++ {
		time.Sleep(20 * time.Millisecond)
	}
	f, err := os.Open(out)
	if err != nil {
		t.Fatal("no guardó la imagen:", err)
	}
	defer f.Close()
	img, err := png.Decode(f)
	if err != nil || img.Bounds().Dx() != 320 || img.Bounds().Dy() != 180 {
		t.Fatal(err, img.Bounds())
	}
	red := 0
	for y := range 90 {
		for x := range 320 {
			if r, g, _, _ := img.At(x, y).RGBA(); r>>8 > 60 && g>>8 < 20 {
				red++
			}
		}
	}
	if red < 50 {
		t.Fatal("la imagen guardada no es la escena (no se ve la lluvia roja):", red)
	}
	if sys.Exists(out + ".tmp") {
		t.Fatal("dejó el archivo a medias")
	}
}
