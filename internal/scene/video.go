// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/wepkg"
)

// videoTex es una textura con un vídeo dentro (en algunas escenas, el fondo entero): ffmpeg lo decodifica en bucle,
// al tamaño en que se dibuja y a los fotogramas por segundo de la escena, y cada fotograma se sube a la gráfica.
// En vivo no se espera a ffmpeg (si va lento, se repite el último fotograma); al grabar el bucle, sí.
//
// Muchas escenas traen el vídeo en 4K y a 60 fps: decodificarlo y reducirlo en cada fotograma ocupa varios núcleos. En
// vivo se hace una copia al tamaño y a los fps en que se dibuja (una sola vez, en segundo plano y con la prioridad más
// baja; se guarda en la caché) y, cuando está, se pasa a ella sin cortar la escena: unas cuatro veces menos trabajo.
type videoTex struct {
	tex     *texture
	out     *target     // donde se pasa a RGBA (la textura de tex)
	planes  [3]*glTex   // Y, U y V: ffmpeg los da en YUV 4:2:0 y se convierten en la gráfica (medio ahorro de ffmpeg)
	k       [3]float32  // Kr, Kg, Kb de la matriz de color
	frames  chan []byte // decodificados, en orden
	spare   chan []byte // búferes para reutilizar
	w, h    int
	fps     int
	shown   int     // cuántos fotogramas se han mostrado
	start   float64 // segundo de la escena en que empezó
	frameNo int     // el último fotograma de la escena en que se puso al día

	mu      sync.Mutex
	cmd     *exec.Cmd // el ffmpeg que decodifica ahora
	encoder *exec.Cmd // el que hace la copia ligera (si está en ello)
	closed  bool
	swap    chan string // la copia ligera ya está: pasar a ella
}

// openVideo prepara el vídeo de una textura. nil si no se puede (sin ffmpeg, por ejemplo).
func (r *renderer) openVideo(tx *wepkg.Texture) *videoTex {
	if len(tx.Images) == 0 || len(tx.Images[0]) == 0 {
		return nil
	}
	mip := tx.Images[0][0]
	file, err := videoFile(mip.Data)
	if err != nil {
		return nil
	}
	vw, vh := float64(cmpOr(mip.Width, tx.ImageWidth)), float64(cmpOr(mip.Height, tx.ImageHeight))
	return r.openVideoFile(file, vw, vh, tx.Interpolate(), tx.Clamp())
}

// openVideoFile prepara un vídeo de la caché (ver videoFile) de vw×vh (0: no se sabe) como textura. smooth y clamp:
// cómo se lee (suavizado, sin repetirse por los bordes). nil si no se puede.
func (r *renderer) openVideoFile(file string, vw, vh float64, smooth, clamp bool) *videoTex {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil
	}
	if vw <= 0 || vh <= 0 {
		vw, vh = float64(r.w), float64(r.h)
	}
	// lo justo para cubrir la imagen que se dibuja (un vídeo 4K en una pantalla 1080p se decodifica a 1080p)
	k := math.Min(1, math.Max(float64(r.w)/vw, float64(r.h)/vh))
	w, h := max(2, int(vw*k)&^1), max(2, int(vh*k)&^1)
	fps := max(1, int(math.Round(r.fps)))
	v := &videoTex{frames: make(chan []byte, 2), spare: make(chan []byte, 4), w: w, h: h, fps: fps, start: r.time,
		frameNo: -1, swap: make(chan string, 1)}
	src := file
	light := lightVideo(file, w, h, fps)
	if sys.IsFile(light) {
		now := time.Now()
		os.Chtimes(light, now, now) // en uso: que la limpieza de la caché no la borre
		src = light
	} else if r.live && vw*vh > 1.3*float64(w*h) && !sys.IsFile(light+".fallo") {
		go v.makeLight(ff, file, light)
	}
	tgt, err := newTarget(w, h)
	if err != nil || r.yuvProgram() == nil {
		tgt.free()
		return nil
	}
	cmd, out := v.decode(ff, src, 0)
	if cmd == nil {
		tgt.free()
		return nil
	}
	v.cmd, v.out = cmd, tgt
	tgt.tex.params(smooth, clamp, false)
	v.planes = [3]*glTex{upload(nil, w, h, 1, false, true, false), upload(nil, w/2, h/2, 1, true, true, false),
		upload(nil, w/2, h/2, 1, true, true, false)}
	v.k = [3]float32{0.299, 0.587, 0.114} // BT.601; en alta definición, BT.709 (lo que supone mpv)
	if w >= 1280 || h > 576 {
		v.k = [3]float32{0.2126, 0.7152, 0.0722}
	}
	for range 4 {
		v.spare <- make([]byte, yuvSize(w, h))
	}
	go v.read(ff, out)
	t := &texture{gl: tgt.tex, channels: 4, rough: true}
	t.res = [4]float32{float32(w), float32(h), float32(w), float32(h)}
	v.tex = t
	return v
}

