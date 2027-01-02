// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

// Escena en vivo por una tubería (FIFO) en formato YUV4MPEG2 (y4m): así la muestran los escritorios que ponen los
// vídeos con mpv (X11 con xwinwrap, Wayland con mpvpaper), con todo lo que ya hacen con los vídeos (pausas, varias
// pantallas, «mostrar escritorio»). La conversión a YUV 4:2:0 se hace en la gráfica: 1,5 bytes por píxel en vez de 4.
// Cuando mpv se pausa deja de leer, la escritura espera y el dibujo se detiene solo.

import (
	"errors"
	"fmt"
	"os"
	"syscall"
	"time"
	"unsafe"
)

const yuvVert = `#version 130
void main() {
	vec2 p = vec2(float((gl_VertexID << 1) & 2), float(gl_VertexID & 2));
	gl_Position = vec4(p * 2.0 - 1.0, 0.0, 1.0);
}
`

// Un plano por pasada: 0 = Y (luma), 1 = U (Cb), 2 = V (Cr); los de color promedian 2×2 píxeles. Rango limitado
// (16–235), la matriz que mpv supone para ese tamaño (BT.709 en alta definición, BT.601 si no).
const yuvFrag = `#version 130
uniform sampler2D u_Tex;
uniform int u_Plane;
uniform vec3 u_K; // Kr, Kg, Kb
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	vec3 c;
	if (u_Plane == 0) {
		c = texelFetch(u_Tex, p, 0).rgb;
	} else {
		ivec2 q = p * 2;
		c = (texelFetch(u_Tex, q, 0).rgb + texelFetch(u_Tex, q + ivec2(1, 0), 0).rgb +
			texelFetch(u_Tex, q + ivec2(0, 1), 0).rgb + texelFetch(u_Tex, q + ivec2(1, 1), 0).rgb) * 0.25;
	}
	float y = dot(c, u_K);
	float v;
	if (u_Plane == 0) v = (16.0 + 219.0 * y) / 255.0;
	else if (u_Plane == 1) v = (128.0 + 224.0 * (c.b - y) / (2.0 * (1.0 - u_K.b))) / 255.0;
	else v = (128.0 + 224.0 * (c.r - y) / (2.0 * (1.0 - u_K.r))) / 255.0;
	gl_FragColor = vec4(v, 0.0, 0.0, 1.0);
}
`

// yuv convierte la escena a YUV 4:2:0.
//
// Leer el fotograma de la gráfica (glReadPixels) hacía esperar a que terminara de dibujarlo: unos 6 ms a 1080p en una
// Intel UHD 620, un cuarto del fotograma, sin hacer nada. Con pbo, la gráfica lo copia a uno de dos búferes mientras
// se prepara el siguiente, y se entrega el del fotograma anterior (un fotograma de retraso, 33 ms a 30 fps).
type yuv struct {
	prog   *program
	planes [3]*target
	k      [3]float32
	w, h   int
	pbo    [2]uint32 // 0: sin ellos (el controlador no tiene glMapBufferRange), se lee esperando
	n      int       // fotogramas convertidos
}

func newYUV(w, h int) (*yuv, error) {
	id, err := link(yuvVert, yuvFrag)
	if err != nil {
		return nil, err
	}
	c := &yuv{prog: &program{id: id, loc: map[string]int32{}}, w: w, h: h}
	c.k = [3]float32{0.299, 0.587, 0.114}
	if w >= 1280 || h > 576 { // como lo supone mpv
		c.k = [3]float32{0.2126, 0.7152, 0.0722}
	}
	for i, size := range [][2]int{{w, h}, {w / 2, h / 2}, {w / 2, h / 2}} {
		if c.planes[i], err = newTarget(size[0], size[1]); err != nil {
			c.free()
			return nil, err
		}
	}
	if gl.MapBufferRange != nil && os.Getenv("WLSELECTOR_SCENE_SYNC_READ") == "" { // (la variable: para comparar)
		gl.GenBuffers(2, &c.pbo[0])
		for _, b := range c.pbo {
			gl.BindBuffer(glPixelPackBuffer, b)
			gl.BufferData(glPixelPackBuffer, FifoFrameSize(w, h), nil, glStreamRead)
		}
		gl.BindBuffer(glPixelPackBuffer, 0)
	}
	return c, nil
}

// convert deja en out los tres planos de la imagen de src (Y, luego U, luego V; fila 0 arriba, como src).
func (c *yuv) convert(src *target, out []byte) {
	gl.Disable(glBlend)
	gl.UseProgram(c.prog.id)
	gl.ActiveTexture(glTexture0)
	gl.BindTexture(glTexture2D, src.tex.id)
	gl.Uniform1i(c.prog.location("u_Tex"), 0)
	gl.Uniform3f(c.prog.location("u_K"), c.k[0], c.k[1], c.k[2])
	cur := c.pbo[c.n%2]
	if cur != 0 {
		gl.BindBuffer(glPixelPackBuffer, cur) // glReadPixels escribe en el búfer (en su posición off) y no espera
	}
	off := 0
	for i, t := range c.planes {
		t.bind()
		gl.Uniform1i(c.prog.location("u_Plane"), int32(i))
		gl.DrawArrays(glTriangles, 0, 3)
		if cur == 0 {
			gl.ReadPixels(0, 0, int32(t.tex.width), int32(t.tex.height), glRed, glUnsignedByte, unsafe.Pointer(&out[off]))
		} else {
			gl.ReadPixelsAt(0, 0, int32(t.tex.width), int32(t.tex.height), glRed, glUnsignedByte, uintptr(off))
		}
		off += t.tex.width * t.tex.height
	}
	if cur == 0 {
		return
	}
	ready := cur // el primero no tiene anterior: se espera a este
	if c.n > 0 {
		ready = c.pbo[(c.n-1)%2]
	}
	c.n++
	gl.BindBuffer(glPixelPackBuffer, ready)
	if p := gl.MapBufferRange(glPixelPackBuffer, 0, off, glMapReadBit); p != nil {
		copy(out, unsafe.Slice((*byte)(p), off))
		gl.UnmapBuffer(glPixelPackBuffer)
	}
	gl.BindBuffer(glPixelPackBuffer, 0)
}

