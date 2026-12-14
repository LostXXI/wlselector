// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/dop251/goja"
)

// El localStorage de los scripts se guarda en JSON. Los Vec2 y Vec3 (posiciones de capas arrastradas) van marcados
// para volver como vectores: {"$vec3": [x, y, z]}.

func (sc *scripting) loadStorage() map[string]goja.Value {
	store := map[string]goja.Value{}
	if sc.r.s.Storage == "" {
		return store
	}
	b, err := os.ReadFile(sc.r.s.Storage)
	if err != nil {
		return store
	}
	var raw map[string]any
	if json.Unmarshal(b, &raw) != nil {
		return store
	}
	for k, v := range raw {
		store[k] = sc.fromStored(v)
	}
	return store
}

func (sc *scripting) fromStored(v any) goja.Value {
	m, _ := v.(map[string]any)
	if len(m) != 1 {
		return sc.vm.ToValue(v)
	}
	for name, c := range map[string]goja.Value{"$vec2": sc.vec2, "$vec3": sc.vec3} {
		if xs, ok := m[name].([]any); ok {
			f := make([]float64, len(xs))
			for i, x := range xs {
				f[i], _ = x.(float64)
			}
			return sc.newVec(c, f...)
		}
	}
	return sc.vm.ToValue(v)
}

func (sc *scripting) toStored(v goja.Value) any {
	if o, ok := v.(*goja.Object); ok {
		if name, n := sc.vecType(o); n > 0 {
			xs := make([]float64, n)
			for i, k := range []string{"x", "y", "z"}[:n] {
				xs[i] = o.Get(k).ToFloat()
			}
			return map[string]any{name: xs}
		}
	}
	if v == nil || goja.IsUndefined(v) {
		return nil
	}
	return v.Export()
}

// vecType dice si o es un Vec3 o un Vec2 de los scripts: con qué nombre se guarda y cuántas componentes tiene (0: no lo es).
func (sc *scripting) vecType(o *goja.Object) (string, int) {
	for _, t := range []struct {
		class goja.Value
		name  string
		n     int
	}{{sc.vec3, "$vec3", 3}, {sc.vec2, "$vec2", 2}} {
		if c, ok := t.class.(*goja.Object); ok && sc.vm.InstanceOf(o, c) {
			return t.name, t.n
		}
	}
	return "", 0
}

// saveStorage escribe el localStorage si cambió (como mucho una vez por segundo, salvo now).
func (sc *scripting) saveStorage(now bool) {
	if !sc.storeDirty || sc.r.s.Storage == "" || !now && time.Since(sc.storedAt) < time.Second {
		return
	}
	sc.storeDirty, sc.storedAt = false, time.Now()
	out := map[string]json.RawMessage{}
	for k, v := range sc.storage {
		if b, err := json.Marshal(sc.toStored(v)); err == nil { // lo que no es JSON (funciones…) no se guarda
			out[k] = b
		}
	}
	b, err := json.MarshalIndent(out, "", "  ")
	if err != nil {
		return
	}
	file := sc.r.s.Storage
	os.MkdirAll(filepath.Dir(file), 0o755)
	tmp := file + ".tmp"
	if os.WriteFile(tmp, b, 0o644) == nil {
		os.Rename(tmp, file)
	}
}
