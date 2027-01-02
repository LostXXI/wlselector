// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"encoding/binary"
	"errors"
	"fmt"
	"image"
	"image/png"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/LostXXI/wlselector/internal/gpu"
)

// Modo en vivo: la escena se dibuja instante a instante (sin bucle) y cada fotograma se deja en memoria compartida
// para quien la muestra (el complemento de fondo de Plasma, la ventana de fondo de X11 o de Wayland). Sin copias por
// vídeo: el lector sube los píxeles tal cual a la gráfica.

// Live dibuja la escena en vivo.
type Live struct {
	s   *Scene
	ctx *glContext
	r   *renderer
	W   int
	H   int

	scriptsSeen, scriptsFollow bool // si los scripts leen el ratón (se mira una vez, ver FollowsPointer)

	// Leer el fotograma esperando a que la gráfica termine de dibujarlo (glReadPixels) cuesta procesador: el
	// controlador de NVIDIA espera dando vueltas (en una GTX 1050, 10 ms de procesador por fotograma en vez de 4).
	// Como en yuv.convert, la gráfica lo copia a uno de dos búferes y se entrega el del fotograma anterior.
	pbo   [2]uint32
	reads int  // fotogramas leídos así
	sync  bool // sin búferes: el controlador no tiene glMapBufferRange, o WLSELECTOR_SCENE_SYNC_READ
}

// NewLive prepara el dibujado en vivo a ese tamaño. Hay que usarlo desde el mismo hilo (queda fijo).
func (s *Scene) NewLive(w, h, fps int) (*Live, error) {
	o := Options{Width: w, Height: h, FPS: fps}.normalized()
	ctx, err := newContext()
	if err != nil {
		return nil, err
	}
	r, err := newRenderer(s, o.Width, o.Height, float64(o.FPS))
	if err != nil {
		ctx.close()
		return nil, err
	}
	r.live = true
	fmt.Fprintf(os.Stderr, "wlselector: la escena se dibuja con %s, a %d×%d y %d fps\n", ctx.Renderer, o.Width, o.Height, o.FPS)
	return &Live{s: s, ctx: ctx, r: r, W: o.Width, H: o.Height}, nil
}

// Draw dibuja el segundo t y deja los píxeles (BGRA, fila 0 arriba) en pix. BGRA es como Qt guarda las imágenes
// (Format_RGB32) y como las suben las gráficas: así el fondo de Plasma no tiene que convertir cada fotograma.
func (l *Live) Draw(t float64, pix []byte) {
	l.r.render(t)
	f := l.r.frame
	size := f.tex.width * f.tex.height * 4
	if l.pbo[0] == 0 && !l.sync {
		l.sync = gl.MapBufferRange == nil || os.Getenv("WLSELECTOR_SCENE_SYNC_READ") != ""
		if !l.sync {
			gl.GenBuffers(2, &l.pbo[0])
			for _, b := range l.pbo {
				gl.BindBuffer(glPixelPackBuffer, b)
				gl.BufferData(glPixelPackBuffer, size, nil, glStreamRead)
			}
			gl.BindBuffer(glPixelPackBuffer, 0)
		}
	}
	if l.sync || len(pix) < size {
		f.readAs(pix, glBGRA)
		return
	}
	cur := l.pbo[l.reads%2]
	f.bind()
	gl.BindBuffer(glPixelPackBuffer, cur)
	gl.ReadPixelsAt(0, 0, int32(f.tex.width), int32(f.tex.height), glBGRA, glUnsignedByte, 0)
	ready := cur // el primero no tiene anterior: se espera a este
	if l.reads > 0 {
		ready = l.pbo[(l.reads-1)%2]
	}
	l.reads++
	gl.BindBuffer(glPixelPackBuffer, ready)
	if p := gl.MapBufferRange(glPixelPackBuffer, 0, size, glMapReadBit); p != nil {
		copy(pix, unsafe.Slice((*byte)(p), size))
		gl.UnmapBuffer(glPixelPackBuffer)
	}
	gl.BindBuffer(glPixelPackBuffer, 0)
}

