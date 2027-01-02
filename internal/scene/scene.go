// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package scene dibuja las escenas de Wallpaper Engine sin Wallpaper Engine: lee el scene.json, monta las capas de
// imágenes con sus efectos (los shaders de la propia escena y de la instalación de WE, que no se distribuyen) y las
// dibuja con OpenGL sin ventana para grabar un vídeo en bucle.
//
// Por ahora entiende imágenes, capas sólidas y de composición, efectos de una o varias pasadas, hojas de sprites (GIF),
// propiedades animadas y partículas (particles.go). Lo que aún no sabe dibujar (textos, scripts, marionetas…) se avisa
// en Missing.
package scene

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync/atomic"

	"github.com/LostXXI/wlselector/internal/audio"
)

// Scene es una escena leída.
type Scene struct {
	Title          string
	Width, Height  float64       // tamaño del lienzo (proyección ortogonal)
	zoom           float64       // acercamiento de la cámara (1 = el lienzo entero)
	camera         atomic.Uint64 // la cámara que sigue al ratón: ampliación (math.Float64bits; 0 = sin cámara)
	parallax       parallax
	general        map[string]any // los ajustes generales («general» del scene.json); los scripts cambian algunos
	hdr            bool           // se dibuja en coma flotante: lo que brilla más que el blanco resplandece (bloom HDR)
	lights         []*object      // luces (alumbran los modelos 3D)
	ambient        [3]float64     // luz ambiente y del cielo (para los modelos 3D)
	skylight       [3]float64
	clear          [3]float64
	objects        []*object
	byID           map[int]*object
	Missing        []string // piezas que no se dibujarán, en español («partículas», «textos y relojes»…)
	Perspective    bool     // es 3D: su cámara es en perspectiva, y plana no se parece a la del autor (ver Drawable)
	assets         *assets
	unsupportedSet map[string]bool
	problems       []string   // errores detallados (shaders que no compilan…), para depurar
	Properties     []Property // opciones de la escena (project.json)
	Values         Values     // los valores con que se dibuja: los del autor y, encima, los del usuario
	scripts        []*scriptDef
	others         []*object // capas que no se dibujan (grupos, sonidos…): solo para los scripts
	// Sound da lo que suena (en vivo: internal/audio). Sin él, silencio: lo que reacciona al sonido se queda quieto,
	// como en Wallpaper Engine sin música.
	Sound     SoundSource
	usesSound bool // alguna partícula reacciona al sonido (los shaders y scripts lo avisan al dibujar)
	// Storage es el archivo donde se guarda el localStorage de los scripts ("" = solo mientras se dibuja).
	Storage string
	// StillOut es dónde guardar un fotograma en vivo (al segundo de empezar), para ponerlo debajo la próxima vez
	// ("" = no se guarda).
	StillOut string
	// FirstFrame se llama cuando está dibujado el primer fotograma en vivo (RunFifo), antes de dárselo a mpv; nil = nada.
	FirstFrame func()
	// Hold dice si la escena en vivo tiene que pararse del todo (modo juego: hay un juego abierto); mientras, no dibuja
	// nada y se queda el último fotograma. Se pregunta en cada fotograma: tiene que ser rápido. nil = nunca.
	Hold func() bool
	// Restart dice si la escena tiene que dejar de dibujar para volver a arrancar con el programa nuevo (se
	// actualizó): RunLive y RunFifo devuelven entonces ErrRestart. RunFifo deja abierta en Kept la tubería que lee
	// mpv, y Handed es la que dejó abierta el proceso de antes, ya con su cabecera: mpv no nota el cambio. Se
	// pregunta en cada fotograma: tiene que ser rápido. nil = nunca.
	Restart      func() bool
	Handed, Kept *os.File
	// GPULimit es la parte de la gráfica que puede gastar la escena en vivo (0,35 = un 35 %; 0 = sin límite): si
	// gasta más, se dibuja a menos fotogramas por segundo (ver gpuBudget).
	GPULimit float64
	// Player hace sonar los sonidos que trae la escena (en vivo: audio.Player). Sin él no suenan, pero los scripts
	// los siguen viendo como si sonaran.
	Player *audio.Player
	// Media dice qué suena en los reproductores del escritorio (en vivo: media.Watcher), para la «integración
	// multimedia». Sin él, como Wallpaper Engine sin música: los scripts saben que no suena nada.
	Media MediaSource
}

// SoundSource es de dónde sale el espectro de lo que suena.
type SoundSource interface{ Levels() *audio.Levels }

