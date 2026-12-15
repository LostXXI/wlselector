// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"math"
	"path"
	"strings"
)

// Recorte de los efectos: cada efecto se dibuja sobre el búfer entero de su capa, y en muchas escenas ese búfer es casi
// todo transparente (un personaje recortado) o se sale de la pantalla (capas más grandes que ella). Los efectos que solo
// retocan cada píxel o lo mueven poco no cambian nada allí, así que se dibujan solo en la zona que importa: donde la
// capa tiene imagen y se ve, más lo que puedan mover la imagen sus efectos.

// reachFunc dice cuánto puede mover la imagen un efecto (en coordenadas de textura del búfer de la capa, por eje), con
// sus valores de ahora (at da el de una variable del shader; combos, los del programa) y el tamaño del búfer. ok =
// false si con esos combos ya no es de los que se pueden recortar.
type reachFunc func(at func(name string) float64, combos map[string]int, w, h int) (dx, dy float64, ok bool)

// localEffects son los efectos de Wallpaper Engine que se pueden recortar, con lo que mueven la imagen según sus
// shaders. Ninguno da opacidad a lo que era transparente.
var localEffects = map[string]reachFunc{
	"opacity": func(func(string) float64, map[string]int, int, int) (float64, float64, bool) { return 0, 0, true },
	"pulse":   func(func(string) float64, map[string]int, int, int) (float64, float64, bool) { return 0, 0, true },
	// shake.frag: offset · g_Amp² · flowMask, con |offset| ≤ 1 (más la respuesta al sonido) y |flowMask| ≤ 1,004
	"shake": func(at func(string) float64, combos map[string]int, _, _ int) (float64, float64, bool) {
		k := 1.0
		if combos["AUDIOPROCESSING"] != 0 {
			k += math.Abs(at("g_AudioMultiply"))
		}
		d := k * square(at("g_Amp")) * 1.004
		return d, d, true
	},
	// waterwaves.frag: val · dirección · g_Strength², con |val| ≤ 1 y una dirección de largo 1
	"waterwaves": func(at func(string) float64, _ map[string]int, _, _ int) (float64, float64, bool) {
		d := square(at("g_Strength"))
		return d, d, true
	},
	// foliagesway (MODE 0; el 1 mueve los vértices): zw · 4·g_Strength²·0,005, con zw = (1/a, a) girado y
	// a = ancho/alto · g_Ratio
	"foliagesway": func(at func(string) float64, combos map[string]int, w, h int) (float64, float64, bool) {
		a := float64(w) / float64(h) * at("g_Ratio")
		if combos["MODE"] != 0 || a == 0 {
			return 0, 0, false
		}
		d := math.Hypot(1/a, a) * 4 * square(at("g_Strength")) * 0.005
		return d, d, true
	},
	// waterflow.frag: flowMask · g_FlowAmp · 0,1 · (ciclo − 0,5), con |flowMask| ≤ 1,004
	"waterflow": func(at func(string) float64, _ map[string]int, _, _ int) (float64, float64, bool) {
		d := 1.004 * math.Abs(at("g_FlowAmp")) * 0.05
		return d, d, true
	},
}

func square(x float64) float64 { return x * x }

// box es un rectángulo en coordenadas de textura (u0, v0, u1, v1; v = 0 arriba). Vacío si u0 ≥ u1 o v0 ≥ v1.
type box [4]float64

var wholeBox = box{0, 0, 1, 1}

func (b box) grow(dx, dy float64) box { return box{b[0] - dx, b[1] - dy, b[2] + dx, b[3] + dy} }

func (b box) cut(c box) box {
	return box{max(b[0], c[0]), max(b[1], c[1]), min(b[2], c[2]), min(b[3], c[3])}
}

// clipFor da el rectángulo del búfer de la capa (en píxeles: x, y, ancho, alto) fuera del cual los efectos que van
// antes de o.effects[upTo] no cambian nada de lo que se ve, u ok = false si la capa no se puede recortar.
func (r *renderer) clipFor(o *object, full affine, w, h int) (rect [4]int32, upTo int, ok bool) {
	if o.shape || o.blend != 0 || (o.kind != "image" && o.kind != "solid") || strings.HasPrefix(o.textureName, "_rt_") ||
		r.wantsFrameBuffer(o) {
		// las de modo de mezcla: «oscurecer» y «aclarar» usan el color de lo transparente; las que leen la escena copian
		// la pantalla mientras se dibuja su búfer
		return rect, 0, false
	}
	content, ok := r.contentBox(o)
	if !ok {
		return rect, 0, false
	}
	upTo = len(o.effects)
	var dx, dy float64
	for i, e := range o.effects {
		if r.broken[e.file] || !e.on() {
			continue
		}
		ex, ey, local := r.effectReach(e, w, h)
		if !local {
			upTo = i
			break
		}
		dx, dy = dx+ex, dy+ey
	}
	if upTo == 0 {
		return rect, 0, false
	}
	// lo que se ve solo cuenta si todos los efectos se recortan (uno que no, puede leer de cualquier parte) y la capa se
	// pone tal cual (una marioneta deforma su imagen)
	shown := wholeBox
	if upTo == len(o.effects) && o.puppet == nil {
		shown = visibleBox(full)
	}
	// margen: el suavizado al leer la imagen (2 píxeles de ella) y al ponerla en pantalla (3 del búfer)
	tw, th := r.imageSize(o)
	mx, my := dx+3/float64(w)+2/tw, dy+3/float64(h)+2/th
	b := content.grow(mx, my).cut(shown.grow(mx, my)).cut(wholeBox)
	x0, y0 := int32(math.Floor(b[0]*float64(w))), int32(math.Floor(b[1]*float64(h)))
	x1, y1 := int32(math.Ceil(b[2]*float64(w))), int32(math.Ceil(b[3]*float64(h)))
	if x0 <= 0 && y0 <= 0 && x1 >= int32(w) && y1 >= int32(h) {
		return rect, 0, false // no se ahorra nada
	}
	return [4]int32{x0, y0, max(x1-x0, 0), max(y1-y0, 0)}, upTo, true
}