// Pointer es el ratón visto desde una pantalla.
type Pointer struct {
	X, Y float64 // 0–1, 0 arriba a la izquierda
	In   bool    // está sobre esta pantalla (la posición vale)
	Free bool    // y sobre el escritorio, no sobre una ventana: solo así cuentan los clics y los eventos de las capas
	Down bool    // botón izquierdo pulsado
	// Presses cuenta las pulsaciones del botón izquierdo (0 si quien lo lee no las cuenta): así un clic más rápido
	// que un fotograma no se pierde.
	Presses uint32
}

// SetPointer pone el ratón para los efectos, los scripts y el paralaje. Fuera de la pantalla, la posición se queda
// donde estaba.
func (l *Live) SetPointer(p Pointer) {
	if p.In && p.X >= 0 && p.X <= 1 && p.Y >= 0 && p.Y <= 1 {
		l.r.cursor = [2]float64{p.X, p.Y}
		l.r.mouseLive = true
	} else {
		p.In, p.Free = false, false
	}
	l.r.ptr = p
}

// FollowsPointer dice si lo que se ve depende del ratón: paralaje, cámara que lo sigue, efectos o scripts que lo
// leen. Solo entonces merece la pena dibujar más deprisa mientras se mueve.
func (l *Live) FollowsPointer() bool {
	r := l.r
	if r.s.parallax.on || r.s.cameraZoom() > 1 || r.pointerRead {
		return true
	}
	if !l.scriptsSeen && r.scripts != nil {
		l.scriptsSeen = true
		for _, run := range r.scripts.runs {
			l.scriptsFollow = l.scriptsFollow || strings.Contains(run.def.src, "cursor")
		}
	}
	return l.scriptsFollow
}

// held dice si hay que pararse (Scene.Hold), siempre después del primer fotograma (para que haya algo que ver y el
// vigilante de la escena no crea que se atascó).
func (s *Scene) held(drawn int) bool { return drawn > 0 && s.Hold != nil && s.Hold() }

// Ritmo rápido: mientras el ratón se mueve sobre el escritorio, la escena que lo sigue se dibuja a fastFPS durante
// fastFor aunque se haya elegido menos (el ratón se ve fluido sin gastar más con él quieto).
const (
	fastFPS = 60
	fastFor = time.Second
)

// pacer lleva el ritmo del dibujo en vivo.
type pacer struct {
	frame, fast time.Duration
	until       time.Time
	at          [2]float64
	known       bool
}

func newPacer(fps int) *pacer {
	pc := &pacer{}
	pc.setFPS(fps, false)
	return pc
}

// setFPS cambia el ritmo. limited: lo baja el límite de gráfica, y entonces el ratón tampoco lo sube.
func (pc *pacer) setFPS(fps int, limited bool) {
	pc.frame = time.Second / time.Duration(max(fps, 1))
	pc.fast = min(pc.frame, time.Second/fastFPS)
	if limited {
		pc.fast = pc.frame
	}
}

// ── Límite de gráfica ───────────────────────────────────────────────────────
//
// Una escena pesada en una gráfica integrada se lo come todo: «miku cybercore» pide 28 ms de gráfica por fotograma a
// 1080p en una Intel UHD 620, un 85 % a 30 fotogramas por segundo, y el escritorio y los demás programas (un
// emulador) se quedaban sin ella. La escena mide lo que gasta (lo cuenta el núcleo: ver gpu.DRMTime) y, si pasa del
// límite, se dibuja a menos fotogramas por segundo: nunca menos de budgetMinFPS, y vuelve a subir si le sobra.

const (
	budgetEvery  = 2 * time.Second
	budgetMinFPS = 10
	budgetStep   = 5 // lo más que sube de una vez (bajar, baja de golpe)
)

type gpuBudget struct {
	limit   float64 // parte de la gráfica (0–1)
	max     int     // los fotogramas por segundo elegidos
	fps     int     // los de ahora
	read    func() (uint64, bool)
	since   time.Time
	used    uint64 // lo gastado hasta since
	frames  int    // dibujados desde since
	perShot time.Duration
}

// newBudget: nil si no hay límite o el controlador no cuenta lo que gasta cada programa (NVIDIA).
func newBudget(limit float64, fps int, read func() (uint64, bool)) *gpuBudget {
	if limit <= 0 || limit >= 1 || read == nil {
		return nil
	}
	if _, ok := read(); !ok {
		return nil
	}
	return &gpuBudget{limit: limit, max: fps, fps: fps, read: read}
}