// parallax es el paralaje de cámara: las capas se desplazan con el ratón según su profundidad.
type parallax struct {
	on                   bool
	amount, delay, mouse float64
}

// object es una capa de imagen.
type object struct {
	id, parent  int
	name        string
	origin      prop // x y z
	scale       prop
	angles      prop
	size        [2]float64
	alpha       prop
	color       prop
	brightness  prop
	visible     bool // se dibuja
	off         bool // la escena la oculta (su autor, una opción o un script): también a las que cuelgan de ella
	noClicks    bool // «solid»: false: no recibe eventos del ratón (los de debajo, sí)
	sound       *soundLayer
	shape       bool // capa de forma: un cuadrado transparente donde dibujan sus efectos (rayos de luz)
	alignment   string
	effects     []*effectUse
	kind        string // "image", "solid", "fullscreen", "compose"
	blend       int    // modo de mezcla de color con lo de debajo (colorBlendMode; 0 = normal)
	material    *material
	solidColor  [3]float64
	textureName string       // textura 0 del material
	text        *textDef     // capas de texto (kind "text")
	depth       [2]float64   // profundidad para el paralaje de cámara (parallaxDepth; 0 = no se mueve)
	model       *modelDef    // capas «model» (modelos 3D)
	flat        bool         // un modelo que hizo un script (createModelData): plano, sin luces y con sus padres
	puppet      *puppetDef   // capas de imagen con marioneta (esqueleto animado)
	animLayers  []*animLayer // sus capas de animación
	pose        *puppetPose  // la pose de sus huesos en el último fotograma
	attachment  string       // el hueso de la capa madre al que va enganchada
	light       *lightDef    // luces
	// partículas (kind "particle")
	particles   *particleDef
	override    overrides
	overrideRaw map[string]any // los cambios de la capa tal cual, si algún script los cambia (si no, nil)
	seed        uint64
}

// effectUse es un efecto aplicado a una capa, con los valores que le dio el autor.
type effectUse struct {
	file   string // effects/waterwaves/effect.json
	name   string // waterwaves
	passes []passValues
	def    *effectDef
	direct bool // en una capa de forma: dibuja sin imagen debajo (el combo DIRECTDRAW)
	// shown guarda {"visible": …} si un script enciende y apaga el efecto (si no, nil: el efecto siempre se ve)
	shown map[string]any
}

// on dice si el efecto se dibuja en este fotograma.
func (e *effectUse) on() bool { return e.shown == nil || numOr(e.shown["visible"], 1) != 0 }

type passValues struct {
	Constants map[string]any `json:"constantshadervalues"`
	Textures  []*string      `json:"textures"`
	Combos    map[string]any `json:"combos"`
}

func (p *passValues) UnmarshalJSON(b []byte) error {
	type plain passValues
	var v struct {
		plain
		User []json.RawMessage `json:"usertextures"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*p = passValues(v.plain)
	p.Textures = withUserTextures(p.Textures, v.User)
	return nil
}

type effectDef struct {
	Passes []effectPass `json:"passes"`
	FBOs   []struct {
		Name  string  `json:"name"`
		Scale float64 `json:"scale"`
		Fit   float64 `json:"fit"` // el búfer cabe en un cuadrado de este lado (simulaciones: la onda del ratón, fluidos)
	} `json:"fbos"`
	materials []*material
}

// effectPass es una pasada de un efecto: un material que dibuja (en target o en lo que sigue) o una orden.
type effectPass struct {
	Material string `json:"material"`
	Target   string `json:"target"`
	Command  string `json:"command"` // «copy»: copia source en target, sin material
	Source   string `json:"source"`
	Bind     []struct {
		Name  string `json:"name"`
		Index int    `json:"index"`
	} `json:"bind"`
}

// material es la primera pasada de un material de WE.
type material struct {
	Shader    string         `json:"shader"`
	Blending  string         `json:"blending"`
	Textures  []*string      `json:"textures"`
	Combos    map[string]any `json:"combos"`
	Constants map[string]any `json:"constantshadervalues"`
}

func (m *material) UnmarshalJSON(b []byte) error {
	type plain material
	var v struct {
		plain
		User []json.RawMessage `json:"usertextures"`
	}
	if err := json.Unmarshal(b, &v); err != nil {
		return err
	}
	*m = material(v.plain)
	m.Textures = withUserTextures(m.Textures, v.User)
	return nil
}

// Load lee la escena de una carpeta del Workshop (con scene.pkg o con los archivos sueltos). we es la carpeta assets
// de la instalación de Wallpaper Engine; sin ella solo se pueden dibujar escenas que traigan todo lo que usan.
func Load(dir, we string) (*Scene, error) { return LoadWith(dir, we, nil) }

// LoadWith es Load con los valores que eligió el usuario para las propiedades de la escena (los demás, los del autor).
func LoadWith(dir, we string, user Values) (*Scene, error) {
	a, err := openAssets(dir, we)
	if err != nil {
		return nil, err
	}
	props, _ := ReadProperties(dir) // sin project.json (o sin propiedades) se dibuja con lo que trae el scene.json
	vals := Merge(props, user)
	s, err := parse(a, readProjectFile(dir), vals)
	if err != nil {
		a.close()
		return nil, err
	}
	s.Properties, s.Values = props, vals
	return s, nil
}

// Close libera el paquete abierto.
func (s *Scene) Close() { s.assets.close() }

func readProjectFile(dir string) string {
	b, err := os.ReadFile(filepath.Join(dir, "project.json"))
	if err != nil {
		return "scene.json"
	}
	var p struct {
		File string `json:"file"`
	}
	if json.Unmarshal(trimBOM(b), &p) != nil || p.File == "" {
		return "scene.json"
	}
	return p.File
}

func trimBOM(b []byte) []byte { return []byte(strings.TrimPrefix(string(b), "\ufeff")) }

func readJSON(a *assets, name, effect string, v any) error {
	b, err := a.read(name, effect)
	if err != nil {
		return fmt.Errorf("falta %s", name)
	}
	if err := json.Unmarshal(trimBOM(b), v); err != nil {
		return fmt.Errorf("%s: %w", name, err)
	}
	if bytes.Contains(b, []byte(`"$media`)) {
		a.mediaArt = true
	}
	return nil
}

