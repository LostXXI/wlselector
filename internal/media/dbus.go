// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package media

// Un cliente mínimo del bus de sesión de D-Bus: lo justo para leer los reproductores (MPRIS) y, en las pruebas, hacer
// de uno. Escrito a partir de la especificación (https://dbus.freedesktop.org/doc/dbus-specification.html): mensajes
// en el orden de bytes de la máquina que los manda, autenticación EXTERNAL, tipos básicos, arreglos, diccionarios,
// estructuras y variantes.

import (
	"bufio"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"maps"
	"math"
	"net"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// objectPath y signature son los tipos «o» y «g» (al leer se devuelven como string).
type (
	objectPath string
	signature  string
)

const (
	msgCall   = 1
	msgReturn = 2
	msgError  = 3
	msgSignal = 4
)

type message struct {
	typ     byte
	flags   byte
	serial  uint32
	path    string
	iface   string
	member  string
	errName string
	replyTo uint32
	dest    string
	sender  string
	sig     string
	body    []any
}

// conn es una conexión al bus. Un hilo lee todo lo que llega: las respuestas van a quien las espera y las señales (y
// las llamadas, si hacemos de servicio) a una cola sin límite, para que leerlas nunca bloquee una llamada.
type conn struct {
	c      net.Conn
	wmu    sync.Mutex
	serial atomic.Uint32
	name   string // el nombre único que dio el bus (:1.42)

	mu     sync.Mutex
	waits  map[uint32]chan *message
	queue  []*message // señales y llamadas que llegaron
	notify chan struct{}
	done   chan struct{}
	err    error
}

// sessionAddress es la dirección del bus de sesión.
func sessionAddress() string {
	if a := os.Getenv("DBUS_SESSION_BUS_ADDRESS"); a != "" {
		return a
	}
	if d := os.Getenv("XDG_RUNTIME_DIR"); d != "" {
		return "unix:path=" + d + "/bus"
	}
	return ""
}

// dial se conecta al bus de esa dirección («unix:path=…» o «unix:abstract=…»; varias separadas por «;»), se
// autentica y se presenta (Hello).
func dial(address string) (*conn, error) {
	if address == "" {
		return nil, errors.New("no hay bus de sesión de D-Bus")
	}
	last := errors.New("dirección de D-Bus sin transporte unix")
	for _, a := range strings.Split(address, ";") {
		rest, ok := strings.CutPrefix(a, "unix:")
		if !ok {
			continue
		}
		kv := map[string]string{}
		for _, p := range strings.Split(rest, ",") {
			if k, v, ok := strings.Cut(p, "="); ok {
				kv[k] = unescapeAddress(v)
			}
		}
		target := kv["path"]
		if target == "" && kv["abstract"] != "" {
			target = "@" + kv["abstract"]
		}
		if target == "" {
			continue
		}
		nc, err := net.DialTimeout("unix", target, 2*time.Second)
		if err != nil {
			last = err
			continue
		}
		c, err := start(nc)
		if err != nil {
			nc.Close()
			last = err
			continue
		}
		return c, nil
	}
	return nil, last
}

func unescapeAddress(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '%' && i+2 < len(s) {
			if v, err := strconv.ParseUint(s[i+1:i+3], 16, 8); err == nil {
				b.WriteByte(byte(v))
				i += 2
				continue
			}
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

func start(nc net.Conn) (*conn, error) {
	nc.SetDeadline(time.Now().Add(3 * time.Second))
	uid := hex.EncodeToString([]byte(strconv.Itoa(os.Getuid())))
	if _, err := nc.Write([]byte("\x00AUTH EXTERNAL " + uid + "\r\n")); err != nil {
		return nil, err
	}
	// la respuesta se lee de byte en byte: lo que venga después de BEGIN ya son mensajes
	var line []byte
	one := make([]byte, 1)
	for len(line) < 512 {
		if _, err := nc.Read(one); err != nil {
			return nil, err
		}
		line = append(line, one[0])
		if one[0] == '\n' {
			break
		}
	}
	if !strings.HasPrefix(string(line), "OK ") {
		return nil, fmt.Errorf("D-Bus no aceptó la autenticación: %q", strings.TrimSpace(string(line)))
	}
	if _, err := nc.Write([]byte("BEGIN\r\n")); err != nil {
		return nil, err
	}
	nc.SetDeadline(time.Time{})
	c := &conn{c: nc, waits: map[uint32]chan *message{}, notify: make(chan struct{}, 1), done: make(chan struct{})}
	go c.read()
	r, err := c.call("org.freedesktop.DBus", "/org/freedesktop/DBus", "org.freedesktop.DBus", "Hello", "")
	if err != nil {
		c.close()
		return nil, err
	}
	if len(r.body) > 0 {
		c.name, _ = r.body[0].(string)
	}
	return c, nil
}

func (c *conn) close() {
	c.c.Close()
	<-c.done
}

// read reparte lo que llega hasta que se cierra la conexión.
func (c *conn) read() {
	r := bufio.NewReader(c.c)
	var err error
	for {
		var m *message
		if m, err = readMessage(r); err != nil {
			break
		}
		switch m.typ {
		case msgReturn, msgError:
			c.mu.Lock()
			ch := c.waits[m.replyTo]
			delete(c.waits, m.replyTo)
			c.mu.Unlock()
			if ch != nil {
				ch <- m
			}
		case msgSignal, msgCall:
			c.mu.Lock()
			c.queue = append(c.queue, m)
			c.mu.Unlock()
			select {
			case c.notify <- struct{}{}:
			default:
			}
		}
	}
	c.mu.Lock()
	c.err = err
	for k, ch := range c.waits {
		close(ch)
		delete(c.waits, k)
	}
	c.mu.Unlock()
	close(c.done)
}

// take saca lo que hay en la cola de señales y llamadas.
func (c *conn) take() []*message {
	c.mu.Lock()
	defer c.mu.Unlock()
	q := c.queue
	c.queue = nil
	return q
}

func (c *conn) send(m *message) (uint32, error) {
	m.serial = c.serial.Add(1)
	b, err := m.encode()
	if err != nil {
		return 0, err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	c.c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err = c.c.Write(b)
	return m.serial, err
}

// call llama a un método y espera la respuesta (2 s como mucho).
func (c *conn) call(dest, path, iface, member, sig string, args ...any) (*message, error) {
	m := &message{typ: msgCall, dest: dest, path: path, iface: iface, member: member, sig: sig, body: args}
	ch := make(chan *message, 1)
	m.serial = c.serial.Add(1)
	c.mu.Lock()
	if c.err != nil {
		c.mu.Unlock()
		return nil, c.err
	}
	c.waits[m.serial] = ch
	c.mu.Unlock()
	if err := c.write(m); err != nil {
		c.forget(m.serial)
		return nil, err
	}
	select {
	case r, ok := <-ch:
		if !ok {
			return nil, errors.New("se cerró la conexión con D-Bus")
		}
		if r.typ == msgError {
			return nil, replyError(r)
		}
		return r, nil
	case <-time.After(2 * time.Second):
		c.forget(m.serial)
		return nil, fmt.Errorf("%s.%s no respondió", iface, member)
	}
}

// write manda un mensaje (con 2 s como mucho para escribirlo).
func (c *conn) write(m *message) error {
	b, err := m.encode()
	if err != nil {
		return err
	}
	c.wmu.Lock()
	defer c.wmu.Unlock()
	c.c.SetWriteDeadline(time.Now().Add(2 * time.Second))
	_, err = c.c.Write(b)
	return err
}

// forget deja de esperar la respuesta a ese mensaje.
func (c *conn) forget(serial uint32) {
	c.mu.Lock()
	delete(c.waits, serial)
	c.mu.Unlock()
}

// replyError es el error que devolvió una llamada: su nombre y, si lo trae, su mensaje.
func replyError(r *message) error {
	text := r.errName
	if len(r.body) > 0 {
		if s, ok := r.body[0].(string); ok {
			text += ": " + s
		}
	}
	return errors.New(text)
}

// ── Mensajes ────────────────────────────────────────────────────────────────

const maxMessage = 32 << 20

func readMessage(r io.Reader) (*message, error) {
	head := make([]byte, 16)
	if _, err := io.ReadFull(r, head); err != nil {
		return nil, err
	}
	var order binary.ByteOrder
	switch head[0] {
	case 'l':
		order = binary.LittleEndian
	case 'B':
		order = binary.BigEndian
	default:
		return nil, fmt.Errorf("mensaje de D-Bus con orden de bytes desconocido %q", head[0])
	}
	bodyLen, fieldsLen := order.Uint32(head[4:]), order.Uint32(head[12:])
	if bodyLen > maxMessage || fieldsLen > maxMessage {
		return nil, errors.New("mensaje de D-Bus demasiado grande")
	}
	headerEnd := pad8(16 + int(fieldsLen))
	full := make([]byte, headerEnd+int(bodyLen))
	copy(full, head)
	if _, err := io.ReadFull(r, full[16:]); err != nil {
		return nil, err
	}
	m := &message{typ: head[1], flags: head[2], serial: order.Uint32(head[8:])}
	d := &decoder{b: full, off: 12, order: order}
	fields, err := d.decode("a(yv)")
	if err != nil {
		return nil, err
	}
	list, _ := fields.([]any)
	for _, f := range list {
		st, _ := f.([]any)
		if len(st) != 2 {
			continue
		}
		code, _ := st[0].(byte)
		switch v := st[1].(type) {
		case string:
			switch code {
			case 1:
				m.path = v
			case 2:
				m.iface = v
			case 3:
				m.member = v
			case 4:
				m.errName = v
			case 6:
				m.dest = v
			case 7:
				m.sender = v
			case 8:
				m.sig = v
			}
		case uint32:
			if code == 5 {
				m.replyTo = v
			}
		}
	}
	d.off = headerEnd
	for rest := m.sig; rest != ""; {
		var one string
		if one, rest, err = nextType(rest); err != nil {
			return nil, err
		}
		v, err := d.decode(one)
		if err != nil {
			return nil, err
		}
		m.body = append(m.body, v)
	}
	return m, nil
}

func pad8(n int) int { return (n + 7) &^ 7 }

func (m *message) encode() ([]byte, error) {
	body := &encoder{}
	for rest, i := m.sig, 0; rest != ""; i++ {
		one, r, err := nextType(rest)
		if err != nil {
			return nil, err
		}
		rest = r
		if i >= len(m.body) {
			return nil, errors.New("faltan argumentos para la firma " + m.sig)
		}
		if err := body.encode(one, m.body[i]); err != nil {
			return nil, err
		}
	}
	var fields []any
	add := func(code byte, v any) { fields = append(fields, []any{code, v}) }
	if m.path != "" {
		add(1, objectPath(m.path))
	}
	if m.iface != "" {
		add(2, m.iface)
	}
	if m.member != "" {
		add(3, m.member)
	}
	if m.errName != "" {
		add(4, m.errName)
	}
	if m.replyTo != 0 {
		add(5, m.replyTo)
	}
	if m.dest != "" {
		add(6, m.dest)
	}
	if m.sig != "" {
		add(8, signature(m.sig))
	}
	h := &encoder{}
	h.b = append(h.b, 'l', m.typ, m.flags, 1)
	h.b = binary.LittleEndian.AppendUint32(h.b, uint32(len(body.b)))
	h.b = binary.LittleEndian.AppendUint32(h.b, m.serial)
	if err := h.encode("a(yv)", fields); err != nil {
		return nil, err
	}
	h.align(8)
	return append(h.b, body.b...), nil
}

// nextType separa el primer tipo completo de una firma.
func nextType(sig string) (string, string, error) {
	if sig == "" {
		return "", "", errors.New("firma vacía")
	}
	switch sig[0] {
	case 'a':
		inner, rest, err := nextType(sig[1:])
		return "a" + inner, rest, err
	case '(', '{':
		return nextGroup(sig)
	}
	if !strings.ContainsRune("ybnqiuxtdsoghv", rune(sig[0])) {
		return "", "", fmt.Errorf("tipo de D-Bus desconocido %q", sig[0])
	}
	return sig[:1], sig[1:], nil
}

// nextGroup separa el primer tipo de una firma que empieza por una estructura «(…)» o un par de diccionario «{…}».
func nextGroup(sig string) (string, string, error) {
	closer := map[byte]byte{'(': ')', '{': '}'}[sig[0]]
	depth := 0
	for i := 0; i < len(sig); i++ {
		switch sig[i] {
		case '(', '{':
			depth++
		case ')', '}':
			if depth--; depth > 0 {
				continue
			}
			if sig[i] != closer {
				return "", "", errors.New("firma mal cerrada: " + sig)
			}
			return sig[:i+1], sig[i+1:], nil
		}
	}
	return "", "", errors.New("firma sin cerrar: " + sig)
}

// splitTypes separa una lista de tipos completos («sv» → s, v).
func splitTypes(sig string) ([]string, error) {
	var out []string
	for sig != "" {
		one, rest, err := nextType(sig)
		if err != nil {
			return nil, err
		}
		out = append(out, one)
		sig = rest
	}
	return out, nil
}

func alignOf(t byte) int {
	switch t {
	case 'n', 'q':
		return 2
	case 'b', 'i', 'u', 'h', 's', 'o', 'a':
		return 4
	case 'x', 't', 'd', '(', '{':
		return 8
	}
	return 1
}

// ── Escribir ────────────────────────────────────────────────────────────────

type encoder struct{ b []byte }

func (e *encoder) align(n int) {
	for len(e.b)%n != 0 {
		e.b = append(e.b, 0)
	}
}

// sigOf da la firma con que se escribe un valor de Go dentro de una variante.
func sigOf(v any) (string, error) {
	switch x := v.(type) {
	case string:
		return "s", nil
	case objectPath:
		return "o", nil
	case signature:
		return "g", nil
	case bool:
		return "b", nil
	case byte:
		return "y", nil
	case int32:
		return "i", nil
	case uint32:
		return "u", nil
	case int64, int:
		return "x", nil
	case uint64:
		return "t", nil
	case float64:
		return "d", nil
	case []string:
		return "as", nil
	case map[string]any:
		return "a{sv}", nil
	case []any:
		return "av", nil
	default:
		return "", fmt.Errorf("no sé escribir %T en D-Bus", x)
	}
}

func (e *encoder) encode(sig string, v any) error {
	switch sig[0] {
	case 'y', 'b', 'i', 'u', 'h', 'x', 't', 'd':
		n, ok := numberBits(sig[0], v)
		if !ok {
			return badValue(sig, v)
		}
		e.putNumber(sig[0], n)
	case 's', 'o', 'g':
		s, ok := textOf(sig[0], v)
		if !ok {
			return badValue(sig, v)
		}
		e.putText(sig[0], s)
	case 'v':
		s, err := sigOf(v)
		if err != nil {
			return err
		}
		e.putText('g', s)
		return e.encode(s, v)
	case '(':
		return e.structure(sig, v)
	case 'a':
		return e.array(sig, v)
	default:
		return fmt.Errorf("tipo de D-Bus desconocido %q", sig[0])
	}
	return nil
}

// numberSize es lo que ocupa (y a lo que se alinea) cada tipo de número de D-Bus.
var numberSize = map[byte]int{'y': 1, 'n': 2, 'q': 2, 'b': 4, 'i': 4, 'u': 4, 'h': 4, 'x': 8, 't': 8, 'd': 8}

// badValue es el error de un valor de Go que no vale para ese tipo de D-Bus.
func badValue(sig string, v any) error {
	return fmt.Errorf("valor %T para el tipo %s de D-Bus", v, sig)
}

// numberBits da los bits de un número o booleano, si su tipo de Go vale para el tipo t de D-Bus.
func numberBits(t byte, v any) (uint64, bool) {
	switch x := v.(type) {
	case byte:
		return uint64(x), t == 'y'
	case bool:
		if x {
			return 1, t == 'b'
		}
		return 0, t == 'b'
	case int32:
		return uint64(uint32(x)), t == 'i' || t == 'u' || t == 'h'
	case uint32:
		return uint64(x), t == 'i' || t == 'u' || t == 'h'
	case int64:
		return uint64(x), t == 'x' || t == 't'
	case int:
		return uint64(x), t == 'x' || t == 't'
	case uint64:
		return x, t == 'x' || t == 't'
	case float64:
		return math.Float64bits(x), t == 'd'
	}
	return 0, false
}

// putNumber escribe un número de 1, 4 u 8 bytes, alineado a su tamaño.
func (e *encoder) putNumber(t byte, n uint64) {
	size := numberSize[t]
	e.align(size)
	switch size {
	case 1:
		e.b = append(e.b, byte(n))
	case 4:
		e.b = binary.LittleEndian.AppendUint32(e.b, uint32(n))
	default:
		e.b = binary.LittleEndian.AppendUint64(e.b, n)
	}
}

// textOf da el texto de una cadena, una ruta de objeto o una firma, si su tipo de Go vale para el tipo t de D-Bus.
func textOf(t byte, v any) (string, bool) {
	switch x := v.(type) {
	case string:
		return x, true
	case objectPath:
		return string(x), t != 'g'
	case signature:
		return string(x), t == 'g'
	}
	return "", false
}

// putText escribe un texto con su largo delante (un byte en las firmas, cuatro en lo demás) y un 0 al final.
func (e *encoder) putText(t byte, s string) {
	if t == 'g' {
		e.b = append(e.b, byte(len(s)))
	} else {
		e.align(4)
		e.b = binary.LittleEndian.AppendUint32(e.b, uint32(len(s)))
	}
	e.b = append(append(e.b, s...), 0)
}

// structure escribe una estructura «(…)» a partir de sus campos ([]any).
func (e *encoder) structure(sig string, v any) error {
	fields, ok := v.([]any)
	if !ok {
		return badValue(sig, v)
	}
	types, err := splitTypes(sig[1 : len(sig)-1])
	if err != nil {
		return err
	}
	if len(types) != len(fields) {
		return badValue(sig, v)
	}
	e.align(8)
	for i, t := range types {
		if err := e.encode(t, fields[i]); err != nil {
			return err
		}
	}
	return nil
}

// array escribe un arreglo «a…»: su largo en bytes y, alineados, sus elementos.
func (e *encoder) array(sig string, v any) error {
	elem := sig[1:]
	e.align(4)
	at := len(e.b)
	e.b = append(e.b, 0, 0, 0, 0)
	e.align(alignOf(elem[0]))
	begin := len(e.b)
	var err error
	if elem[0] == '{' {
		err = e.dict(sig, elem, v)
	} else {
		err = e.list(sig, elem, v)
	}
	if err != nil {
		return err
	}
	binary.LittleEndian.PutUint32(e.b[at:], uint32(len(e.b)-begin))
	return nil
}

// dict escribe los pares de un diccionario «{kv}», con las claves en orden.
func (e *encoder) dict(sig, elem string, v any) error {
	kv, err := splitTypes(elem[1 : len(elem)-1])
	if err != nil || len(kv) != 2 {
		return fmt.Errorf("diccionario de D-Bus mal escrito: %s", sig)
	}
	m, ok := v.(map[string]any)
	if !ok {
		return badValue(sig, v)
	}
	for _, k := range slices.Sorted(maps.Keys(m)) {
		e.align(8)
		if err := e.encode(kv[0], k); err != nil {
			return err
		}
		if err := e.encode(kv[1], m[k]); err != nil {
			return err
		}
	}
	return nil
}

// list escribe los elementos de un arreglo que no es un diccionario: []any, []string o []byte.
func (e *encoder) list(sig, elem string, v any) error {
	var items []any
	switch x := v.(type) {
	case []any:
		items = x
	case []string:
		items = toAny(x)
	case []byte:
		items = toAny(x)
	default:
		return badValue(sig, v)
	}
	for _, it := range items {
		if err := e.encode(elem, it); err != nil {
			return err
		}
	}
	return nil
}

// toAny pasa una lista de cualquier tipo a []any.
func toAny[T any](s []T) []any {
	out := make([]any, len(s))
	for i, x := range s {
		out[i] = x
	}
	return out
}

// ── Leer ────────────────────────────────────────────────────────────────────

type decoder struct {
	b     []byte
	off   int
	order binary.ByteOrder
	depth int
}

var errShort = errors.New("mensaje de D-Bus cortado")

func (d *decoder) align(n int) error {
	for d.off%n != 0 {
		d.off++
	}
	if d.off > len(d.b) {
		return errShort
	}
	return nil
}

func (d *decoder) take(n int) ([]byte, error) {
	if n < 0 || d.off+n > len(d.b) {
		return nil, errShort
	}
	b := d.b[d.off : d.off+n]
	d.off += n
	return b, nil
}

// decode lee un valor de un tipo completo: números como en Go (byte, int32, uint32, int64, uint64, float64), cadenas,
// rutas y firmas como string, «as» como []string, diccionarios como map[string]any (las claves que no son cadenas,
// en texto), estructuras y demás arreglos como []any, y las variantes como su valor.
func (d *decoder) decode(sig string) (any, error) {
	d.depth++
	defer func() { d.depth-- }()
	if d.depth > 64 {
		return nil, errors.New("mensaje de D-Bus demasiado anidado")
	}
	switch sig[0] {
	case 'y', 'n', 'q', 'b', 'i', 'u', 'h', 'x', 't', 'd':
		return d.number(sig[0])
	case 's', 'o', 'g':
		return d.text(sig[0])
	case 'v':
		return d.variant()
	case '(':
		return d.structure(sig)
	case 'a':
		return d.array(sig[1:])
	}
	return nil, fmt.Errorf("tipo de D-Bus desconocido %q", sig[0])
}

// fixed lee n bytes alineados a n (como van los números).
func (d *decoder) fixed(n int) ([]byte, error) {
	if err := d.align(n); err != nil {
		return nil, err
	}
	return d.take(n)
}

// number lee un número o un booleano: byte, int32 («n» e «i»), uint32 («q», «u» y «h»), int64, uint64, float64 o bool.
func (d *decoder) number(t byte) (any, error) {
	b, err := d.fixed(numberSize[t])
	if err != nil {
		return nil, err
	}
	switch t {
	case 'y':
		return b[0], nil
	case 'n':
		return int32(int16(d.order.Uint16(b))), nil
	case 'q':
		return uint32(d.order.Uint16(b)), nil
	case 'b':
		return d.order.Uint32(b) != 0, nil
	case 'i':
		return int32(d.order.Uint32(b)), nil
	case 'u', 'h':
		return d.order.Uint32(b), nil
	case 'x':
		return int64(d.order.Uint64(b)), nil
	case 'd':
		return math.Float64frombits(d.order.Uint64(b)), nil
	}
	return d.order.Uint64(b), nil // «t»
}

// text lee una cadena, una ruta de objeto o una firma (esta, con el largo en un byte).
func (d *decoder) text(t byte) (any, error) {
	size := 4
	if t == 'g' {
		size = 1
	}
	b, err := d.fixed(size)
	if err != nil {
		return nil, err
	}
	n := int(b[0])
	if size == 4 {
		n = int(d.order.Uint32(b))
	}
	s, err := d.take(n + 1) // con el 0 del final
	if err != nil {
		return nil, err
	}
	return string(s[:len(s)-1]), nil
}

// variant lee una variante: su firma y su valor.
func (d *decoder) variant() (any, error) {
	s, err := d.text('g')
	if err != nil {
		return nil, err
	}
	inner := s.(string)
	one, rest, err := nextType(inner)
	if err != nil || rest != "" {
		return nil, fmt.Errorf("variante de D-Bus con firma %q", inner)
	}
	return d.decode(one)
}

// structure lee una estructura «(…)» como []any.
func (d *decoder) structure(sig string) (any, error) {
	types, err := splitTypes(sig[1 : len(sig)-1])
	if err != nil {
		return nil, err
	}
	if err := d.align(8); err != nil {
		return nil, err
	}
	out := make([]any, 0, len(types))
	for _, t := range types {
		v, err := d.decode(t)
		if err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, nil
}

// array lee un arreglo de elem: los diccionarios como map[string]any, las cadenas y rutas como []string y lo demás
// como []any.
func (d *decoder) array(elem string) (any, error) {
	b, err := d.fixed(4)
	if err != nil {
		return nil, err
	}
	n := int(d.order.Uint32(b))
	if err := d.align(alignOf(elem[0])); err != nil {
		return nil, err
	}
	end := d.off + n
	if n > maxMessage || end > len(d.b) {
		return nil, errShort
	}
	switch {
	case elem[0] == '{':
		return d.dict(elem, end)
	case elem == "s" || elem == "o":
		return decodeUntil[string](d, elem, end)
	}
	return decodeUntil[any](d, elem, end)
}

// dict lee los pares «{kv}» de un diccionario hasta end. Las claves que no son cadenas se guardan en texto.
func (d *decoder) dict(elem string, end int) (map[string]any, error) {
	kv, err := splitTypes(elem[1 : len(elem)-1])
	if err != nil || len(kv) != 2 {
		return nil, fmt.Errorf("diccionario de D-Bus con firma %q", elem)
	}
	m := map[string]any{}
	for d.off < end {
		if err := d.align(8); err != nil {
			return nil, err
		}
		k, err := d.decode(kv[0])
		if err != nil {
			return nil, err
		}
		v, err := d.decode(kv[1])
		if err != nil {
			return nil, err
		}
		m[fmt.Sprint(k)] = v
	}
	return m, nil
}

// decodeUntil lee elementos de un tipo hasta end.
func decodeUntil[T any](d *decoder, elem string, end int) ([]T, error) {
	var out []T
	for d.off < end {
		v, err := d.decode(elem)
		if err != nil {
			return nil, err
		}
		out = append(out, v.(T))
	}
	return out, nil
}
