// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"encoding/json"
	"testing"

	"github.com/dop251/goja"
)

// Sin dibujar en vivo, Date.now() va con la escena: un script que espera un segundo de reloj (las palabras de
// «Pixels») cambia al dibujar el segundo 6 aunque el fotograma se dibuje al instante.
func TestSceneClock(t *testing.T) {
	sc := &scripting{vm: goja.New()}
	sc.sceneClock()
	if _, err := sc.vm.RunString(`var start = Date.now();
		function waited() { return Date.now() - start >= 1000; }`); err != nil {
		t.Fatal(err)
	}
	waited := func() bool {
		v, err := sc.vm.RunString("waited()")
		if err != nil {
			t.Fatal(err)
		}
		return v.ToBoolean()
	}
	if waited() {
		t.Fatal("en el segundo 0 aún no pasó un segundo")
	}
	sc.last = 6
	if !waited() {
		t.Fatal("en el segundo 6 de la escena ya pasó un segundo")
	}
	if v, _ := sc.vm.RunString("typeof new Date().getTime()"); v.String() != "number" {
		t.Fatal("new Date() sigue funcionando")
	}
}

// Una escena sin proyección ortogonal (3D, cámara en perspectiva) no se pone en vivo: dibujada plana no se parece.
func TestPerspectiveNotDrawable(t *testing.T) {
	s := &Scene{unsupportedSet: map[string]bool{}}
	s.readCamera(&sceneGeneral{})
	if !s.Perspective || s.Drawable() != ErrPerspective {
		t.Fatal("sin «orthogonalprojection» es 3D")
	}
	s = &Scene{unsupportedSet: map[string]bool{}}
	g := &sceneGeneral{}
	if err := json.Unmarshal([]byte(`{"orthogonalprojection":{"width":1920,"height":1080}}`), g); err != nil {
		t.Fatal(err)
	}
	s.readCamera(g)
	if s.Perspective || s.Drawable() != nil {
		t.Fatal("con proyección ortogonal se dibuja")
	}
}