func parse(a *assets, file string, vals Values) (*Scene, error) {
	var raw struct {
		General sceneGeneral                 `json:"general"`
		Objects []map[string]json.RawMessage `json:"objects"`
	}
	var tree any
	if err := readJSON(a, file, "", &tree); err != nil {
		return nil, err
	}
	// Los valores ligados a propiedades ({"user": …}) se sustituyen antes de leer nada.
	resolved, _ := json.Marshal(resolveUser(tree, vals))
	if err := json.Unmarshal(resolved, &raw); err != nil {
		return nil, fmt.Errorf("%s: %w", file, err)
	}
	s := &Scene{assets: a, byID: map[int]*object{}, unsupportedSet: map[string]bool{}, Width: 1920, Height: 1080}
	s.readCamera(&raw.General)
	var gen struct {
		General map[string]any `json:"general"`
	}
	json.Unmarshal(resolved, &gen)
	s.general = gen.General
	if s.general == nil {
		s.general = map[string]any{}
	}
	s.hdr = truthy(s.general["hdr"]) && truthy(s.general["bloom"])
	s.bloomScripts()
	for _, o := range raw.Objects {
		sound, err := s.parseObject(o)
		if err != nil {
			return nil, err
		}
		s.keepUndrawn(o, sound)
	}
	for _, o := range s.byID {
		o.linkAnimations()
	}
	slices.Sort(s.Missing)
	return s, nil
}

// sceneGeneral son los ajustes generales de la escena que se leen con tipo.
type sceneGeneral struct {
	ClearColor any `json:"clearcolor"`
	Zoom       any `json:"zoom"`
	Ambient    any `json:"ambientcolor"`
	Skylight   any `json:"skylightcolor"`
	Parallax   any `json:"cameraparallax"`
	ParAmount  any `json:"cameraparallaxamount"`
	ParDelay   any `json:"cameraparallaxdelay"`
	ParMouse   any `json:"cameraparallaxmouseinfluence"`
	Ortho      *struct {
		Width  float64 `json:"width"`
		Height float64 `json:"height"`
	} `json:"orthogonalprojection"`
}

