// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"bytes"
	"testing"
)

// La lectura sin esperar (dos búferes de píxeles) entrega en cada fotograma exactamente el anterior leído esperando, y
// el primero tal cual. Sin gráfica (contenedores), se salta.
func TestYUVAsyncRead(t *testing.T) {
	if err := loadOnce(); err != nil {
		t.Skip(err)
	}
	c, err := newContext()
	if err != nil {
		t.Skip(err)
	}
	defer c.close()
	if gl.MapBufferRange == nil {
		t.Skip("el controlador no tiene glMapBufferRange")
	}
	const w, h = 66, 38 // la mitad, impar: filas que no son múltiplo de 4
	src, err := newTarget(w, h)
	if err != nil {
		t.Fatal(err)
	}
	defer src.free()
	async, err := newYUV(w, h)
	if err != nil {
		t.Fatal(err)
	}
	defer async.free()
	sync, err := newYUV(w, h)
	if err != nil {
		t.Fatal(err)
	}
	defer sync.free()
	if async.pbo[0] == 0 {
		t.Fatal("no se crearon los búferes de píxeles")
	}
	gl.DeleteBuffers(2, &sync.pbo[0])
	sync.pbo = [2]uint32{}

	colors := [][3]float32{{1, 0, 0}, {0, 1, 0}, {0, 0, 1}, {1, 1, 0}, {0.2, 0.4, 0.6}}
	size := FifoFrameSize(w, h)
	var want [][]byte
	for i, col := range colors {
		src.bind()
		gl.ClearColor(col[0], col[1], col[2], 1)
		gl.Clear(glColorBufferBit)
		got, exact := make([]byte, size), make([]byte, size)
		async.convert(src, got)
		sync.convert(src, exact)
		want = append(want, exact)
		prev := want[max(0, i-1)]
		if !bytes.Equal(got, prev) {
			t.Fatalf("fotograma %d: no es el anterior leído esperando (Y %d, quería %d)", i, got[0], prev[0])
		}
		if i > 0 && bytes.Equal(got, exact) {
			t.Fatalf("fotograma %d: los colores de prueba deberían distinguirse", i)
		}
	}
}
