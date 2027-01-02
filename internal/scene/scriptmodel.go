package scene

import (
	"strconv"

	"github.com/dop251/goja"
)

// Mallas hechas por un script: engine.registerAsset da un material, thisScene.createModelData arma triángulos con él
// (posición, normal, uv… de un Float32Array) y thisScene.createLayer({model: datos}) los pone en la escena como una
// capa. Con applyData el script cambia los vértices cuando quiere (barras, medidores que se llenan). Lo usan los paneles
// hechos con scripts: «初音.午雨» dibuja así las cápsulas de sus medidores y de la barra del volumen de la lluvia.
// Antes, registerAsset no existía y el script se paraba entero (ni reloj, ni medidores, ni música).

// registerAsset da el recurso que nombra el script (de momento, materiales para createModelData).
func (sc *scripting) registerAsset(arg goja.Value) goja.Value {
	o := sc.vm.NewObject()
	name := arg.String()
	o.Set("file", name)
	if sc.assetsOf == nil {
		sc.assetsOf = map[*goja.Object]string{}
	}
	sc.assetsOf[o] = name
	return o
}

// createModelData arma las mallas de sus «shapes». Devuelve los datos con applyData para cambiarlos.
func (sc *scripting) createModelData(arg goja.Value) goja.Value {
	desc, ok := arg.(*goja.Object)
	if !ok {
		panic(sc.vm.NewTypeError("createModelData necesita sus datos"))
	}
	md := &modelDef{}
	shapes, _ := desc.Get("shapes").(*goja.Object)
	if shapes != nil {
		for i := range int(shapes.Get("length").ToInteger()) {
			shape, ok := shapes.Get(strconv.Itoa(i)).(*goja.Object)
			if !ok {
				continue
			}
			mat := sc.modelMaterial(shape.Get("material"))
			if mat == nil {
				panic(sc.vm.NewTypeError("createModelData: no se encontró su material"))
			}
			m := &meshDef{material: mat}
			sc.fillMesh(m, shape)
			md.meshes = append(md.meshes, m)
		}
	}
	if len(md.meshes) == 0 {
		panic(sc.vm.NewTypeError("createModelData sin mallas"))
	}
	data := sc.vm.NewObject()
	data.Set("applyData", sc.fn(func(c goja.FunctionCall) goja.Value {
		next, ok := c.Argument(0).(*goja.Object)
		if !ok {
			return goja.Undefined()
		}
		// { vertexBuffer } cambia la primera; { shapes: [...] }, cada una
		if list, ok := next.Get("shapes").(*goja.Object); ok {
			for i := range min(int(list.Get("length").ToInteger()), len(md.meshes)) {
				if s, ok := list.Get(strconv.Itoa(i)).(*goja.Object); ok {
					sc.fillMesh(md.meshes[i], s)
				}
			}
		} else {
			sc.fillMesh(md.meshes[0], next)
		}
		return goja.Undefined()
	}))
	if sc.models == nil {
		sc.models = map[*goja.Object]*modelDef{}
	}
	sc.models[data] = md
	return data
}

// modelMaterial es el material de una malla: lo que dio registerAsset o su ruta.
func (sc *scripting) modelMaterial(v goja.Value) *material {
	name := ""
	if o, ok := v.(*goja.Object); ok {
		name = sc.assetsOf[o]
	}
	if name == "" && v != nil && !goja.IsUndefined(v) && !goja.IsNull(v) {
		name = v.String()
	}
	if name == "" {
		return nil
	}
	var mat struct{ Passes []*material }
	if err := readJSON(sc.r.s.assets, sc.asset(name), "", &mat); err != nil || len(mat.Passes) == 0 {
		return nil
	}
	return mat.Passes[0]
}

// vertexFloats es cuántos números ocupa cada dato de un vértice (IModelData.POSITION…).
var vertexFloats = map[string]int{"position": 3, "normal": 3, "uv": 2, "tangentSigned": 4, "color": 4}

