// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

// Capas de texto (relojes, fechas, títulos…). Son capas como las de imagen: el texto se dibuja en una textura del
// tamaño de su caja y luego pasa por los mismos efectos, color, opacidad y modo de mezcla. Su contenido puede
// cambiarlo un script en cada fotograma (script.go).

import (
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

// pointScale convierte el «pointsize» de Wallpaper Engine en unidades de la escena (el «em» de la fuente): puntos a
// 300 ppp. Medido con las cajas de texto de las escenas, que el editor ajusta al texto: Consolas a 32 da cajas de
// 156 de alto (su altura de línea, 1,17 em) y 365 de ancho para «12:34» (5 × 0,55 em).
const pointScale = 300.0 / 72.0

type textDef struct {
	value     string  // el texto (o el último que dio su script)
	font      string  // fonts/x.ttf, systemfont_x
	pointsize float64 // tamaño del texto
	padding   float64 // margen dentro de la caja
	halign    string  // left, center, right
	valign    string  // top, center, bottom
	maxRows   int     // 0 = sin límite
	maxWidth  float64 // 0 = sin límite (ajuste de línea)
	// lo que dio el autor (o un script: limitwidth, maxwidth, limitrows, maxrows); maxRows y maxWidth salen de aquí
	limitRows, limitWidth bool
	rowsLimit             int
	widthLimit            float64
	ellipsis              bool
	scriptedText          bool
	box                   [2]float64 // la caja del autor (con el margen); la capa crece si el texto no cabe
	measured              string     // el texto medido la última vez, y lo que ocupaba (unidades de la escena)
	extent                [2]float64
	measuredPt            float64
}

// applyLimits pone los límites de filas y de ancho que valen ahora, y hace que el texto se vuelva a medir.
func (t *textDef) applyLimits() {
	t.maxRows, t.maxWidth = 0, 0
	if t.limitRows && t.rowsLimit > 0 {
		t.maxRows = t.rowsLimit
	}
	if t.limitWidth && t.widthLimit > 0 {
		t.maxWidth = t.widthLimit
	}
	t.measured = "\x00"
}

func (s *Scene) parseText(o map[string]json.RawMessage) *object {
	obj := s.parseLayer(o, "text")
	t := &textDef{halign: "center", valign: "center", pointsize: 32}
	if v := parseProp(o["pointsize"], 32).at(0); len(v) > 0 && v[0] > 0 {
		t.pointsize = v[0]
	}
	if v := parseProp(o["padding"], 0).at(0); len(v) > 0 {
		t.padding = v[0]
	}
	json.Unmarshal(o["font"], &t.font)
	json.Unmarshal(o["horizontalalign"], &t.halign)
	json.Unmarshal(o["verticalalign"], &t.valign)
	json.Unmarshal(o["limitrows"], &t.limitRows)
	json.Unmarshal(o["maxrows"], &t.rowsLimit)
	json.Unmarshal(o["limitwidth"], &t.limitWidth)
	json.Unmarshal(o["limituseellipsis"], &t.ellipsis)
	if v := parseProp(o["maxwidth"], 0).at(0); len(v) > 0 {
		t.widthLimit = v[0]
	}
	t.applyLimits()
	// el texto: "hola", {"value": "hola"} o {"script": …, "value": "hola"}
	raw := o["text"]
	if json.Unmarshal(raw, &t.value) != nil {
		var v struct {
			Value  any    `json:"value"`
			Script string `json:"script"`
		}
		json.Unmarshal(raw, &v)
		t.value = valueText(v.Value)
		t.scriptedText = v.Script != ""
	}
	obj.text = t
	if obj.size == [2]float64{} {
		obj.size = [2]float64{512, 128}
	}
	// el margen rodea la caja (deja sitio a los efectos: brillo, desenfoque…)
	obj.size[0] += 2 * t.padding
	obj.size[1] += 2 * t.padding
	t.box = obj.size
	s.parseEffects(obj, o)
	return obj
}

// ── Fuentes de la escena ────────────────────────────────────────────────────

type fontSet struct {
	byFile map[string]*face // archivo o «escena:fonts/x.ttf» → fuente (nil si no se pudo)
}

func (r *renderer) fonts() *fontSet {
	if r.fontSet == nil {
		r.fontSet = &fontSet{byFile: map[string]*face{}}
	}
	return r.fontSet
}

func (fs *fontSet) free() {
	for _, f := range fs.byFile {
		if f != nil {
			f.close()
		}
	}
}

func (fs *fontSet) open(key string, read func() ([]byte, error)) *face {
	if f, ok := fs.byFile[key]; ok {
		return f
	}
	fs.byFile[key] = nil
	data, err := read()
	if err != nil {
		return nil
	}
	f, err := openFace(data)
	if err != nil {
		return nil
	}
	fs.byFile[key] = f
	return f
}

func (fs *fontSet) system(pattern string) *face {
	file := fcMatch(pattern)
	if file == "" {
		return nil
	}
	return fs.open(file, func() ([]byte, error) { return os.ReadFile(file) })
}

// mainFace es la fuente de un texto: la de la escena o la de Wallpaper Engine; si es del sistema o no está, la del
// sistema que más se le parezca.
func (r *renderer) mainFace(name string) *face {
	fs := r.fonts()
	if name != "" && !strings.HasPrefix(name, "systemfont") {
		if f := fs.open("escena:"+name, func() ([]byte, error) { return r.s.assets.read(name, "") }); f != nil {
			return f
		}
		base := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
		if f := fs.system(base); f != nil {
			return f
		}
	}
	if strings.HasPrefix(name, "systemfont") {
		if f := fs.system(systemFontName(name)); f != nil {
			return f
		}
	}
	return fs.system("sans-serif")
}

// ── Maquetación y dibujo ────────────────────────────────────────────────────

type runeFace struct {
	f   *face
	idx uint32
}

// pick elige la fuente que tiene el carácter: la principal o, si no lo tiene, una del sistema que sí.
func (r *renderer) pick(main *face, ch rune) runeFace {
	if idx := main.has(ch); idx != 0 || ch < 0x20 {
		return runeFace{main, idx}
	}
	if f := r.fonts().system(fallbackPattern(ch)); f != nil {
		if idx := f.has(ch); idx != 0 {
			return runeFace{f, idx}
		}
	}
	return runeFace{main, 0}
}

// glyphCache guarda los caracteres ya dibujados de un texto (un reloj solo cambia unas cifras).
type glyphKey struct {
	f   *face
	idx uint32
	px  int
}

// textPixels dibuja el texto de la capa en una imagen RGBA de w×h (blanco con su opacidad; los emojis, en color).
func (r *renderer) textPixels(o *object, w, h int) []byte {
	t := o.text
	pix := make([]byte, w*h*4)
	if strings.TrimSpace(t.value) == "" || o.size[0] <= 0 {
		return pix
	}
	k := float64(w) / o.size[0] // píxeles por unidad de la escena
	lay := r.layout(t, k)
	if lay == nil {
		return pix
	}
	main, px, asc, line, lines, widths := lay.main, lay.px, lay.asc, lay.line, lay.lines, lay.widths
	// El origen de la capa (el centro de la textura) es el ancla del texto: su borde izquierdo si va alineado a la
	// izquierda, el derecho si va a la derecha, su centro si va centrado; igual en vertical.
	cx, cy := float64(w)/2, float64(h)/2
	total := lay.height
	var y0 float64
	switch t.valign {
	case "top":
		y0 = cy
	case "bottom":
		y0 = cy - total
	default:
		y0 = cy - total/2
	}
	for i, l := range lines {
		lw := widths[i]
		var x float64
		switch t.halign {
		case "left":
			x = cx
		case "right":
			x = cx - lw
		default:
			x = cx - lw/2
		}
		base := y0 + asc + float64(i)*line
		prev := runeFace{}
		for _, ch := range l {
			rf := r.pick(main, ch)
			if prev.f == rf.f {
				x += rf.f.kerning(prev.idx, rf.idx)
			}
			g := r.glyph(rf, px)
			if g == nil {
				continue
			}
			blit(pix, w, h, g, x, base)
			x += g.advance
			prev = rf
		}
	}
	return pix
}

// textLayout es el texto repartido en líneas a un tamaño (píxeles).
type textLayout struct {
	main            *face
	px              int
	asc, desc, line float64
	lines           []string
	widths          []float64
	width, height   float64
}

// layout reparte el texto en líneas con k píxeles por unidad de la escena (nil si no hay fuente).
func (r *renderer) layout(t *textDef, k float64) *textLayout {
	main := r.mainFace(t.font)
	if main == nil {
		r.s.missing("textos (no hay ninguna fuente)")
		return nil
	}
	px := max(1, int(math.Round(t.pointsize*pointScale*k)))
	main.size(px)
	asc, desc, line := main.metrics()
	if line <= 0 {
		line = asc + desc
	}
	width := func(s string) float64 { return r.textWidth(main, px, s) }

	// líneas (y ajuste a lo ancho)
	lines := strings.Split(strings.ReplaceAll(t.value, "\r\n", "\n"), "\n")
	if t.maxWidth > 0 {
		lines = wrapLines(lines, t.maxWidth*k, width)
	}
	if t.maxRows > 0 && len(lines) > t.maxRows {
		lines = lines[:t.maxRows]
		if t.ellipsis {
			lines[len(lines)-1] += "…"
		}
	}

	lay := &textLayout{main: main, px: px, asc: asc, desc: desc, line: line, lines: lines,
		height: float64(len(lines)-1)*line + asc + desc}
	for _, l := range lines {
		lw := width(l)
		lay.widths = append(lay.widths, lw)
		lay.width = math.Max(lay.width, lw)
	}
	return lay
}

// textWidth es lo que ocupa a lo ancho una línea de texto en píxeles, con el interletraje.
func (r *renderer) textWidth(main *face, px int, s string) float64 {
	x, prev := 0.0, runeFace{}
	for _, ch := range s {
		rf := r.pick(main, ch)
		if prev.f == rf.f {
			x += rf.f.kerning(prev.idx, rf.idx)
		}
		if g := r.glyph(rf, px); g != nil {
			x += g.advance
		}
		prev = rf
	}
	return x
}

// wrapLines parte las líneas por las palabras para que no pasen de limit de ancho (una palabra sola sí puede pasar).
func wrapLines(lines []string, limit float64, width func(string) float64) []string {
	var wrapped []string
	for _, l := range lines {
		cur := ""
		for _, wd := range strings.Split(l, " ") {
			if cur == "" {
				cur = wd
				continue
			}
			if try := cur + " " + wd; width(try) <= limit {
				cur = try
				continue
			}
			wrapped = append(wrapped, cur)
			cur = wd
		}
		wrapped = append(wrapped, cur)
	}
	return wrapped
}

// fitText da a la capa de texto el tamaño de lo que ocupa su texto (más el margen), con el origen en el ancla: un
// reloj que pasa a mostrar los segundos o un título largo no se recortan, como en Wallpaper Engine. Si el texto va
// alineado a un lado, la capa es el doble de ancha (el texto ocupa solo una mitad).
func (r *renderer) fitText(o *object) {
	t := o.text
	if t.measured != t.value || t.measuredPt != t.pointsize {
		t.measured, t.measuredPt = t.value, t.pointsize
		t.extent = [2]float64{}
		if strings.TrimSpace(t.value) != "" {
			// se mide a 1 píxel por unidad (o más, para que las letras pequeñas no pierdan precisión)
			k := math.Max(1, 24/(t.pointsize*pointScale))
			if lay := r.layout(t, k); lay != nil {
				t.extent = [2]float64{lay.width / k, lay.height / k}
			}
		}
	}
	w, h := t.extent[0]+2*t.padding, t.extent[1]+2*t.padding
	if t.halign == "left" || t.halign == "right" {
		w *= 2
	}
	if t.valign == "top" || t.valign == "bottom" {
		h *= 2
	}
	o.size = [2]float64{math.Max(w, 1), math.Max(h, 1)}
}

func (r *renderer) glyph(rf runeFace, px int) *glyph {
	if r.glyphs == nil {
		r.glyphs = map[glyphKey]*glyph{}
	}
	key := glyphKey{rf.f, rf.idx, px}
	if g, ok := r.glyphs[key]; ok {
		return g
	}
	rf.f.size(px)
	g := rf.f.render(rf.idx)
	if len(r.glyphs) > 4096 {
		clear(r.glyphs)
	}
	r.glyphs[key] = g
	return g
}

// blit pone un carácter en la imagen (blanco con opacidad; los de color, con su color).
func blit(pix []byte, w, h int, g *glyph, x, base float64) {
	if g.w == 0 || g.h == 0 {
		return
	}
	k := g.scaleImage
	ox, oy := int(math.Round(x+g.left)), int(math.Round(base-g.top))
	dw, dh := int(math.Round(float64(g.w)*k)), int(math.Round(float64(g.h)*k))
	for dy := range dh {
		py := oy + dy
		if py < 0 || py >= h {
			continue
		}
		sy := min(g.h-1, int(float64(dy)/k))
		for dx := range dw {
			if px := ox + dx; px >= 0 && px < w {
				g.paint(pix[(py*w+px)*4:], min(g.w-1, int(float64(dx)/k)), sy)
			}
		}
	}
}

// paint pinta en d (RGBA sin premultiplicar) el píxel (sx, sy) del glifo, si es más opaco que lo que ya hay. Los glifos en
// color (emojis) vienen premultiplicados; los demás son blancos con su opacidad.
func (g *glyph) paint(d []byte, sx, sy int) {
	if g.bgra == nil {
		if a := g.alpha[sy*g.w+sx]; a > d[3] {
			d[0], d[1], d[2], d[3] = 255, 255, 255, a
		}
		return
	}
	s := g.bgra[(sy*g.w+sx)*4:]
	if a := s[3]; a != 0 && a >= d[3] {
		d[0], d[1], d[2], d[3] = unpremul(s[2], a), unpremul(s[1], a), unpremul(s[0], a), a
	}
}

func unpremul(c, a byte) byte { return byte(min(255, int(c)*255/int(a))) }

// textTexture da la textura del texto de la capa a ese tamaño (se vuelve a dibujar solo si cambia el texto o el tamaño).
func (r *renderer) textTexture(o *object, w, h int) *texture {
	if r.texts == nil {
		r.texts = map[*object]*textCache{}
	}
	c := r.texts[o]
	t := o.text
	key := fmt.Sprintf("%s\x00%dx%d %g %d %g %s %s", t.value, w, h, t.maxWidth, t.maxRows, t.pointsize, t.halign, t.valign)
	if c != nil && c.key == key {
		return c.tex
	}
	if c != nil {
		c.tex.gl.free()
	}
	pix := r.textPixels(o, w, h)
	tex := &texture{gl: upload(pix, w, h, 4, true, true, false), res: [4]float32{float32(w), float32(h), float32(w), float32(h)}}
	r.texts[o] = &textCache{key: key, tex: tex}
	return tex
}

type textCache struct {
	key string
	tex *texture
}