// readCamera lee el tamaño de la escena, el zoom, el paralaje, las luces de ambiente y el color de fondo.
func (s *Scene) readCamera(g *sceneGeneral) {
	if o := g.Ortho; o != nil && o.Width > 0 && o.Height > 0 {
		s.Width, s.Height = o.Width, o.Height
	} else {
		s.missing("cámara en perspectiva (se dibuja plana)")
		s.Perspective = true
	}
	s.zoom = 1
	if z := floats(g.Zoom); len(z) > 0 && z[0] > 0.05 && z[0] < 20 {
		s.zoom = z[0]
	}
	s.ambient, s.skylight = [3]float64{0.2, 0.2, 0.2}, [3]float64{0.3, 0.3, 0.3}
	if c := floats(g.Ambient); len(c) >= 3 {
		s.ambient = [3]float64{c[0], c[1], c[2]}
	}
	if c := floats(g.Skylight); len(c) >= 3 {
		s.skylight = [3]float64{c[0], c[1], c[2]}
	}
	if c := floats(g.ClearColor); len(c) >= 3 {
		s.clear = [3]float64{c[0], c[1], c[2]}
	}
	if !truthy(g.Parallax) {
		return
	}
	s.parallax = parallax{on: true, amount: 0.5, delay: 0.1, mouse: 0.5}
	if v := floats(g.ParAmount); len(v) > 0 {
		s.parallax.amount = v[0]
	}
	if v := floats(g.ParDelay); len(v) > 0 {
		s.parallax.delay = max(v[0], 0.01)
	}
	if v := floats(g.ParMouse); len(v) > 0 {
		s.parallax.mouse = v[0]
	}
}

// bloomScripts apunta los scripts de los ajustes del resplandor (p. ej. que lata con los graves).
func (s *Scene) bloomScripts() {
	scene := &object{name: "escena", kind: "general"}
	for _, k := range []string{"bloomstrength", "bloomthreshold", "bloomtint", "bloomhdrstrength", "bloomhdrthreshold",
		"bloomhdrscatter", "bloomhdrfeather"} {
		if src, props, ok := scriptOf(s.general[k]); ok {
			s.scripts = append(s.scripts, &scriptDef{obj: scene, prop: "const", src: src, props: props,
				consts: s.general, key: k})
		}
	}
}

// parseObject lee un objeto de la escena según lo que es: imagen, partículas, texto, modelo, luz o forma. sound: si es un
// sonido (no se dibuja).
func (s *Scene) parseObject(o map[string]json.RawMessage) (sound *soundLayer, err error) {
	var obj *object
	switch {
	case has(o, "image"):
		obj, err = s.parseImage(o)
	case has(o, "particle"):
		obj, err = s.parseParticle(o)
	case has(o, "text") || has(o, "font"): // un texto vacío (que rellena un script o una opción) sigue siendo texto
		obj = s.parseText(o)
	case has(o, "sound"):
		return parseSound(o), nil
	case has(o, "model"):
		obj = s.parseModel(o)
	case has(o, "light"):
		light := s.parseLight(o)
		s.lights = append(s.lights, light)
		s.others = append(s.others, light)
		s.byID[light.id] = light
		return nil, nil
	case has(o, "shape"):
		obj = s.parseShape(o)
	}
	if obj != nil {
		s.objects = append(s.objects, obj)
		s.byID[obj.id] = obj
	}
	return nil, err
}

// keepUndrawn guarda igual lo que no se dibuja (grupos, anclas, sonidos, capas que no se pudieron leer…): sus hijos
// dependen de su posición y los scripts pueden buscarlo por su nombre.
func (s *Scene) keepUndrawn(o map[string]json.RawMessage, sound *soundLayer) {
	var id int
	json.Unmarshal(o["id"], &id)
	if _, ok := s.byID[id]; id == 0 || ok {
		return
	}
	g := &object{id: id, visible: false, kind: "group"} // un grupo no se dibuja, pero oculto, oculta lo suyo
	if v, ok := o["visible"]; ok {
		g.off = parseProp(v, 1).at(0)[0] == 0
	}
	json.Unmarshal(o["name"], &g.name)
	g.origin, g.scale, g.angles = parseProp(o["origin"], 0, 0, 0), parseProp(o["scale"], 1, 1, 1), parseProp(o["angles"], 0, 0, 0)
	g.alpha, g.color = parseProp(o["alpha"], 1), parseProp(o["color"], 1, 1, 1)
	json.Unmarshal(o["parent"], &g.parent)
	g.sound = sound
	s.byID[id] = g
	s.others = append(s.others, g)
	// sus scripts (los grupos también llevan; a veces son los que preparan a los demás): si era una capa que no se pudo
	// leer, los que ya se apuntaron pasan a esta
	s.scripts = slices.DeleteFunc(s.scripts, func(d *scriptDef) bool { return d.obj.id == id })
	for _, k := range []string{"origin", "scale", "angles", "alpha", "color", "visible"} {
		s.addScript(g, k, o[k])
	}
}

func has(o map[string]json.RawMessage, key string) bool {
	v, ok := o[key]
	return ok && string(v) != "null" && string(v) != `""` && string(v) != "false"
}