// selfGPU es lo que lleva gastado este proceso en la gráfica.
func selfGPU() (uint64, bool) {
	dir := "/proc/" + strconv.Itoa(os.Getpid())
	return gpu.DRMTime(dir, gpu.DRMFiles(dir))
}

// restart empieza a medir de nuevo (tras una pausa: lo que no dibujó no cuenta).
func (b *gpuBudget) restart(now time.Time) {
	if b == nil {
		return
	}
	b.used, _ = b.read()
	b.since, b.frames = now, 0
}

// drawn cuenta un fotograma y, cada budgetEvery, decide los fotogramas por segundo. changed: hay que cambiar el ritmo.
func (b *gpuBudget) drawn(now time.Time) (fps int, changed bool) {
	if b == nil {
		return 0, false
	}
	if b.since.IsZero() {
		b.restart(now)
		return b.fps, false
	}
	b.frames++
	if now.Sub(b.since) < budgetEvery || b.frames < 5 {
		return b.fps, false
	}
	used, _ := b.read()
	per := time.Duration((used - b.used) / uint64(b.frames))
	b.restart(now)
	if used < b.used || per <= 0 {
		return b.fps, false
	}
	b.perShot = per
	fit := int(b.limit * float64(time.Second) / float64(per)) // los que caben en el límite
	next := min(max(fit, min(budgetMinFPS, b.max)), b.max)
	if next > b.fps {
		next = min(next, b.fps+budgetStep)
	}
	if next == b.fps {
		return b.fps, false
	}
	b.fps = next
	return next, true
}

// limited dice si va a menos de lo elegido.
func (b *gpuBudget) limited() bool { return b != nil && b.fps < b.max }

// note escribe en el registro el cambio de ritmo.
func (b *gpuBudget) note() {
	if b.limited() {
		fmt.Fprintf(os.Stderr, "wlselector: la escena va a %d fotogramas por segundo para no gastar más del %.0f %% de la "+
			"gráfica (%.1f ms por fotograma)\n", b.fps, b.limit*100, float64(b.perShot.Microseconds())/1000)
	} else {
		fmt.Fprintf(os.Stderr, "wlselector: la escena vuelve a %d fotogramas por segundo\n", b.fps)
	}
}

// next es cuánto dura el fotograma que empieza en now, con el ratón en p. follows solo se pregunta si se movió.
func (pc *pacer) next(p Pointer, follows func() bool, now time.Time) time.Duration {
	if p.In && p.Free && pc.fast < pc.frame {
		at := [2]float64{p.X, p.Y}
		if pc.known && at != pc.at && follows() {
			pc.until = now.Add(fastFor)
		}
		pc.at, pc.known = at, true
	}
	if now.Before(pc.until) {
		return pc.fast
	}
	return pc.frame
}

// frameStats, con WLSELECTOR_SCENE_STATS=1, cuenta cada 5 s los fotogramas dibujados y lo dice en el registro (para
// medir y para los informes de fallos). Devuelve a qué llamar tras cada fotograma; nil si no se cuenta.
func frameStats() func() {
	if os.Getenv("WLSELECTOR_SCENE_STATS") != "1" {
		return nil
	}
	n, since := 0, time.Now()
	return func() {
		n++
		if d := time.Since(since); d >= 5*time.Second {
			fmt.Fprintf(os.Stderr, "wlselector: %.1f fotogramas por segundo\n", float64(n)/d.Seconds())
			n, since = 0, time.Now()
		}
	}
}

// Close libera la gráfica.
func (l *Live) Close() {
	if l.pbo[0] != 0 {
		gl.DeleteBuffers(2, &l.pbo[0])
	}
	l.r.free()
	l.ctx.close()
}