func yuvSize(w, h int) int { return w*h + 2*(w/2)*(h/2) }

// Vídeo YUV 4:2:0 de rango limitado a RGBA (el color, con su suavizado de la gráfica al doble de tamaño).
const videoFrag = `#version 130
uniform sampler2D u_Y;
uniform sampler2D u_U;
uniform sampler2D u_V;
uniform vec3 u_K;
uniform vec2 u_Size;
void main() {
	ivec2 p = ivec2(gl_FragCoord.xy);
	vec2 uv = gl_FragCoord.xy / u_Size;
	float y = (texelFetch(u_Y, p, 0).r * 255.0 - 16.0) / 219.0;
	float cb = (texture(u_U, uv).r * 255.0 - 128.0) / 224.0;
	float cr = (texture(u_V, uv).r * 255.0 - 128.0) / 224.0;
	float r = y + 2.0 * (1.0 - u_K.r) * cr;
	float b = y + 2.0 * (1.0 - u_K.b) * cb;
	float g = (y - u_K.r * r - u_K.b * b) / u_K.g;
	gl_FragColor = vec4(clamp(vec3(r, g, b), 0.0, 1.0), 1.0);
}
`

// yuvProgram es el programa que pasa los vídeos a RGBA (se compila la primera vez). nil si no se pudo.
func (r *renderer) yuvProgram() *program {
	if r.videoProg == nil {
		id, err := link(yuvVert, videoFrag)
		if err != nil {
			return nil
		}
		r.videoProg = &program{id: id, loc: map[string]int32{}}
	}
	return r.videoProg
}

// decode arranca ffmpeg con el vídeo, desde el segundo seek. nil si no se pudo.
func (v *videoTex) decode(ff, file string, seek float64) (*exec.Cmd, io.ReadCloser) {
	args := []string{"-nostdin", "-v", "error", "-stream_loop", "-1"}
	if strings.HasSuffix(file, lightVideo("", v.w, v.h, v.fps)) && v.w*v.h <= 1920*1088 {
		// la copia ligera (hasta 1080p): con un hilo gasta menos, y sin la gráfica también (bajar sus fotogramas y
		// convertirlos cuesta más que decodificarlos: medido, el doble)
		args = append(args, "-threads", "1")
	} else {
		args = append(args, "-hwaccel", "auto")
	}
	if seek > 0 {
		args = append(args, "-ss", strconv.FormatFloat(seek, 'f', 3, 64))
	}
	args = append(args, "-i", file, "-an", "-vf", "scale="+strconv.Itoa(v.w)+":"+strconv.Itoa(v.h)+",fps="+strconv.Itoa(v.fps),
		"-f", "rawvideo", "-pix_fmt", "yuv420p", "pipe:1")
	cmd := exec.Command(ff, args...)
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGTERM}
	out, err := cmd.StdoutPipe()
	if err != nil || cmd.Start() != nil {
		return nil, nil
	}
	return cmd, out
}

// read pasa los fotogramas de ffmpeg a frames. Si llega la copia ligera, sigue con ella desde el mismo punto del bucle.
func (v *videoTex) read(ff string, out io.ReadCloser) {
	defer close(v.frames)
	decoded := 0
	for buf := range v.spare {
		select {
		case light := <-v.swap:
			pos := 0.0
			if d := duration(light); d > 0 {
				pos = math.Mod(float64(decoded)/float64(v.fps), d)
			}
			if cmd, o := v.decode(ff, light, pos); cmd != nil {
				v.mu.Lock()
				if v.closed { // se cerró mientras tanto: close ya se ocupa del de antes
					v.mu.Unlock()
					cmd.Process.Kill()
					cmd.Wait()
					return
				}
				old := v.cmd
				v.cmd = cmd
				v.mu.Unlock()
				old.Process.Kill()
				old.Wait()
				out = o
			}
		default:
		}
		if _, err := io.ReadFull(out, buf); err != nil {
			return
		}
		decoded++
		v.frames <- buf
	}
}