// fillMesh pone en m los vértices de shape (su vertexBuffer, con su vertexFormat; sin él, posición, normal y uv), como
// triángulos sueltos o con sus índices (indexBuffer). Sube m.gen: la gráfica la vuelve a recibir.
func (sc *scripting) fillMesh(m *meshDef, shape *goja.Object) {
	vb := floatsOf(shape.Get("vertexBuffer"))
	if vb == nil {
		return
	}
	format := []string{"position", "normal", "uv"}
	if f, ok := shape.Get("vertexFormat").(*goja.Object); ok {
		format = format[:0]
		for i := range int(f.Get("length").ToInteger()) {
			format = append(format, f.Get(strconv.Itoa(i)).String())
		}
	}
	stride, at := 0, map[string]int{}
	for _, name := range format {
		n, ok := vertexFloats[name]
		if !ok {
			panic(sc.vm.NewTypeError("createModelData: no se conoce el dato de vértice «" + name + "»"))
		}
		at[name] = stride
		stride += n
	}
	if stride == 0 {
		return
	}
	count := len(vb) / stride
	verts := make([]float32, 0, count*8)
	for v := range count {
		b := vb[v*stride:]
		get := func(name string, k int, def float32) float32 {
			if o, ok := at[name]; ok {
				return b[o+k]
			}
			return def
		}
		verts = append(verts, get("position", 0, 0), get("position", 1, 0), get("position", 2, 0),
			get("normal", 0, 0), get("normal", 1, 0), get("normal", 2, 1), get("uv", 0, 0), get("uv", 1, 0))
	}
	var index []uint32
	if ib := floatsOf(shape.Get("indexBuffer")); ib != nil {
		for _, i := range ib {
			if i >= 0 && int(i) < count {
				index = append(index, uint32(i))
			}
		}
	} else {
		index = make([]uint32, count-count%3)
		for i := range index {
			index[i] = uint32(i)
		}
	}
	m.verts, m.index = verts, index
	m.gen++
}

// floatsOf lee un Float32Array (o un arreglo de números, o un Uint16Array de índices) del script.
func floatsOf(v goja.Value) []float32 {
	if v == nil || goja.IsUndefined(v) || goja.IsNull(v) {
		return nil
	}
	switch x := v.Export().(type) {
	case []float32:
		return x
	case []float64:
		out := make([]float32, len(x))
		for i, f := range x {
			out[i] = float32(f)
		}
		return out
	case []uint16:
		out := make([]float32, len(x))
		for i, f := range x {
			out[i] = float32(f)
		}
		return out
	case []uint32:
		out := make([]float32, len(x))
		for i, f := range x {
			out[i] = float32(f)
		}
		return out
	case []any:
		out := make([]float32, len(x))
		for i, f := range x {
			switch n := f.(type) {
			case int64:
				out[i] = float32(n)
			case float64:
				out[i] = float32(n)
			}
		}
		return out
	}
	return nil
}

// createModelLayer pone en la escena una capa con las mallas de un script (encima de las demás, como createLayer).
func (sc *scripting) createModelLayer(desc *goja.Object, md *modelDef) goja.Value {
	s := sc.r.s
	sc.nextID++
	obj := s.parseLayer(nil, "model")
	obj.id = int(1_000_000 + sc.nextID)
	obj.size = [2]float64{1, 1}
	obj.model, obj.flat = md, true
	s.objects = append(s.objects, obj)
	s.byID[obj.id] = obj
	l := sc.layer(obj)
	if lo, ok := l.(*goja.Object); ok {
		for _, p := range []string{"origin", "scale", "angles", "alpha", "visible"} {
			if v := desc.Get(p); v != nil && !goja.IsUndefined(v) {
				lo.Set(p, v)
			}
		}
	}
	return l
}

// mul4 multiplica dos matrices 4×4 (por columnas, como las de GL): a·b.
func mul4(a, b [16]float32) [16]float32 {
	var m [16]float32
	for c := range 4 {
		for r := range 4 {
			var v float32
			for k := range 4 {
				v += a[k*4+r] * b[c*4+k]
			}
			m[c*4+r] = v
		}
	}
	return m
}