// ── Memoria compartida ──────────────────────────────────────────────────────
//
// Un archivo (en $XDG_RUNTIME_DIR) con una cabecera de 4096 bytes y dos fotogramas BGRA de ancho×alto (se escribe en
// uno mientras el lector lee el otro). Cabecera, en little endian:
//
//	 0  «NKE1»
//	 4  ancho (u32)            8  alto (u32)
//	12  fotograma listo (u32: 0 o 1)
//	16  número de fotogramas publicados (u64)   — lo último que se escribe
//	24  pid del que dibuja (u32)
//	28  ratón x (f32, 0–1)    32  ratón y (f32, 0–1, 0 arriba)   — lo escribe el lector
//	36  estado del lector (u32): bit 0 = en pausa, bit 1 = el ratón está sobre el escritorio, bit 2 = botón
//	    izquierdo pulsado, bit 3 = el ratón está en esta pantalla pero encima de una ventana (la posición vale
//	    para el paralaje y los efectos que lo siguen, no para los clics)
//	56  pulsaciones del botón izquierdo (u32)
//	40  latido del lector (u64): si deja de cambiar, el lector ya no está
//	48  estado del que dibuja (u32): 0 arrancando, 1 dibujando, 2 error
//	52  fps (u32)
//	64  mensaje de error (texto, hasta 1024 bytes)

const (
	ShmHeader  = 4096
	shmMagic   = "NKE1"
	offReady   = 12
	offSeq     = 16
	offPid     = 24
	offMouseX  = 28
	offMouseY  = 32
	offFlags   = 36
	offBeat    = 40
	offStatus  = 48
	offFPS     = 52
	offPresses = 56
	offMessage = 64
)

// Shm es la memoria compartida de un fondo en vivo.
type Shm struct {
	mem  []byte
	path string
	W, H int
}

// CreateShm crea (o vacía) el archivo y lo deja listo para w×h.
func CreateShm(path string, w, h int) (*Shm, error) {
	size := ShmHeader + 2*w*h*4
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0o600)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	if err := f.Truncate(int64(size)); err != nil {
		return nil, err
	}
	mem, err := syscall.Mmap(int(f.Fd()), 0, size, syscall.PROT_READ|syscall.PROT_WRITE, syscall.MAP_SHARED)
	if err != nil {
		return nil, err
	}
	s := &Shm{mem: mem, path: path, W: w, H: h}
	copy(mem, shmMagic)
	binary.LittleEndian.PutUint32(mem[4:], uint32(w))
	binary.LittleEndian.PutUint32(mem[8:], uint32(h))
	binary.LittleEndian.PutUint32(mem[offPid:], uint32(os.Getpid()))
	return s, nil
}

func (s *Shm) u32(off int) *uint32 { return (*uint32)(unsafe.Pointer(&s.mem[off])) }
func (s *Shm) u64(off int) *uint64 { return (*uint64)(unsafe.Pointer(&s.mem[off])) }

// Back es el fotograma en el que se puede escribir ahora.
func (s *Shm) Back() []byte {
	i := 1 - int(atomic.LoadUint32(s.u32(offReady)))
	n := s.W * s.H * 4
	return s.mem[ShmHeader+i*n : ShmHeader+(i+1)*n]
}

// Publish deja como listo el fotograma recién escrito.
func (s *Shm) Publish() {
	atomic.StoreUint32(s.u32(offReady), 1-atomic.LoadUint32(s.u32(offReady)))
	atomic.AddUint64(s.u64(offSeq), 1)
}

// Pointer es el ratón que escribe el fondo de Plasma: posición (0–1), si está sobre el escritorio (bit 2 de las
// marcas), el botón izquierdo (bit 4) y las pulsaciones (offPresses; los módulos antiguos no lo escriben: 0).
func (s *Shm) Pointer() Pointer {
	fx := math.Float32frombits(atomic.LoadUint32(s.u32(offMouseX)))
	fy := math.Float32frombits(atomic.LoadUint32(s.u32(offMouseY)))
	flags := atomic.LoadUint32(s.u32(offFlags))
	free := flags&2 != 0
	return Pointer{X: float64(fx), Y: float64(fy), In: free || flags&8 != 0, Free: free, Down: flags&4 != 0,
		Presses: atomic.LoadUint32(s.u32(offPresses))}
}

// Paused dice si el lector pidió pausa (ventana maximizada, pantalla apagada…).
func (s *Shm) Paused() bool { return atomic.LoadUint32(s.u32(offFlags))&1 != 0 }

// Beat es el latido del lector.
func (s *Shm) Beat() uint64 { return atomic.LoadUint64(s.u64(offBeat)) }