func (c *yuv) free() {
	if c.pbo[0] != 0 {
		gl.DeleteBuffers(2, &c.pbo[0])
	}
	for _, t := range c.planes {
		t.free()
	}
	if c.prog != nil {
		gl.DeleteProgram(c.prog.id)
	}
}

// FifoFrameSize son los bytes de un fotograma YUV 4:2:0 de ese tamaño.
func FifoFrameSize(w, h int) int { return w*h + 2*(w/2)*(h/2) }

// RunFifo dibuja la escena en vivo en la tubería path (que ya existe) mientras alguien la lea. Si el lector la
// cierra, espera a otro (mpv la vuelve a abrir al cambiar de vídeo o reiniciarse). Vuelve si la tubería desaparece,
// si nadie la lee en idle o al cerrarse stop. mouse (si no es nil) da el ratón en cada fotograma; reader (si no es
// nil) se llama cada vez que un lector abre la tubería.
func (s *Scene) RunFifo(path string, w, h, fps int, idle time.Duration, mouse func() Pointer,
	reader func(), stop <-chan struct{}) error {
	if fps <= 0 {
		fps = 30
	}
	w, h = max(2, w&^1), max(2, h&^1)
	l, err := s.NewLive(w, h, fps)
	if err != nil {
		return err
	}
	defer l.Close()
	conv, err := newYUV(w, h)
	if err != nil {
		return err
	}
	defer conv.free()
	header := fmt.Appendf(nil, "YUV4MPEG2 W%d H%d F%d:1 Ip A1:1 C420jpeg XYSCSS=420JPEG\n", w, h, fps)
	buf := append([]byte("FRAME\n"), make([]byte, FifoFrameSize(w, h))...)
	pace := newPacer(fps)
	budget := newBudget(s.GPULimit, fps, selfGPU)
	stats := frameStats()
	sceneTime := 2.0 // como en el bucle: empieza con las partículas ya en marcha
	drawn := 0       // fotogramas dibujados (ver saveStill)

	for {
		var f *os.File
		var err error
		handed := s.Handed != nil // ya tiene la cabecera: la escribió el proceso de antes
		if handed {
			f, s.Handed = s.Handed, nil
		} else if f, err = waitReader(path, idle, stop); f == nil {
			return err
		}
		if reader != nil {
			reader()
		}
		if !handed {
			_, err = f.Write(header)
		}
		last := time.Now()
		for err == nil {
			select {
			case <-stop:
				f.Close()
				return nil
			default:
			}
			if s.Restart != nil && s.Restart() {
				s.Kept = f
				return ErrRestart
			}
			now := time.Now()
			if s.held(drawn) { // mpv se queda con el último fotograma mientras tanto
				last = now
				budget.restart(now)
				time.Sleep(100 * time.Millisecond)
				continue
			}
			sceneTime += min(now.Sub(last).Seconds(), 0.25) // tras una pausa, no salta de golpe
			last = now
			var p Pointer
			if mouse != nil {
				p = mouse()
				l.SetPointer(p)
			}
			l.r.render(sceneTime)
			conv.convert(l.r.frame, buf[6:])
			if drawn == 0 && s.FirstFrame != nil { // antes de escribirlo: con mpv en pausa, la escritura espera
				s.FirstFrame()
			}
			_, err = f.Write(buf) // espera mientras mpv está en pausa
			if stats != nil {
				stats()
			}
			if time.Since(now) > time.Second { // mpv estuvo en pausa: ese rato no cuenta
				budget.restart(time.Now())
			} else if n, changed := budget.drawn(now); changed {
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
		f.Close()
		if !errors.Is(err, syscall.EPIPE) {
			return err
		}
	}
}

const (
	fSetPipeSize = 1031 // F_SETPIPE_SZ
	pipeSize     = 1 << 20
)

// waitReader abre la tubería para escribir en cuanto alguien la abra para leer. nil si se acabó la espera.
func waitReader(path string, idle time.Duration, stop <-chan struct{}) (*os.File, error) {
	since := time.Now()
	for {
		fd, err := syscall.Open(path, syscall.O_WRONLY|syscall.O_NONBLOCK|syscall.O_CLOEXEC, 0)
		if err == nil {
			if err := syscall.SetNonblock(fd, false); err != nil {
				syscall.Close(fd)
				return nil, err
			}
			// Una tubería de 1 MiB (lo más que deja el sistema sin permisos; de serie son 64 KiB): cada fotograma
			// (casi 6 MiB a 1600×2400) pasa en unas pocas escrituras en vez de en noventa esperas a que mpv lea.
			syscall.Syscall(syscall.SYS_FCNTL, uintptr(fd), fSetPipeSize, pipeSize)
			return os.NewFile(uintptr(fd), path), nil
		}
		if !errors.Is(err, syscall.ENXIO) { // ENXIO: aún no la lee nadie
			return nil, err
		}
		if idle > 0 && time.Since(since) > idle {
			return nil, nil
		}
		select {
		case <-stop:
			return nil, nil
		case <-time.After(200 * time.Millisecond):
		}
	}
}