// ErrPerspective: la escena es 3D y aún no se dibuja en vivo; se pone su vista previa («PS2 Clock»: dibujada plana era
// un fondo liso).
// ErrRestart: la escena dejó de dibujar para volver a arrancar con el programa nuevo (ver Scene.Restart).
var ErrRestart = errors.New("el programa se actualizó: la escena vuelve a arrancar con la versión nueva")

var ErrPerspective = errors.New("la escena es 3D (cámara en perspectiva) y aún no se puede dibujar")

// Drawable dice si la escena se puede poner en vivo (ErrPerspective si no).
func (s *Scene) Drawable() error {
	if s.Perspective {
		return ErrPerspective
	}
	return nil
}

func (s *Scene) missing(what string) {
	if !s.unsupportedSet[what] {
		s.unsupportedSet[what] = true
		s.Missing = append(s.Missing, what)
	}
}

func (s *Scene) parseImage(o map[string]json.RawMessage) (*object, error) {
	obj := s.parseLayer(o, "image")
	var image string
	json.Unmarshal(o["image"], &image)

	// modelo → material
	var model struct {
		Material    string  `json:"material"`
		Fullscreen  bool    `json:"fullscreen"`
		Passthrough bool    `json:"passthrough"`
		Solidlayer  bool    `json:"solidlayer"`
		Puppet      string  `json:"puppet"`
		Width       float64 `json:"width"`
		Height      float64 `json:"height"`
	}
	if err := readJSON(s.assets, image, "", &model); err != nil {
		s.missing("capas con archivos que faltan")
		return nil, nil
	}
	if model.Puppet != "" {
		s.loadPuppet(obj, model.Puppet, o["animationlayers"])
	}
	var mat struct{ Passes []*material }
	if err := readJSON(s.assets, model.Material, "", &mat); err != nil || len(mat.Passes) == 0 {
		s.missing("capas con archivos que faltan")
		return nil, nil
	}
	obj.material = withInstanceTextures(mat.Passes[0], o["instance"])
	textured := len(obj.material.Textures) > 0 && obj.material.Textures[0] != nil &&
		*obj.material.Textures[0] != "" && *obj.material.Textures[0] != "util/white"
	switch {
	case model.Solidlayer && !textured || obj.material.Shader == "flat":
		obj.kind = "solid"
		if c := obj.color.at(0); len(c) >= 3 {
			obj.solidColor = [3]float64{c[0], c[1], c[2]}
		}
	case model.Fullscreen:
		obj.kind = "fullscreen"
	case model.Passthrough:
		obj.kind = "compose"
	}
	if len(obj.material.Textures) > 0 && obj.material.Textures[0] != nil {
		obj.textureName = *obj.material.Textures[0]
	}
	if obj.size == [2]float64{} {
		obj.size = [2]float64{model.Width, model.Height}
	}
	if obj.kind == "fullscreen" {
		obj.size = [2]float64{s.Width, s.Height}
		obj.origin = constProp(s.Width/2, s.Height/2, 0)
		obj.scale, obj.angles = constProp(1, 1, 1), constProp(0, 0, 0)
	}
	s.parseEffects(obj, o)
	if obj.kind == "image" && obj.material.Shader != "" && !strings.HasPrefix(obj.material.Shader, "genericimage") {
		// un shader propio en el material (p. ej. el «tint» de las barras de los visualizadores): va como primera
		// pasada sobre la imagen, con los valores del material
		obj.effects = append([]*effectUse{materialPass(obj.material, model.Material)}, obj.effects...)
	}
	return obj, nil
}

// loadPuppet lee la marioneta (.mdl) de una capa y sus capas de animación. Si no se puede, la capa se ve quieta.
func (s *Scene) loadPuppet(obj *object, file string, animLayers json.RawMessage) {
	b, err := s.assets.read(file, "")
	if err == nil {
		obj.puppet, err = readPuppet(b)
	}
	if err != nil {
		s.missing("marionetas animadas (.mdl)")
		s.problems = append(s.problems, file+": "+err.Error())
		return
	}
	obj.animLayers = parseAnimLayers(animLayers)
}

// withInstanceTextures da el material con las texturas que le cambia la capa, si es de un modelo «instanced» (las capas
// sólidas que llevan imagen); si no, el mismo material.
func withInstanceTextures(base *material, raw json.RawMessage) *material {
	var inst material
	if len(raw) == 0 || string(raw) == "null" || json.Unmarshal(raw, &inst) != nil || len(inst.Textures) == 0 {
		return base
	}
	m := *base
	m.Textures = slices.Clone(m.Textures)
	for i, t := range inst.Textures {
		if t == nil {
			continue
		}
		for len(m.Textures) <= i {
			m.Textures = append(m.Textures, nil)
		}
		m.Textures[i] = t
	}
	return &m
}