// SetStatus cuenta cómo va (y el error, si lo hay).
func (s *Shm) SetStatus(status int, fps int, msg string) {
	m := s.mem[offMessage : offMessage+1024]
	clear(m)
	copy(m[:1023], msg)
	binary.LittleEndian.PutUint32(s.mem[offFPS:], uint32(fps))
	atomic.StoreUint32(s.u32(offStatus), uint32(status))
}

// Close suelta la memoria y borra el archivo.
func (s *Shm) Close() {
	s.Detach()
	os.Remove(s.path)
}

// Detach la suelta sin borrarla: para que la siga usando el mismo proceso tras volver a arrancar (ver
// Scene.Restart). El fondo de Plasma la tiene abierta: una nueva con el mismo nombre no la vería.
func (s *Shm) Detach() {
	syscall.Munmap(s.mem)
}

// RunLive dibuja la escena en la memoria compartida hasta que stop se cierre o el lector desaparezca (su latido no
// cambia en 20 s). El tiempo de la escena no avanza mientras está en pausa.
func (s *Scene) RunLive(shm *Shm, fps int, stop <-chan struct{}) error {
	if fps <= 0 {
		fps = 30
	}
	l, err := s.NewLive(shm.W, shm.H, fps)
	if err != nil {
		shm.SetStatus(2, fps, err.Error())
		return err
	}
	defer l.Close()
	shm.SetStatus(1, fps, "")
	pace := newPacer(fps)
	budget := newBudget(s.GPULimit, fps, selfGPU)
	stats := frameStats()
	sceneTime := 2.0 // como en el bucle: empieza con las partículas ya en marcha
	last := time.Now()
	beat, beatAt := shm.Beat(), time.Now()
	drawn := 0 // fotogramas dibujados (ver saveStill)
	for {
		select {
		case <-stop:
			return nil
		default:
		}
		now := time.Now()
		if s.Restart != nil && s.Restart() {
			return ErrRestart
		}
		if b := shm.Beat(); b != beat {
			beat, beatAt = b, now
		} else if now.Sub(beatAt) > 20*time.Second {
			return errors.New("quien mostraba el fondo ya no está")
		}
		if shm.Paused() || s.held(drawn) {
			last = now
			budget.restart(now)
			time.Sleep(100 * time.Millisecond)
			continue
		}
		sceneTime += min(now.Sub(last).Seconds(), 0.25) // tras un atasco, no salta de golpe
		last = now
		p := shm.Pointer()
		l.SetPointer(p)
		l.Draw(sceneTime, shm.Back())
		shm.Publish()
		if stats != nil {
			stats()
		}
		if n, changed := budget.drawn(now); changed {
			pace.setFPS(n, budget.limited())
			budget.note()
		}
		if drawn++; drawn == fps { // al segundo: los vídeos de dentro ya tienen imagen
			l.saveStill(s.StillOut)
		}
		if d := pace.next(p, l.FollowsPointer, now) - time.Since(now); d > 0 {
			time.Sleep(d)
		}
	}
}

// String para los mensajes.
func (s *Shm) String() string { return fmt.Sprintf("%s (%d×%d)", s.path, s.W, s.H) }

// saveStill guarda lo que se acaba de dibujar en path (PNG) para poner debajo de la escena la próxima vez que se abra
// (así no hay que dibujarla antes de mostrarla, y queda con las opciones de ahora). La gráfica se lee aquí; el PNG se
// escribe aparte, sin frenar la escena. Nada si path es "".
func (l *Live) saveStill(path string) {
	if path == "" {
		return
	}
	w, h := l.r.frame.tex.width, l.r.frame.tex.height
	pix := make([]byte, w*h*4)
	l.r.frame.read(pix)
	go func() {
		for i := 3; i < len(pix); i += 4 {
			pix[i] = 255
		}
		os.MkdirAll(filepath.Dir(path), 0o755)
		tmp := path + ".tmp"
		f, err := os.Create(tmp)
		if err != nil {
			return
		}
		enc := png.Encoder{CompressionLevel: png.BestSpeed}
		err = enc.Encode(f, &image.NRGBA{Pix: pix, Stride: w * 4, Rect: image.Rect(0, 0, w, h)})
		if f.Close() != nil || err != nil {
			os.Remove(tmp)
			return
		}
		os.Rename(tmp, path)
	}()
}
