package scene

import (
	"strconv"
	"strings"
)

// Capas que usan la imagen de otra: el efecto «rayos X» (xray) y los que mezclan con una capa eligen en Wallpaper
// Engine otra capa como textura, y la escena la nombra _rt_imageLayerComposite_<id>_a. Es esa capa ya dibujada, con sus
// efectos, aunque esté oculta (lo normal: la versión que se revela alrededor del ratón no se ve por sí sola). Antes se
// cambiaba por la escena de debajo, y el efecto no hacía nada.

const compositePrefix = "_rt_imageLayerComposite_"

// layerComposite es la imagen de una capa para los efectos de otras y el fotograma en que se dibujó.
type layerComposite struct {
	t     *target
	frame int
	busy  bool // dibujándose (una capa que se usa a sí misma, o un círculo entre varias)
}

// compositeID es la capa que nombra una textura _rt_imageLayerComposite_<id>_a (o _b).
func compositeID(name string) (int, bool) {
	rest := strings.TrimPrefix(name, compositePrefix)
	if i := strings.IndexByte(rest, '_'); i >= 0 {
		rest = rest[:i]
	}
	id, err := strconv.Atoi(rest)
	return id, err == nil
}

// composite da la imagen de la capa que nombra name, dibujada una vez por fotograma (nil si no existe o no se puede).
// Se dibuja en sus propios búferes, mientras otra capa prepara un efecto: se guarda y se repone lo de esa capa (su
// recorte y su pasada).
func (r *renderer) composite(name string) *target {
	id, ok := compositeID(name)
	o := r.s.byID[id]
	if !ok || o == nil {
		return nil
	}
	if r.composites == nil {
		r.composites = map[int]*layerComposite{}
	}
	c := r.composites[id]
	if c == nil {
		c = &layerComposite{}
		r.composites[id] = c
	}
	if c.busy || (c.t != nil && c.frame == r.frameNo) {
		return c.t
	}
	if o.kind == "text" {
		r.fitText(o)
	}
	full, w, h, ok := r.placed(o)
	if !ok {
		return nil
	}
	clip, mvp, passFull := r.clip, r.passMVP, r.passFull
	r.setClip(nil)
	c.busy = true
	t, err := r.layerImage(o, full, w, h, "capa"+strconv.Itoa(id), false)
	c.busy = false
	r.setClip(clip)
	r.passMVP, r.passFull = mvp, passFull
	if err != nil || t == nil {
		return nil
	}
	c.t, c.frame = t, r.frameNo
	return t
}

// effectProjection es g_EffectTextureProjectionMatrix (o su inversa) de una capa que está en full: lleva su rectángulo
// (−1…1, y hacia arriba, como su textura vista al derecho) a la pantalla (−1…1, y hacia arriba). Los efectos que siguen
// al ratón (rayos X, la onda del ratón) la usan al revés para saber dónde cae el ratón en la capa: con la identidad
// solo acertaban si la capa ocupaba justo la pantalla. Nuestros rectángulos y la pantalla van con y hacia abajo.
func effectProjection(full affine, inverse bool) [16]float32 {
	flip := affine{1, 0, 0, 0, -1, 0}
	m := flip.mul(full).mul(flip)
	if inverse {
		inv, ok := m.inverse()
		if !ok {
			return identity
		}
		m = inv
	}
	return mat4(m)
}