// materialPass es la pasada que dibuja una imagen con el shader propio de su material.
func materialPass(m *material, file string) *effectUse {
	def := &effectDef{materials: []*material{m}}
	def.Passes = make([]effectPass, 1)
	def.Passes[0].Material = file
	def.Passes[0].Bind = append(def.Passes[0].Bind, struct {
		Name  string `json:"name"`
		Index int    `json:"index"`
	}{"previous", 0})
	return &effectUse{file: file, name: "", def: def}
}

// parseShape lee una capa de forma («shape»: "quad"): un cuadrado transparente en el que dibujan sus efectos (los
// rayos de luz de Wallpaper Engine). El scene.json no trae su tamaño: el de la escena (en las escenas, rayos «de
// esquina» sin escala en una escena 4K; en los ajustes de fábrica de WE, escenas de 256 con la capa a escala ~2).
func (s *Scene) parseShape(o map[string]json.RawMessage) *object {
	obj := s.parseLayer(o, "image")
	obj.shape, obj.material = true, &material{}
	if obj.size == [2]float64{} {
		obj.size = [2]float64{s.Width, s.Height}
	}
	s.parseEffects(obj, o)
	for _, e := range obj.effects {
		e.direct = true
	}
	return obj
}

// parseLayer lee lo común a imágenes y textos: posición, escala, giro, opacidad, color, visibilidad, tamaño, modo de
// mezcla y los scripts de esas propiedades.
func (s *Scene) parseLayer(o map[string]json.RawMessage, kind string) *object {
	obj := &object{visible: true, kind: kind}
	obj.noClicks = string(o["solid"]) == "false"
	json.Unmarshal(o["id"], &obj.id)
	json.Unmarshal(o["parent"], &obj.parent)
	json.Unmarshal(o["name"], &obj.name)
	json.Unmarshal(o["alignment"], &obj.alignment)
	json.Unmarshal(o["attachment"], &obj.attachment)
	obj.origin = parseProp(o["origin"], 0, 0, 0)
	obj.scale = parseProp(o["scale"], 1, 1, 1)
	obj.angles = parseProp(o["angles"], 0, 0, 0)
	obj.alpha = parseProp(o["alpha"], 1)
	obj.color = parseProp(o["color"], 1, 1, 1)
	obj.brightness = parseProp(o["brightness"], 1)
	if v, ok := o["visible"]; ok {
		obj.visible = parseProp(v, 1).at(0)[0] != 0
	}
	obj.off = !obj.visible
	if v, ok := o["size"]; ok {
		sz := parseProp(v, 0, 0).at(0)
		obj.size = [2]float64{sz[0], sz[1]}
	}
	if v, ok := o["parallaxDepth"]; ok {
		d := parseProp(v, 0, 0).at(0)
		obj.depth = [2]float64{d[0], d[1]}
	}
	json.Unmarshal(o["colorBlendMode"], &obj.blend)
	if obj.blend < 0 || obj.blend > 32 {
		s.missing("modos de mezcla de color")
		obj.blend = 0
	}
	for _, k := range []string{"origin", "scale", "angles", "alpha", "color", "visible", "text"} {
		s.addScript(obj, k, o[k])
	}
	return obj
}

// parseEffects lee los efectos de una capa.
func (s *Scene) parseEffects(obj *object, o map[string]json.RawMessage) {
	var effects []struct {
		File    string          `json:"file"`
		Visible json.RawMessage `json:"visible"`
		Passes  []passValues    `json:"passes"`
	}
	json.Unmarshal(o["effects"], &effects)
	for _, e := range effects {
		shown, visDef := s.visibilityScript(obj, e.Visible)
		if shown == nil && len(e.Visible) > 0 && parseProp(e.Visible, 1).at(0)[0] == 0 {
			continue
		}
		use := &effectUse{file: e.File, name: effectName(e.File), passes: e.Passes, def: &effectDef{}, shown: shown}
		if visDef != nil {
			visDef.effect = use
		}
		if !s.loadEffect(use) {
			s.missing("efectos que faltan en la escena")
			continue
		}
		s.constantScripts(obj, use, e.Passes)
		obj.effects = append(obj.effects, use)
	}
}

