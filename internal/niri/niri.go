// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package niri pone los fondos en niri (compositor Wayland en mosaico).
//
//   - Pantallas: `niri msg -j outputs`.
//   - Imágenes: si Noctalia está en marcha (neko-void niri la trae), `noctalia msg wallpaper-set`: hace sus
//     transiciones y genera los colores del sistema a partir del fondo. Si no, awww, con transición suave.
//   - Vídeos: un mpvpaper por pantalla en la capa «bottom» (encima del fondo de Noctalia/awww y debajo de las
//     ventanas). Debajo se pone un fotograma del vídeo como imagen, para que los colores del sistema sigan al
//     vídeo y no haya parpadeo.
//   - Pausa: el vigilante `wlselector _niri-video` mira las ventanas del escritorio activo de cada pantalla y pausa
//     ese vídeo según los Ajustes. niri no avisa a mpvpaper de que está tapado.
//   - Estado: ~/.config/wlselector/niri.conf (`mon.<pantalla>=ruta`, `pid.<pantalla>=pid de mpvpaper`).
//   - Al iniciar sesión: ~/.config/niri/wlselector.kdl (incluido desde config.kdl) lanza `wlselector _niri-restore`,
//     que vuelve a poner los vídeos; y guarda el atajo del selector rápido (Meta+Alt+W o el elegido, ver atajo.go).
//     Con niri anterior a 25.11 (sin `include`) va dentro de config.kdl.
package niri

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/LostXXI/wlselector/internal/backend"
	"github.com/LostXXI/wlselector/internal/jsonv"
	"github.com/LostXXI/wlselector/internal/livefeed"
	"github.com/LostXXI/wlselector/internal/paper"
	"github.com/LostXXI/wlselector/internal/pause"
	"github.com/LostXXI/wlselector/internal/sys"
)

// Watcher es el subcomando interno del vigilante.
const Watcher = "_niri-video"

func statePath() string { return filepath.Join(sys.ConfigDir(), "niri.conf") }

// Backend es el escritorio niri.
type Backend struct{}

func IsCurrentDesktop() bool {
	_, socket := os.LookupEnv("NIRI_SOCKET")
	return socket || sys.CurrentDesktopIs("niri")
}

func (Backend) Name() string { return "niri" }

// LiveScenes: las escenas se ven en vivo con mpvpaper, como los vídeos (ver internal/livefeed).
func (Backend) LiveScenes() bool { return VideoAvailable() }

func (Backend) Capabilities() backend.Capabilities {
	return backend.Capabilities{Static: true, Video: VideoAvailable(), PerMonitor: true, PauseVideo: true}
}

// VideoAvailable dice si está mpvpaper.
func VideoAvailable() bool { return sys.Has("mpvpaper") }

func noctalia() bool { return sys.Has("noctalia") && sys.ProcessNamed("noctalia") }

// parseOutputs lee `niri msg -j outputs` (objeto nombre → datos). Solo las pantallas encendidas (con `logical`).
// Orden: de izquierda a derecha y de arriba abajo; la primera es la «principal».
func parseOutputs(text string) []backend.Monitor {
	v, _ := jsonv.Parse([]byte(text))
	var names []string
	for n := range v.Map() {
		names = append(names, n)
	}
	sort.Strings(names)
	var mons []backend.Monitor
	for _, n := range names {
		o := v.Get(n)
		l := o.Get("logical")
		name, ok := o.Get("name").Str()
		if l.Map() == nil || !ok {
			continue
		}
		// Tamaño real en píxeles: el modo actual (girado si la pantalla está rotada).
		size := l
		if i, ok := o.Get("current_mode").Num(); ok {
			if m := o.Get("modes").At(int(i)); m.Map() != nil {
				size = m
			}
		}
		w, h := size.Get("width").Int(), size.Get("height").Int()
		if t := l.Get("transform").StrOr("Normal"); strings.Contains(t, "90") || strings.Contains(t, "270") {
			w, h = h, w
		}
		if w > 0 && h > 0 {
			mons = append(mons, backend.Monitor{Name: name, X: l.Get("x").Int(), Y: l.Get("y").Int(), Width: w, Height: h})
		}
	}
	return backend.LeftToRight(mons)
}

func (Backend) Monitors() []backend.Monitor {
	out, _ := sys.Run("niri", "msg", "-j", "outputs")
	return parseOutputs(out)
}

