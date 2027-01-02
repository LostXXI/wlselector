// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package wayfire habla con Wayfire por su canal de control (los complementos «ipc» e «ipc-rules»): un socket Unix
// donde cada mensaje es su largo (u32, little endian) y un JSON {"method": …, "data": …}. Sirve para saber dónde está
// el ratón sin poner nada encima del escritorio: la capa transparente del ratón (ver internal/wl) se queda los clics
// de lo que haya debajo, como los iconos de pcmanfm-qt.
package wayfire

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/LostXXI/wlselector/internal/jsonv"
)

// Socket es el canal de control de la sesión: el de $WAYFIRE_SOCKET o, si no está (un programa lanzado con otro
// entorno), el de la pantalla de Wayland en $XDG_RUNTIME_DIR. "" si no hay.
func Socket() string {
	if s := os.Getenv("WAYFIRE_SOCKET"); s != "" {
		return s
	}
	run, display := os.Getenv("XDG_RUNTIME_DIR"), os.Getenv("WAYLAND_DISPLAY")
	if run == "" || display == "" {
		return ""
	}
	if m, _ := filepath.Glob(filepath.Join(run, "wayfire-"+display+"-*.socket")); len(m) > 0 {
		return m[0]
	}
	return ""
}

// Client es una conexión con el canal de control.
type Client struct {
	conn net.Conn
}

// Dial abre el canal de control de la sesión.
func Dial() (*Client, error) {
	s := Socket()
	if s == "" {
		return nil, errors.New("Wayfire no tiene el canal de control (complemento «ipc»)")
	}
	conn, err := net.DialTimeout("unix", s, time.Second)
	if err != nil {
		return nil, err
	}
	return &Client{conn: conn}, nil
}

func (c *Client) Close() {
	if c != nil {
		c.conn.Close()
	}
}

// Call pide method y da la respuesta (error si Wayfire la da: no tiene ese complemento, por ejemplo).
func (c *Client) Call(method string, data any) (jsonv.V, error) {
	if data == nil {
		data = struct{}{}
	}
	msg, err := json.Marshal(map[string]any{"method": method, "data": data})
	if err != nil {
		return jsonv.V{}, err
	}
	c.conn.SetDeadline(time.Now().Add(time.Second))
	if _, err := c.conn.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(msg)))); err != nil {
		return jsonv.V{}, err
	}
	if _, err := c.conn.Write(msg); err != nil {
		return jsonv.V{}, err
	}
	var size [4]byte
	if _, err := io.ReadFull(c.conn, size[:]); err != nil {
		return jsonv.V{}, err
	}
	n := binary.LittleEndian.Uint32(size[:])
	if n > 64<<20 {
		return jsonv.V{}, errors.New("respuesta de Wayfire demasiado grande")
	}
	body := make([]byte, n)
	if _, err := io.ReadFull(c.conn, body); err != nil {
		return jsonv.V{}, err
	}
	v, ok := jsonv.Parse(body)
	if !ok {
		return jsonv.V{}, errors.New("respuesta de Wayfire ilegible")
	}
	if e, ok := v.Get("error").Str(); ok {
		return v, fmt.Errorf("Wayfire: %s", e)
	}
	return v, nil
}

// rect es un rectángulo en píxeles.
type rect struct{ x, y, w, h float64 }

func (r rect) has(x, y float64) bool { return x >= r.x && y >= r.y && x < r.x+r.w && y < r.y+r.h }

func rectOf(g jsonv.V) rect {
	return rect{g.Get("x").NumOr(0), g.Get("y").NumOr(0), g.Get("width").NumOr(0), g.Get("height").NumOr(0)}
}

// Pointer sigue el ratón sobre una pantalla preguntándole a Wayfire. Se pregunta aparte, pointerEvery, y At da lo
// último que se supo: así quien dibuja no espera a Wayfire en cada fotograma, y el ratón se lee más a menudo que
// los fotogramas (se mueve fluido).
type Pointer struct {
	mu      sync.Mutex // lo que se supo (x…free, err)
	x, y    float64
	in      bool
	free    bool
	err     error
	ask     sync.Mutex // preguntar (una pregunta cada vez por la conexión)
	c       *Client
	output  string
	screen  rect   // la pantalla en el escritorio
	windows []rect // lo que tapa el escritorio en esa pantalla (en sus coordenadas)
	asked   time.Time
	done    chan struct{}
	once    sync.Once
	wanted  time.Time // la última vez que alguien preguntó (At)
	moved   time.Time // la última vez que se movió
}