// lightVideo es la copia ligera de un vídeo de la caché: a ese tamaño y esos fps.
func lightVideo(file string, w, h, fps int) string {
	return strings.TrimSuffix(file, ".mp4") + "-" + strconv.Itoa(w) + "x" + strconv.Itoa(h) + "-" + strconv.Itoa(fps) + ".mp4"
}

// makeLight hace la copia ligera (si otra escena ya la está haciendo, la espera) y avisa a read. Si ffmpeg no puede
// (sin x264), lo apunta en «.fallo» para no volver a intentarlo.
func (v *videoTex) makeLight(ff, file, light string) {
	lock := light + ".lock"
	for wait := 0; ; wait++ {
		if sys.IsFile(light) {
			break
		}
		if f, err := os.OpenFile(lock, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644); err == nil {
			f.Close()
			ok := v.encode(ff, file, light)
			os.Remove(lock)
			if !ok {
				return
			}
			break
		}
		if st, err := os.Stat(lock); err == nil && time.Since(st.ModTime()) > 30*time.Minute {
			os.Remove(lock) // de una escena que se cerró a medias
			continue
		}
		v.mu.Lock()
		closed := v.closed
		v.mu.Unlock()
		if closed || wait > 360 {
			return
		}
		time.Sleep(5 * time.Second)
	}
	select {
	case v.swap <- light:
	default:
	}
}

func (v *videoTex) encode(ff, file, light string) bool {
	tmp := strings.TrimSuffix(light, ".mp4") + ".tmp.mp4"
	threads := strconv.Itoa(max(1, runtime.NumCPU()/2)) // que no ocupe todo el equipo
	cmd := exec.Command(ff, "-nostdin", "-v", "error", "-y", "-i", file, "-an",
		"-vf", "scale="+strconv.Itoa(v.w)+":"+strconv.Itoa(v.h)+",fps="+strconv.Itoa(v.fps),
		"-c:v", "libx264", "-preset", "veryfast", "-crf", "20", "-g", strconv.Itoa(2*v.fps), "-pix_fmt", "yuv420p",
		"-threads", threads, "-movflags", "+faststart", tmp)
	cmd.SysProcAttr = &syscall.SysProcAttr{Pdeathsig: syscall.SIGKILL}
	v.mu.Lock()
	if v.closed || cmd.Start() != nil {
		v.mu.Unlock()
		return false
	}
	v.encoder = cmd
	v.mu.Unlock()
	syscall.Setpriority(syscall.PRIO_PROCESS, cmd.Process.Pid, 19) // la prioridad más baja: primero lo demás
	err := cmd.Wait()
	v.mu.Lock()
	v.encoder = nil
	closed := v.closed
	v.mu.Unlock()
	if err != nil || !sys.NotEmpty(tmp) {
		os.Remove(tmp)
		if !closed { // falló de verdad (no es que se cerrara la escena): no reintentar
			os.WriteFile(light+".fallo", nil, 0o644)
		}
		return false
	}
	return os.Rename(tmp, light) == nil
}

// duration son los segundos que dura un vídeo (0 si no se sabe).
func duration(file string) float64 {
	probe, err := exec.LookPath("ffprobe")
	if err != nil {
		return 0
	}
	out, _ := exec.Command(probe, "-v", "error", "-show_entries", "format=duration", "-of", "csv=p=0", file).Output()
	d, _ := strconv.ParseFloat(strings.TrimSpace(string(out)), 64)
	return d
}

