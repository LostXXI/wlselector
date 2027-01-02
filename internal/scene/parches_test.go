// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"strings"
	"testing"

	"github.com/dop251/goja"
)

// El ajuste se aplica solo al script que es suyo y si están todos sus trozos; si el autor cambió el script, la escena
// queda como la hizo él.
func TestScenePatch(t *testing.T) {
	p := scenePatches[0]
	var src strings.Builder
	src.WriteString(p.match + "\n")
	for _, e := range p.edits {
		src.WriteString(e[0] + "\n")
	}
	d := &scriptDef{src: src.String()}
	other := &scriptDef{src: "export function update(){return 1;}"}
	got, def := findPatch([]*scriptDef{other, d})
	if got != p || def != d {
		t.Fatal("el script del panel lleva su ajuste")
	}
	sc := &scripting{vm: goja.New(), patch: got, patchedDef: def}
	out := sc.patched(d)
	for _, e := range p.edits {
		if e[0] != "" && strings.Contains(out, e[0]) && !strings.Contains(e[1], e[0]) {
			t.Fatalf("falta cambiar %.40q", e[0])
		}
	}
	if sc.patched(other) != other.src {
		t.Fatal("los demás scripts no se tocan")
	}
	d.src = strings.Replace(d.src, p.edits[1][0], "otra cosa", 1)
	if got, _ := findPatch([]*scriptDef{d}); got != nil {
		t.Fatal("con el script cambiado, sin ajuste")
	}
	o := sc.vm.NewObject()
	sc.patchProperties(o)
	if v := o.Get("hud_cpu"); v == nil || v.String() != "--" {
		t.Fatal("sin medir aún, «--»:", v)
	}
	if b, ok := o.Get("hud_toggle").(*goja.Object); !ok || !b.Get("isbound").ToBoolean() {
		t.Fatal("los botones de música tienen su atajo puesto")
	}
}