// windowsEvery es cada cuánto se vuelve a mirar qué ventanas hay. El ratón se pregunta cada pointerFast mientras se
// mueve (125 veces por segundo: más que los fotogramas) y cada pointerSlow quieto; si nadie lo pide (la escena está
// en pausa), cada pointerIdle.
const (
	windowsEvery = 250 * time.Millisecond
	pointerFast  = 8 * time.Millisecond
	pointerSlow  = 33 * time.Millisecond
	pointerIdle  = 250 * time.Millisecond
	movingFor    = time.Second
)

// WatchPointer empieza a seguir el ratón sobre la pantalla con ese nombre (la de wlr-randr). Error si Wayfire no da
// la posición del ratón (sin el complemento «ipc-rules») o no tiene esa pantalla.
func WatchPointer(output string) (*Pointer, error) {
	p, err := watchPointer(output)
	if err != nil {
		return nil, err
	}
	go p.follow()
	return p, nil
}

// follow pregunta por el ratón (más a menudo mientras se mueve) hasta que se cierre o falle.
func (p *Pointer) follow() {
	for {
		select {
		case <-p.done:
			return
		case <-time.After(p.every(time.Now())):
			if p.read() != nil {
				return
			}
		}
	}
}

// every es cuánto esperar para volver a preguntar.
func (p *Pointer) every(now time.Time) time.Duration {
	p.mu.Lock()
	defer p.mu.Unlock()
	switch {
	case now.Sub(p.wanted) > pointerIdle:
		return pointerIdle
	case now.Sub(p.moved) < movingFor:
		return pointerFast
	}
	return pointerSlow
}

func watchPointer(output string) (*Pointer, error) {
	c, err := Dial()
	if err != nil {
		return nil, err
	}
	p := &Pointer{c: c, output: output, done: make(chan struct{})}
	outs, err := c.Call("window-rules/list-outputs", nil)
	if err == nil {
		err = fmt.Errorf("Wayfire no tiene la pantalla %s", output)
		for _, o := range outs.List() {
			if name, _ := o.Get("name").Str(); name == output {
				p.screen, err = rectOf(o.Get("geometry")), nil
			}
		}
	}
	if err == nil {
		_, err = c.Call("window-rules/get_cursor_position", nil)
	}
	if err != nil {
		c.Close()
		return nil, err
	}
	p.read()
	return p, nil
}

// At es la posición del ratón en la pantalla (0–1, 0 arriba a la izquierda), si está en ella y si está sobre el
// escritorio (no encima de una ventana ni de un panel): lo último que se supo.
func (p *Pointer) At() (x, y float64, in, free bool) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.wanted = time.Now()
	return p.x, p.y, p.in, p.free
}

// read le pregunta a Wayfire y lo apunta para At.
func (p *Pointer) read() error {
	x, y, in, free, err := p.locate()
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		p.err, p.x, p.y, p.in, p.free = err, 0, 0, false, false
		return err
	}
	if x != p.x || y != p.y || in != p.in {
		p.moved = time.Now()
	}
	p.x, p.y, p.in, p.free = x, y, in, free
	return nil
}

// locate pregunta dónde está el ratón.
func (p *Pointer) locate() (x, y float64, in, free bool, err error) {
	p.ask.Lock()
	defer p.ask.Unlock()
	v, err := p.c.Call("window-rules/get_cursor_position", nil)
	if err != nil {
		return 0, 0, false, false, err
	}
	cx, cy := v.Get("pos", "x").NumOr(-1)-p.screen.x, v.Get("pos", "y").NumOr(-1)-p.screen.y
	if p.screen.w <= 0 || p.screen.h <= 0 || !(rect{0, 0, p.screen.w, p.screen.h}).has(cx, cy) {
		return 0, 0, false, false, nil
	}
	if time.Since(p.asked) >= windowsEvery {
		p.asked = time.Now()
		if views, err := p.c.Call("window-rules/list-views", nil); err == nil {
			p.windows = covering(views, p.output)
		}
	}
	free = true
	for _, w := range p.windows {
		if w.has(cx, cy) {
			free = false
			break
		}
	}
	return cx / p.screen.w, cy / p.screen.h, true, free, nil
}