// scriptOf da el código y las propiedades de un valor que maneja un script: {"script": …, "scriptproperties": …}.
func scriptOf(v any) (src string, props []byte, ok bool) {
	m, _ := v.(map[string]any)
	if src, _ = m["script"].(string); strings.TrimSpace(src) == "" {
		return "", nil, false
	}
	props, _ = json.Marshal(m["scriptproperties"])
	return src, props, true
}

// visibilityScript apunta el script que enciende y apaga un efecto, si lo hay. shown: la constante que mueve.
func (s *Scene) visibilityScript(obj *object, visible json.RawMessage) (shown map[string]any, def *scriptDef) {
	if !strings.Contains(string(visible), `"script"`) {
		return nil, nil
	}
	var v any
	json.Unmarshal(visible, &v)
	src, props, ok := scriptOf(v)
	if !ok {
		return nil, nil
	}
	shown = map[string]any{"visible": v}
	def = &scriptDef{obj: obj, prop: "const", src: src, props: props, consts: shown, key: "visible"}
	s.scripts = append(s.scripts, def)
	return shown, def
}

// loadEffect lee el effect.json y el material de cada pasada. false: falta algo.
func (s *Scene) loadEffect(use *effectUse) bool {
	if err := readJSON(s.assets, use.file, use.name, use.def); err != nil || len(use.def.Passes) == 0 {
		return false
	}
	for _, p := range use.def.Passes {
		if p.Command == "copy" {
			use.def.materials = append(use.def.materials, nil)
			continue
		}
		var m struct{ Passes []*material }
		if err := readJSON(s.assets, p.Material, use.name, &m); err != nil || len(m.Passes) == 0 {
			return false
		}
		use.def.materials = append(use.def.materials, m.Passes[0])
	}
	return true
}

// constantScripts apunta los scripts que mueven las constantes de las pasadas de un efecto.
func (s *Scene) constantScripts(obj *object, use *effectUse, passes []passValues) {
	for _, pv := range passes {
		for k, v := range pv.Constants {
			if src, props, ok := scriptOf(v); ok {
				s.scripts = append(s.scripts, &scriptDef{obj: obj, prop: "const", src: src, props: props,
					consts: pv.Constants, key: k, effect: use})
			}
		}
	}
}

// ── Propiedades animadas ────────────────────────────────────────────────────

// prop es un valor de 1 a 4 números que puede estar animado con fotogramas clave.
type prop struct {
	base []float64
	anim *animation
	over []float64 // el valor que le dio un script (manda sobre el resto)
}

type animation struct {
	channels [][]keyframe // c0, c1, c2…
	fps      float64
	length   float64 // en fotogramas
	mode     string  // loop, mirror, single
	name     string  // para getAnimation("nombre") de los scripts
	relative bool    // los fotogramas clave se suman al valor de la propiedad (si no, lo sustituyen)
	parent   string  // la propiedad de la misma capa que la lleva (options.parent: van juntas)
	clock    *animClock
}

// animClock es por dónde va una animación (o varias que van juntas): los scripts la paran y la ponen en marcha
// (getAnimation). Las que empiezan en pausa («startpaused») esperan en su primer fotograma.
type animClock struct {
	playing bool
	t0      float64 // segundo de la escena en que estaba en su comienzo (si está en marcha)
	pos     float64 // segundos desde su comienzo (si está parada)
}

// seconds da cuántos segundos de la animación van en el segundo t de la escena.
func (a *animation) seconds(t float64) float64 {
	if a.clock == nil {
		return t
	}
	if a.clock.playing {
		return max(t-a.clock.t0, 0)
	}
	return a.clock.pos
}

// finished dice si una animación de una sola vez ya llegó al final.
func (a *animation) finished(t float64) bool {
	return a.mode == "single" && a.seconds(t)*a.fps >= a.length
}

// play la pone en marcha donde estaba (desde el principio si ya había acabado).
func (a *animation) play(t float64) {
	c := a.clock
	if c.playing && !a.finished(t) {
		return
	}
	pos := a.seconds(t)
	if a.finished(t) {
		pos = 0
	}
	c.playing, c.t0 = true, t-pos
}

// pause la deja donde va; stop, en su comienzo.
func (a *animation) pause(t float64) { a.clock.pos, a.clock.playing = a.seconds(t), false }
func (a *animation) stop()           { a.clock.pos, a.clock.playing = 0, false }

// setFrame la lleva a ese fotograma (sigue en marcha si lo estaba).
func (a *animation) setFrame(t, frame float64) {
	sec := max(frame, 0) / a.fps
	if a.clock.playing {
		a.clock.t0 = t - sec
	} else {
		a.clock.pos = sec
	}
}