// contentBox es la parte del búfer de la capa donde su imagen no es transparente (toda si no se sabe). ok = false si
// la capa no se puede recortar (su imagen falta).
func (r *renderer) contentBox(o *object) (box, bool) {
	if o.kind == "solid" {
		return wholeBox, true
	}
	t := r.texture(o.textureName, "")
	if t == nil {
		return box{}, false
	}
	if !t.boxed {
		return wholeBox, true
	}
	return t.box, true
}

// imageSize es el tamaño de la imagen de la capa en píxeles (el del búfer si no tiene).
func (r *renderer) imageSize(o *object) (float64, float64) {
	if o.kind == "image" {
		if t := r.texture(o.textureName, ""); t != nil && t.res[2] > 0 && t.res[3] > 0 {
			return float64(t.res[2]), float64(t.res[3])
		}
	}
	return 1e9, 1e9
}

// visibleBox es la parte del búfer de una capa que acaba en pantalla (dentro del búfer): full lleva el rectángulo
// unidad de la capa (con v = 0 arriba) a la pantalla (−1…1).
func visibleBox(full affine) box {
	inv, ok := full.inverse()
	if !ok {
		return wholeBox
	}
	b := box{math.Inf(1), math.Inf(1), math.Inf(-1), math.Inf(-1)}
	for _, c := range [4][2]float64{{-1, -1}, {1, -1}, {-1, 1}, {1, 1}} {
		qx, qy := inv.apply(c[0], c[1])
		u, v := (qx+1)/2, (qy+1)/2
		b = box{min(b[0], u), min(b[1], v), max(b[2], u), max(b[3], v)}
	}
	return b.cut(wholeBox)
}

// effectReach dice cuánto puede mover la imagen el efecto (ver reachFunc) y si es de los que se pueden recortar (ver
// clippable).
func (r *renderer) effectReach(e *effectUse, w, h int) (dx, dy float64, ok bool) {
	can, known := r.clippable[e]
	if !known {
		can = clippable(r.s.assets, e)
		r.clippable[e] = can
	}
	if !can {
		return 0, 0, false
	}
	mat := e.def.materials[0]
	var vals passValues
	if len(e.passes) > 0 {
		vals = e.passes[0]
	}
	plan, err := r.passPlan(e, 0, mat, vals, e.def.Passes[0])
	if err != nil || plan.names[0] != "previous" {
		return 0, 0, false
	}
	at := func(name string) float64 {
		if v := r.uniformValue(plan.prog, name, vals, mat); len(v) > 0 {
			return v[0]
		}
		return 0
	}
	return localEffects[e.name](at, plan.combos, w, h)
}

// clippable dice si el efecto es de los que se pueden recortar: uno de localEffects tal cual lo trae Wallpaper Engine
// (la escena no trae sus propios shaders), de una sola pasada.
func clippable(a *assets, e *effectUse) bool {
	if localEffects[e.name] == nil || path.Clean(strings.ReplaceAll(e.file, "\\", "/")) != "effects/"+e.name+"/effect.json" ||
		len(e.def.FBOs) > 0 || len(e.def.Passes) != 1 || len(e.def.materials) != 1 || e.def.materials[0] == nil {
		return false
	}
	shader := "shaders/" + e.def.materials[0].Shader
	return !a.own(shader+".vert") && !a.own(shader+".frag")
}

// alphaBox es la parte de la imagen (iw×ih en la esquina de arriba a la izquierda de pix, RGBA de stride píxeles por
// fila) que no es transparente, en coordenadas de la imagen. Vacía si toda lo es.
func alphaBox(pix []byte, stride, iw, ih int) box {
	opaque := func(y, x int) bool { return pix[(y*stride+x)*4+3] != 0 }
	rowHas := func(y int) bool {
		for x := range iw {
			if opaque(y, x) {
				return true
			}
		}
		return false
	}
	top := 0
	for top < ih && !rowHas(top) {
		top++
	}
	if top == ih {
		return box{}
	}
	bottom := ih - 1
	for bottom > top && !rowHas(bottom) {
		bottom--
	}
	left, right := iw, -1
	for y := top; y <= bottom; y++ {
		for x := 0; x < left; x++ {
			if opaque(y, x) {
				left = x
				break
			}
		}
		for x := iw - 1; x > right; x-- {
			if opaque(y, x) {
				right = x
				break
			}
		}
	}
	return box{float64(left) / float64(iw), float64(top) / float64(ih), float64(right+1) / float64(iw), float64(bottom+1) / float64(ih)}
}

// setClip pone el recorte para lo que se dibuje después en los búferes de la capa (nil: sin recorte).
func (r *renderer) setClip(c *[4]int32) {
	r.clip = c
	if c == nil {
		gl.Disable(glScissorTest)
	}
}

// clearLayer borra entero el búfer activo (lo de fuera del recorte también: puede quedar algo de otra capa) y deja puesto
// el recorte, si hay, para lo que se dibuje después.
func (r *renderer) clearLayer() {
	gl.Disable(glScissorTest)
	gl.ClearColor(0, 0, 0, 0)
	gl.Clear(glColorBufferBit)
	if c := r.clip; c != nil {
		gl.Enable(glScissorTest)
		gl.Scissor(c[0], c[1], c[2], c[3])
	}
}