// covering son las ventanas y paneles a la vista en esa pantalla (no los fondos: el de WLSelector, el escritorio de
// pcmanfm-qt…), en coordenadas de la pantalla. Las de otros escritorios virtuales quedan fuera de ella.
func covering(views jsonv.V, output string) []rect {
	var out []rect
	for _, v := range views.List() {
		layer, _ := v.Get("layer").Str()
		if name, _ := v.Get("output-name").Str(); name != output || !v.Get("mapped").BoolOr(false) ||
			v.Get("minimized").BoolOr(false) || layer == "background" || layer == "none" || layer == "unmanaged" {
			continue
		}
		if r := rectOf(v.Get("geometry")); r.w > 0 && r.h > 0 {
			out = append(out, r)
		}
	}
	return out
}

// Err es por qué se cortó (nil mientras sigue).
func (p *Pointer) Err() error {
	if p == nil {
		return nil
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err
}

func (p *Pointer) Close() {
	if p != nil {
		p.once.Do(func() { close(p.done) })
		p.ask.Lock() // que no se cierre a media pregunta
		p.c.Close()
		p.ask.Unlock()
	}
}

// Window es una ventana normal (no un panel ni un fondo) según Wayfire.
type Window struct {
	Name   string // su programa (app-id) o, si no lo dice, su título
	Output string
	Big    bool // maximizada o a pantalla completa
	Active bool // la que tiene el foco
	Shown  bool // a la vista: en el escritorio virtual que enseña su pantalla, y no minimizada
}

// Windows son las ventanas de la sesión y si se ven. lswt (la lista de ventanas de wlroots) no dice en qué
// escritorio virtual está cada una: una ventana maximizada en otro pausaría el fondo aunque no se vea.
func Windows() ([]Window, error) {
	c, err := Dial()
	if err != nil {
		return nil, err
	}
	defer c.Close()
	outputs, err := c.Call("window-rules/list-outputs", nil)
	if err != nil {
		return nil, err
	}
	views, err := c.Call("window-rules/list-views", nil)
	if err != nil {
		return nil, err
	}
	return windows(outputs, views), nil
}

// tiledAll es «tiled-edges» con los cuatro bordes pegados: maximizada.
const tiledAll = 15

// windows lee las ventanas de list-views con las pantallas de list-outputs. La geometría de una ventana va en
// coordenadas de su pantalla, contando desde el escritorio virtual a la vista: las de los otros quedan fuera.
func windows(outputs, views jsonv.V) []Window {
	type screen struct {
		size rect
		wset float64
	}
	screens := map[string]screen{}
	for _, o := range outputs.List() {
		if name, ok := o.Get("name").Str(); ok {
			g := rectOf(o.Get("geometry"))
			screens[name] = screen{rect{0, 0, g.w, g.h}, o.Get("wset-index").NumOr(-1)}
		}
	}
	var out []Window
	for _, v := range views.List() {
		if t, _ := v.Get("type").Str(); t != "toplevel" || !v.Get("mapped").BoolOr(false) {
			continue
		}
		name, _ := v.Get("output-name").Str()
		w := Window{
			Name:   v.Get("app-id").StrOr(""),
			Output: name,
			Big:    v.Get("fullscreen").BoolOr(false) || int(v.Get("tiled-edges").NumOr(0))&tiledAll == tiledAll,
			Active: v.Get("activated").BoolOr(false),
		}
		if s, ok := screens[name]; ok && !v.Get("minimized").BoolOr(false) {
			g := rectOf(v.Get("geometry"))
			sameSet := s.wset < 0 || v.Get("wset-index").NumOr(s.wset) == s.wset
			w.Shown = sameSet && g.w > 0 && g.h > 0 && g.x < s.size.w && g.y < s.size.h && g.x+g.w > 0 && g.y+g.h > 0
		}
		if w.Name == "" {
			w.Name = v.Get("title").StrOr("")
		}
		out = append(out, w)
	}
	return out
}