// setImage pone una imagen en esas pantallas (nil = todas).
func setImage(path string, targets []string) error {
	if noctalia() {
		if targets == nil {
			_, err := sys.Run("noctalia", "msg", "wallpaper-set", path)
			return err
		}
		for _, t := range targets {
			if _, err := sys.Run("noctalia", "msg", "wallpaper-set", t, path); err != nil {
				return err
			}
		}
		return nil
	}
	if !sys.Has("awww") {
		return backend.ErrUnavailable("falta awww para poner imágenes en niri (%s)", sys.InstallHint("awww"))
	}
	return paper.Awww(path, targets)
}

func startVideo(m backend.Monitor, video string, st sys.State) error {
	if !VideoAvailable() {
		return backend.ErrUnavailable("falta mpvpaper para los fondos de vídeo en niri (%s)", sys.InstallHint("mpvpaper"))
	}
	return paper.StartVideo("bottom", m, video, st, true)
}

// Restore vuelve a poner los vídeos guardados (al iniciar sesión) y dice cuántos. Las imágenes las recuerdan
// Noctalia o awww por su cuenta.
func (b Backend) Restore() (int, error) {
	st, n := sys.ReadState(statePath()), 0
	mons := b.Monitors()
	for _, s := range paper.SavedOn(st, mons) {
		if livefeed.Moving(s.Path) && startVideo(paper.MonitorNamed(mons, s.Monitor), s.Path, st) == nil {
			n++
		}
	}
	if err := st.Write(statePath()); err != nil {
		return n, err
	}
	if n > 0 {
		paper.SpawnWatcher(Watcher)
	}
	return n, nil
}

func (b Backend) Apply(w *backend.Wallpaper, monitor string) error {
	if !sys.IsFile(w.Path) {
		return backend.ErrNotFound(w.Path)
	}
	mons := b.Monitors()
	if len(mons) == 0 {
		return backend.ErrUnavailable("niri no responde (`niri msg outputs`)")
	}
	targets, err := backend.Targets(monitor, mons)
	if err != nil {
		return err
	}
	var only []string // nil = todas de una vez
	if monitor != "" {
		only = targets
	}
	st := sys.ReadState(statePath())
	if w.Kind == backend.Static {
		for _, t := range targets {
			paper.StopVideo(t, st)
		}
		if err := setImage(w.Path, only); err != nil {
			return err
		}
	} else {
		if f := paper.StillOf(w.Path); f != "" {
			setImage(f, only)
		}
		for _, t := range targets {
			if err := startVideo(paper.MonitorNamed(mons, t), w.Path, st); err != nil {
				return err
			}
		}
	}
	for _, t := range targets {
		st["mon."+t] = w.Path
	}
	if err := st.Write(statePath()); err != nil {
		return err
	}
	if w.Kind == backend.Video || w.Kind == backend.Scene {
		paper.SpawnWatcher(Watcher)
	}
	// Que el fondo vuelva al iniciar sesión (no en el modo prueba de la portable: solo esta sesión).
	if exe, err := sys.Self(); err == nil && !sys.Trial() {
		writeConfig(exe, st["gui"])
	}
	return nil
}

func (b Backend) Current(monitor string) (*backend.Wallpaper, error) {
	if monitor == "" {
		monitor = backend.PrimaryName(b.Monitors())
		if monitor == "" {
			return nil, nil
		}
	}
	if p, ok := sys.ReadState(statePath())["mon."+monitor]; ok {
		return backend.FromPath(p), nil
	}
	// Sin estado propio: lo que tenga Noctalia.
	if noctalia() {
		if p, err := sys.Run("noctalia", "msg", "wallpaper-get", monitor); err == nil {
			return backend.FromPath(strings.TrimSpace(p)), nil
		}
	}
	return nil, nil
}

// ── Configuración de niri: arranque y atajo ─────────────────────────────────

const (
	includeLine    = `include "wlselector.kdl"`
	includeComment = "// WLSelector (fondos y atajo Meta+Alt+W)" // desinstalar.sh la busca tal cual
)

