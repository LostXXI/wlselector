// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"slices"
	"testing"

	"github.com/dop251/goja"
)

// Las mallas de un script: un Float32Array con posición, normal y uv (o solo posición y uv) pasa a nuestros vértices
// (8 números cada uno) en triángulos sueltos; cambiarla sube gen, para que la gráfica la vuelva a recibir.
func TestScriptMesh(t *testing.T) {
	sc := &scripting{vm: goja.New()}
	shape := func(js string) *goja.Object {
		v, err := sc.vm.RunString(js)
		if err != nil {
			t.Fatal(err)
		}
		return v.(*goja.Object)
	}
	m := &meshDef{}
	sc.fillMesh(m, shape(`({vertexBuffer: new Float32Array([0,0,0, 0,0,1, .5,.5,  10,0,0, 0,0,1, .5,.5,  0,10,0, 0,0,1, .5,.5])})`))
	if len(m.verts) != 24 || !slices.Equal(m.index, []uint32{0, 1, 2}) || m.gen != 1 || m.verts[8] != 10 {
		t.Fatalf("un triángulo: %v %v gen %d", m.verts, m.index, m.gen)
	}
	sc.fillMesh(m, shape(`({vertexBuffer: [1,2,3, .25,.75, 4,5,6, 0,1, 7,8,9, 1,0, 9,9,9, 0,0], vertexFormat: ['position', 'uv']})`))
	if len(m.verts) != 32 || len(m.index) != 3 || m.gen != 2 {
		t.Fatalf("sin normales (el cuarto vértice no hace triángulo): %d %v", len(m.verts), m.index)
	}
	if got := m.verts[:8]; !slices.Equal(got, []float32{1, 2, 3, 0, 0, 1, .25, .75}) {
		t.Fatal("la normal que falta mira a la pantalla:", got)
	}
	defer func() {
		if recover() == nil {
			t.Fatal("un dato de vértice desconocido es un error del script")
		}
	}()
	sc.fillMesh(m, shape(`({vertexBuffer: [1], vertexFormat: ['bones']})`))
}

// Un script que agranda el texto y su ancho máximo (limitwidth, maxwidth) lo vuelve a medir: la fecha de «初音.午雨»
// salía cortada («SAT…») con el ancho de antes.
func TestTextLimits(t *testing.T) {
	td := &textDef{widthLimit: 320, limitWidth: true, measured: "SAT 02 JAN"}
	td.applyLimits()
	if td.maxWidth != 320 || td.measured == "SAT 02 JAN" {
		t.Fatal("con límite: 320 y se vuelve a medir")
	}
	td.limitWidth = false
	td.applyLimits()
	if td.maxWidth != 0 {
		t.Fatal("sin limitwidth no hay límite")
	}
	td.limitRows, td.rowsLimit = true, 1
	td.applyLimits()
	if td.maxRows != 1 {
		t.Fatal("una fila")
	}
}

func TestMul4(t *testing.T) {
	a := mat4(affine{2, 0, 10, 0, 3, 20})
	b := mat4(affine{1, 0, 5, 0, 1, 7})
	if got, want := mul4(a, b), mat4(affine{2, 0, 10, 0, 3, 20}.mul(affine{1, 0, 5, 0, 1, 7})); got != want {
		t.Fatal(got, want)
	}
}