// updateKeeping es update a mitad de un fotograma (la primera vez que se pide la textura): deja como estaban el búfer,
// el programa y las texturas que se estaban usando.
func (v *videoTex) updateKeeping(r *renderer) {
	const fboBinding, viewport, currentProgram, activeTexture, textureBinding = 0x8CA6, 0x0BA2, 0x8B8D, 0x84E0, 0x8069
	var fbo, prog, active int32
	var vp [4]int32
	var texs [3]int32
	gl.GetIntegerv(fboBinding, &fbo)
	gl.GetIntegerv(viewport, &vp[0])
	gl.GetIntegerv(currentProgram, &prog)
	gl.GetIntegerv(activeTexture, &active)
	for i := range texs {
		gl.ActiveTexture(glTexture0 + uint32(i))
		gl.GetIntegerv(textureBinding, &texs[i])
	}
	blend := gl.IsEnabled(glBlend)
	v.update(r)
	gl.BindFramebuffer(glFramebuffer, uint32(fbo))
	gl.Viewport(vp[0], vp[1], vp[2], vp[3])
	gl.UseProgram(uint32(prog))
	for i, t := range texs {
		gl.ActiveTexture(glTexture0 + uint32(i))
		gl.BindTexture(glTexture2D, uint32(t))
	}
	gl.ActiveTexture(uint32(active))
	if blend {
		gl.Enable(glBlend)
	}
}

// update pone el vídeo en el fotograma que toca en el segundo de la escena (una vez por fotograma).
func (v *videoTex) update(r *renderer) {
	if v.frameNo == r.frameNo {
		return
	}
	v.frameNo = r.frameNo
	want := int((r.time - v.start) * math.Round(r.fps))
	var last []byte
	for v.shown <= want {
		var buf []byte
		var ok bool
		if r.live {
			select {
			case buf, ok = <-v.frames:
			default:
			}
		} else {
			select {
			case buf, ok = <-v.frames:
			case <-time.After(10 * time.Second):
			}
		}
		if !ok {
			break
		}
		if last != nil {
			v.spare <- last
		}
		last = buf
		v.shown++
	}
	if last == nil {
		return
	}
	off := 0
	for _, pl := range v.planes {
		gl.BindTexture(glTexture2D, pl.id)
		gl.TexSubImage2D(glTexture2D, 0, 0, 0, int32(pl.width), int32(pl.height), glRed, glUnsignedByte, unsafe.Pointer(&last[off]))
		off += pl.width * pl.height
	}
	runtime.KeepAlive(last)
	v.spare <- last
	p := r.videoProg
	v.out.bind()
	gl.Disable(glBlend)
	gl.UseProgram(p.id)
	for i, name := range []string{"u_Y", "u_U", "u_V"} {
		gl.ActiveTexture(glTexture0 + uint32(i))
		gl.BindTexture(glTexture2D, v.planes[i].id)
		gl.Uniform1i(p.location(name), int32(i))
	}
	gl.Uniform3f(p.location("u_K"), v.k[0], v.k[1], v.k[2])
	gl.Uniform2f(p.location("u_Size"), float32(v.w), float32(v.h))
	gl.DrawArrays(glTriangles, 0, 3)
	gl.ActiveTexture(glTexture0)
}

func (v *videoTex) close() {
	v.mu.Lock()
	v.closed = true
	cmd, enc := v.cmd, v.encoder
	v.mu.Unlock()
	if enc != nil {
		enc.Process.Kill() // a medias: se hará la próxima vez
	}
	cmd.Process.Kill()
	cmd.Wait()
	v.out.free()
	for _, p := range v.planes {
		p.free()
	}
}

// videoFile guarda el vídeo en la caché (una sola vez por vídeo) y da su ruta: ffmpeg lo lee de ahí en bucle. Los
// que no se usan desde hace un mes se borran.
func videoFile(data []byte) (string, error) {
	dir := filepath.Join(sys.CacheDir(), "videos-de-escenas")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	sum := sha256.Sum256(data)
	file := filepath.Join(dir, hex.EncodeToString(sum[:12])+".mp4")
	now := time.Now()
	if os.Chtimes(file, now, now) == nil {
		return file, nil
	}
	old, _ := filepath.Glob(filepath.Join(dir, "*.mp4"))
	for _, f := range old {
		if st, err := os.Stat(f); err == nil && now.Sub(st.ModTime()) > 30*24*time.Hour {
			os.Remove(f)
		}
	}
	tmp := file + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		os.Remove(tmp)
		return "", err
	}
	return file, os.Rename(tmp, file)
}

func cmpOr(a, b int) int {
	if a > 0 {
		return a
	}
	return b
}