// writeConfig pone en la configuración de niri el arranque (cli `_niri-restore`), la regla de la ventana y, si se
// conoce gui (la ruta de wlselector-gui), el atajo del selector rápido. Con niri 25.11 o más nuevo va en
// ~/.config/niri/wlselector.kdl, incluido desde config.kdl; con uno anterior, dentro de config.kdl (ver withLegacy).
// niri lo comprueba antes en una copia: si no lo acepta, no se toca nada (niri rechazaría la configuración entera).
// Devuelve el archivo con el atajo. Si config.kdl ya usa esa combinación, el atajo no se pone y se devuelve el error
// (lo demás sí). niri recarga su configuración solo.
func writeConfig(cli, gui string) (string, error) {
	dir := filepath.Join(sys.ConfigHome(), "niri")
	main := filepath.Join(dir, "config.kdl")
	if !sys.IsFile(main) {
		return "", backend.ErrUnavailable("no encuentro %s", main)
	}
	raw, err := os.ReadFile(main)
	if err != nil {
		return "", err
	}
	text, have := string(raw), detectFeatures()
	key, bind, clash := Shortcut(), "", error(nil)
	if gui != "" {
		if theirs, used := boundKeys(text)[combo(key)]; used {
			clash = fmt.Errorf("tu config.kdl ya usa %s (%s): elige otra combinación con «Cambiar atajo…»", Human(key), theirs)
		} else {
			title := ""
			if have.title {
				title = ` hotkey-overlay-title="WLSelector: selector rápido"`
			}
			bind = key + title + ` { spawn "` + gui + `" "--hud"; }`
		}
	}
	// La ventana principal se abre maximizada (ancho completo; la barra de Noctalia sigue visible). Solo esa: el
	// selector rápido es una capa aparte y los diálogos de archivos son del portal.
	block := "spawn-at-startup \"" + cli + "\" \"_niri-restore\"\n" +
		"\nwindow-rule {\n    match app-id=\"^wlselector$\" title=\"^WLSelector$\"\n    open-maximized true\n}\n"

	file := filepath.Join(dir, "wlselector.kdl")
	var newMain, newFile string
	if !have.include {
		newMain = withLegacy(withoutInclude(stripLegacy(text)), block, bind)
	} else {
		newMain = withInclude(stripLegacy(text))
		newFile = "// WLSelector: generado automáticamente. Para quitarlo, borra este archivo y la línea\n" +
			"// `" + includeLine + "` de config.kdl.\n\n" + block
		if bind != "" {
			newFile += "\nbinds {\n    " + bind + "\n}\n"
		}
	}
	oldFile, hadFile := os.ReadFile(file)
	if newMain == text && (hadFile == nil) == (newFile != "") && string(oldFile) == newFile {
		return shortcutFile(have, file, main), clash
	}
	// Si la configuración de ahora ya tenía un error (del usuario), no se puede comprobar la nueva: se escribe igual.
	if validate(main) == nil {
		if err := tryConfig(dir, newMain, newFile); err != nil {
			return "", err
		}
	}
	if newFile != "" {
		err = sys.WriteIfChanged(file, newFile)
	} else if hadFile == nil {
		err = os.Remove(file)
	}
	if err != nil {
		return "", err
	}
	if newMain != text {
		err = os.WriteFile(main, []byte(newMain), 0o644) // no WriteAtomic: config.kdl puede ser un enlace (dotfiles)
	}
	return shortcutFile(have, file, main), errors.Join(err, clash)
}

func shortcutFile(have features, file, main string) string {
	if have.include {
		return file
	}
	return main
}

// tryConfig comprueba con niri la configuración nueva en copias ocultas junto a config.kdl (así valen los include
// del usuario, que son relativos a esa carpeta). niri no las vigila: no se entera hasta que se escriben las de verdad.
func tryConfig(dir, main, file string) error {
	tmpMain, tmpFile := filepath.Join(dir, ".wlselector-comprobar-config.kdl"), filepath.Join(dir, ".wlselector-comprobar.kdl")
	defer os.Remove(tmpMain)
	defer os.Remove(tmpFile)
	if file != "" {
		if err := os.WriteFile(tmpFile, []byte(file), 0o644); err != nil {
			return err
		}
		main = strings.Replace(main, includeLine, `include "`+filepath.Base(tmpFile)+`"`, 1)
	}
	if err := os.WriteFile(tmpMain, []byte(main), 0o644); err != nil {
		return err
	}
	return validate(tmpMain)
}

// withInclude añade a config.kdl la línea que incluye wlselector.kdl (si no estaba). Las líneas en blanco del final
// (las deja quitar el bloque de NekoWall o de una instalación anterior) se cambian por una sola: así no se acumulan.
func withInclude(text string) string {
	for _, l := range sys.Lines(text) {
		if strings.TrimSpace(l) == includeLine {
			return text
		}
	}
	return appendBlock(text, includeComment+"\n"+includeLine)
}