// frame es el fotograma que toca en el segundo t de la escena.
func (a *animation) frame(t float64) float64 {
	f := a.seconds(t) * a.fps
	switch a.mode {
	case "mirror":
		f = math.Mod(f, 2*a.length)
		if f > a.length {
			f = 2*a.length - f
		}
	case "single":
		f = min(f, a.length)
	default:
		f = math.Mod(f, a.length)
	}
	return f
}

// animatedProps son las propiedades de una capa que pueden llevar animación (con su nombre en la escena).
func (o *object) animatedProps() map[string]*prop {
	return map[string]*prop{"origin": &o.origin, "scale": &o.scale, "angles": &o.angles, "alpha": &o.alpha,
		"color": &o.color, "brightness": &o.brightness}
}

// linkAnimations hace que las animaciones que van juntas (options.parent) compartan reloj.
func (o *object) linkAnimations() {
	props := o.animatedProps()
	for _, p := range props {
		if p.anim == nil || p.anim.parent == "" {
			continue
		}
		if parent := props[p.anim.parent]; parent != nil && parent.anim != nil {
			p.anim.clock = parent.anim.clock
		}
	}
}

type keyframe struct {
	Frame float64 `json:"frame"`
	Value float64 `json:"value"`
}

func constProp(v ...float64) prop { return prop{base: v} }

// parseProp lee «1 2 3», 1, true o {"value": …, "animation": …}. def son los valores si falta.
func parseProp(raw json.RawMessage, def ...float64) prop {
	p := prop{base: def}
	if len(raw) == 0 || string(raw) == "null" {
		return p
	}
	var v any
	if json.Unmarshal(raw, &v) != nil {
		return p
	}
	return propOf(v, def...)
}

// propOf es parseProp con el JSON ya leído.
func propOf(v any, def ...float64) prop {
	p := prop{base: def}
	if f := floats(v); len(f) > 0 {
		p.base = fill(f, def)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return p
	}
	a, ok := m["animation"].(map[string]any)
	if !ok {
		return p
	}
	an := &animation{fps: 30, mode: "loop", clock: &animClock{playing: true}}
	an.relative, _ = a["relative"].(bool)
	if o, ok := a["options"].(map[string]any); ok {
		if f := number(o["fps"]); f > 0 {
			an.fps = f
		}
		an.length = number(o["length"])
		if s, ok := o["mode"].(string); ok {
			an.mode = s
		}
		an.name, _ = o["name"].(string)
		if p, ok := o["parent"].(map[string]any); ok {
			an.parent, _ = p["key"].(string)
		}
		if b, _ := o["startpaused"].(bool); b {
			an.clock.playing = false
		}
	}
	for i := 0; ; i++ {
		list, ok := a[fmt.Sprintf("c%d", i)].([]any)
		if !ok {
			break
		}
		var ks []keyframe
		for _, k := range list {
			if km, ok := k.(map[string]any); ok {
				ks = append(ks, keyframe{Frame: number(km["frame"]), Value: number(km["value"])})
			}
		}
		slices.SortFunc(ks, func(a, b keyframe) int { return int(math.Copysign(1, a.Frame-b.Frame)) })
		an.channels = append(an.channels, ks)
	}
	if len(an.channels) > 0 && an.length > 0 {
		p.anim = an
	}
	return p
}

func fill(v, def []float64) []float64 {
	if len(v) >= len(def) {
		return v
	}
	out := slices.Clone(def)
	copy(out, v)
	return out
}

// at da el valor en el segundo t.
func (p prop) at(t float64) []float64 {
	if p.over != nil {
		return p.over
	}
	if p.anim == nil {
		return p.base
	}
	a := p.anim
	f := a.frame(t)
	out := slices.Clone(p.base)
	for i, ks := range a.channels {
		if i >= len(out) || len(ks) == 0 {
			continue
		}
		if v := interpolate(ks, f); a.relative {
			out[i] += v
		} else {
			out[i] = v
		}
	}
	return out
}

// interpolate es lineal entre fotogramas clave (las curvas del editor se aproximan con rectas).
func interpolate(ks []keyframe, f float64) float64 {
	if f <= ks[0].Frame {
		return ks[0].Value
	}
	for i := 1; i < len(ks); i++ {
		if f <= ks[i].Frame {
			a, b := ks[i-1], ks[i]
			if b.Frame == a.Frame {
				return b.Value
			}
			return a.Value + (b.Value-a.Value)*(f-a.Frame)/(b.Frame-a.Frame)
		}
	}
	return ks[len(ks)-1].Value
}