// withoutInclude la quita (niri anterior a 25.11 no la entiende).
func withoutInclude(text string) string {
	var out []string
	for _, l := range strings.Split(text, "\n") {
		if t := strings.TrimSpace(l); t != includeLine && t != includeComment {
			out = append(out, l)
		}
	}
	return strings.Join(out, "\n")
}

// RegisterShortcut guarda la ruta de wlselector-gui y, si key no está vacío, el atajo nuevo; luego regenera la
// configuración de niri. Si niri no acepta el atajo nuevo, se queda el de antes.
func RegisterShortcut(cli, gui, key string) (string, error) {
	st := sys.ReadState(statePath())
	before := st["key"]
	if key != "" {
		if err := CheckKey(key); err != nil {
			return "", err
		}
		st["key"] = key
	}
	st["gui"] = gui
	if err := st.Write(statePath()); err != nil {
		return "", err
	}
	file, err := writeConfig(cli, gui)
	if err != nil && key != "" {
		st["key"] = before // la combinación nueva no quedó puesta: se vuelve a la anterior
		if before == "" {
			delete(st, "key")
		}
		st.Write(statePath())
		writeConfig(cli, gui)
	}
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("Atajo %s registrado en %s (niri lo aplica al momento)", Human(Shortcut()), file), nil
}

// ── Pausa del vídeo ─────────────────────────────────────────────────────────

func LoadSettings() pause.Settings        { return pause.LoadFile(statePath()) }
func SaveSettings(s pause.Settings) error { return pause.SaveFile(statePath(), s) }

// win es una ventana del escritorio activo de una pantalla.
type win struct {
	w, h    float64
	focused bool
	name    string // su programa (app_id) o su título
}

// shouldPause decide si pausar el vídeo de una pantalla de ow×oh (lógicos) con estas ventanas en su escritorio activo.
func shouldPause(mode int, wins []win, ow, oh float64) bool {
	_, ok := pausing(mode, wins, ow, oh)
	return ok
}

// pausing es la ventana por la que se pausa el vídeo, si hay una.
func pausing(mode int, wins []win, ow, oh float64) (win, bool) {
	if mode == pause.Never {
		return win{}, false
	}
	for _, w := range wins {
		// Maximizada o a pantalla completa: ocupa casi toda la pantalla (niri deja márgenes y la barra).
		big := w.w >= ow*0.85 && w.h >= oh*0.75
		if mode == pause.WhenVisible || mode == pause.WhenActive && w.focused || mode == pause.WhenBig && big {
			return w, true
		}
	}
	return win{}, false
}

// RunWatcher es `wlselector _niri-video`: pausa y reanuda cada vídeo según lo que lo tapa.
func RunWatcher() {
	query := func(what string) jsonv.V {
		out, _ := sys.Run("niri", "msg", "-j", what)
		v, _ := jsonv.Parse([]byte(out))
		return v
	}
	paper.Watch(statePath(), func(monitors []string, s pause.Settings) map[string]pause.Reason {
		low := s.LowBattery()
		outputs, workspaces, windows := query("outputs"), query("workspaces"), query("windows")
		want := map[string]pause.Reason{}
		for _, m := range monitors {
			l := outputs.Get(m, "logical")
			var active any
			for _, ws := range workspaces.List() {
				if ws.Get("output").StrOr("") == m && ws.Get("is_active").BoolOr(false) {
					active = ws.Get("id").Any
					break
				}
			}
			var wins []win
			for _, w := range windows.List() {
				if active != nil && w.Get("workspace_id").Any == active {
					size := w.Get("layout", "tile_size")
					name := w.Get("app_id").StrOr("")
					if name == "" {
						name = w.Get("title").StrOr("")
					}
					wins = append(wins, win{size.At(0).NumOr(0), size.At(1).NumOr(0), w.Get("is_focused").BoolOr(false), name})
				}
			}
			if low {
				want[m] = pause.Reason{Kind: pause.ByBattery}
			} else if w, ok := pausing(s.Mode, wins, l.Get("width").NumOr(1), l.Get("height").NumOr(1)); ok {
				want[m] = pause.WindowReason(s.Mode, w.name)
			} else {
				want[m] = pause.Reason{}
			}
		}
		return want
	})
}
