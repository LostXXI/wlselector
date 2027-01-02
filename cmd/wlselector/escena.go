// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"image"
	"image/png"
	"os"
	"os/signal"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/LostXXI/wlselector/internal/audio"
	"github.com/LostXXI/wlselector/internal/backend"
	"github.com/LostXXI/wlselector/internal/core"
	"github.com/LostXXI/wlselector/internal/gnome"
	"github.com/LostXXI/wlselector/internal/gpu"
	"github.com/LostXXI/wlselector/internal/livefeed"
	"github.com/LostXXI/wlselector/internal/media"
	"github.com/LostXXI/wlselector/internal/plasma"
	"github.com/LostXXI/wlselector/internal/scene"
	"github.com/LostXXI/wlselector/internal/steam"
	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/wayfire"
	"github.com/LostXXI/wlselector/internal/wl"
	"github.com/LostXXI/wlselector/internal/xwin"
)

// `wlselector scene props|set|reset|frame`: las propiedades de una escena de Wallpaper Engine (las opciones que deja
// cambiar su autor) y un fotograma para la vista previa. La escena se indica con su carpeta, su id de la biblioteca o
// su número del Workshop.

func (a *app) cmdScene(o options) error {
	args := o.args()
	if len(args) > 0 && args[0] == "settings" {
		return a.sceneSettingsCmd(o)
	}
	if len(args) < 2 {
		return errors.New("uso: wlselector scene props|set|reset|frame <escena> …")
	}
	dir, err := a.sceneDir(args[1])
	if err != nil {
		return err
	}
	key := sceneKey(dir)
	switch args[0] {
	case "props":
		return a.sceneProps(dir, key)
	case "set":
		props, err := sceneOptions(dir)
		if err != nil {
			return err
		}
		user := loadSceneValues(key)
		if o.has("--replace") { // solo quedan las que se dan (las demás, como las dejó el autor)
			kept := scene.Values{}
			for _, p := range props { // menos las que la ventana aún no sabe cambiar (una imagen elegida aquí)
				if v, ok := user[p.Name]; ok && p.HasValue() && !p.Editable() {
					kept[p.Name] = v
				}
			}
			user = kept
		}
		for _, kv := range args[2:] {
			name, value, ok := strings.Cut(kv, "=")
			if !ok {
				return fmt.Errorf("«%s»: escribe nombre=valor", kv)
			}
			p, found := findProperty(props, name)
			if !found {
				return fmt.Errorf("la escena no tiene la propiedad «%s»", name)
			}
			v, err := p.Parse(value)
			if err != nil {
				return err
			}
			user[name] = v
		}
		if err := saveSceneValues(key, user); err != nil {
			return err
		}
		return a.sceneProps(dir, key)
	case "reset":
		user := loadSceneValues(key)
		if len(args) == 2 {
			clear(user)
		}
		for _, name := range args[2:] {
			delete(user, name)
		}
		if err := saveSceneValues(key, user); err != nil {
			return err
		}
		return a.sceneProps(dir, key)
	case "frame":
		return a.sceneFrame(dir, key, o)
	}
	return fmt.Errorf("«%s» no es una orden de scene (props, set, reset, frame)", args[0])
}

// sceneDir encuentra la carpeta de la escena: una carpeta (o su project.json), un fondo de la biblioteca o un número
// del Workshop que ya esté en el equipo.
func (a *app) sceneDir(arg string) (string, error) {
	dir, err := a.findSceneDir(arg)
	if err != nil {
		return "", err
	}
	return drawnFolder(dir)
}

// drawnFolder es la carpeta con la que se dibuja la escena de dir: la misma o, si es una plantilla con su fondo base
// al lado, la que junta los dos (steam.PresetScene).
func drawnFolder(dir string) (string, error) {
	merged, ok, err := steam.PresetScene(dir)
	switch {
	case !ok:
		return dir, nil
	case err != nil:
		return "", err
	}
	return merged, nil
}

func (a *app) findSceneDir(arg string) (string, error) {
	if st, err := os.Stat(arg); err == nil {
		dir := arg
		if !st.IsDir() {
			dir = filepath.Dir(arg)
		}
		if abs, err := filepath.Abs(dir); err == nil {
			dir = abs
		}
		if sys.IsFile(filepath.Join(dir, "project.json")) {
			return dir, nil
		}
		return "", fmt.Errorf("%s no es la carpeta de una escena (falta project.json)", arg)
	}
	if e, err := a.Library.Get(arg); err == nil && e != nil && filepath.Base(e.Path) == "project.json" {
		return filepath.Dir(e.Path), nil
	}
	if _, err := strconv.ParseUint(arg, 10, 64); err == nil {
		if dir := steam.LocalDir(arg); dir != "" {
			return dir, nil
		}
	}
	return "", fmt.Errorf("no encuentro la escena «%s» (una carpeta, un fondo de la biblioteca o un número del Workshop)", arg)
}

// sceneKey identifica la escena para guardar sus valores: su número del Workshop (sigue igual aunque se mueva la
// carpeta) o, si no tiene, su ruta.
func sceneKey(dir string) string {
	var p struct {
		WorkshopID any `json:"workshopid"`
	}
	if b, err := os.ReadFile(filepath.Join(dir, "project.json")); err == nil {
		json.Unmarshal([]byte(strings.TrimPrefix(string(b), "\ufeff")), &p)
	}
	switch id := p.WorkshopID.(type) {
	case string:
		if id != "" {
			return id
		}
	case float64:
		return strconv.FormatFloat(id, 'f', 0, 64)
	}
	return backend.IDForPath(dir)
}

func sceneValuesFile(key string) string {
	return filepath.Join(sys.ConfigDir(), "escenas", key+".json")
}

// sceneStorageFile es donde los scripts de la escena guardan lo suyo (localStorage): botones pulsados, capas
// arrastradas…
func sceneStorageFile(key string) string {
	return filepath.Join(sys.DataDir(), "escenas", key+".almacen.json")
}

// loadSceneValues son los valores que eligió el usuario (vacío si no cambió nada). Las opciones propias se llamaban
// «nekowall_…» cuando el programa se llamaba NekoWall: se leen con su nombre de ahora.
func loadSceneValues(key string) scene.Values {
	v := scene.Values{}
	if b, err := os.ReadFile(sceneValuesFile(key)); err == nil {
		json.Unmarshal(b, &v)
	}
	for k, val := range v {
		if rest, ok := strings.CutPrefix(k, sys.LegacyName+"_"); ok {
			if _, has := v[sys.Name+"_"+rest]; !has {
				v[sys.Name+"_"+rest] = val
			}
			delete(v, k)
		}
	}
	return v
}

func saveSceneValues(key string, v scene.Values) error {
	f := sceneValuesFile(key)
	if len(v) == 0 {
		if err := os.Remove(f); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(f), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(v, "", "  ")
	return os.WriteFile(f, append(b, '\n'), 0o644)
}

func findProperty(props []scene.Property, name string) (scene.Property, bool) {
	for _, p := range props {
		if p.Name == name && p.HasValue() {
			return p, true
		}
	}
	return scene.Property{}, false
}

// featureName es el nombre para el usuario de lo que enciende un interruptor (ver scene.Features).
func featureName(f string) string {
	return map[string]string{scene.FeatureMusic: "reproductor de música", scene.FeatureClock: "reloj",
		scene.FeatureFPS: "contador de FPS", scene.FeatureAudio: "reacciona al sonido", scene.FeatureMouse: "sigue al ratón"}[f]
}

// sceneProps muestra las propiedades con sus valores (los del usuario o, si no los cambió, los del autor).
func (a *app) sceneProps(dir, key string) error {
	props, err := sceneOptions(dir)
	if err != nil {
		return err
	}
	user := loadSceneValues(key)
	vals := scene.Merge(props, user)
	features := scene.Features(dir) // qué enciende cada interruptor (reloj, reproductor…): su nombre no siempre lo dice
	for _, p := range props {
		if features[p.Name] == "" && p.Type == "bool" {
			if f := scene.FeatureOfName(p.Name, p.Label+" "+p.Original); f != "" {
				features[p.Name] = f
			}
		}
	}
	var missing []string
	width, height := 1920.0, 1080.0
	if we := steam.EngineAssetsFor(dir); we != "" {
		if s, err := scene.LoadWith(dir, we, user); err == nil {
			missing, width, height = s.Missing, s.Width, s.Height
			s.Close()
		}
	}
	if a.json {
		list := []any{}
		for _, p := range props {
			_, changed := user[p.Name]
			list = append(list, map[string]any{"name": p.Name, "type": p.Type, "label": p.Label, "original": p.Original,
				"feature": features[p.Name], "default": p.Value,
				"value": vals[p.Name], "changed": changed, "editable": p.Editable(), "shown": p.Shown(vals), "condition": p.Condition,
				"min": p.Min, "max": p.Max, "step": p.Step, "precision": p.Precision, "options": p.Options})
		}
		if missing == nil {
			missing = []string{}
		}
		printJSON(map[string]any{"key": key, "dir": dir, "title": sceneTitle(dir), "properties": list, "missing": missing,
			"engine": steam.EngineAssetsFor(dir) != "", "width": width, "height": height})
		return nil
	}
	fmt.Println("Escena:", sceneTitle(dir))
	if len(props) == 0 {
		fmt.Println("No tiene opciones.")
	}
	for _, p := range props {
		if !p.Shown(vals) {
			continue
		}
		switch {
		case p.Type == "group":
			fmt.Printf("\n%s\n", p.Label)
		case !p.HasValue():
			if p.Type != "text" {
				fmt.Printf("  %s (%s: aún no se puede cambiar)\n", p.Label, p.Type)
			}
		default:
			mark := ""
			if _, ok := user[p.Name]; ok {
				mark = "  (cambiado)"
			}
			if f := features[p.Name]; f != "" && p.Type == "bool" {
				mark += "  ← " + featureName(f)
			}
			fmt.Printf("  %-22s %-10s %s%s\n", p.Name, p.Type, describeValue(p, vals[p.Name]), mark)
		}
	}
	if len(missing) > 0 {
		fmt.Println("\nAún no se dibujan:", strings.Join(missing, ", "))
	}
	return nil
}

// describeValue escribe el valor para la terminal, con lo que admite («1–10», las opciones).
func describeValue(p scene.Property, v any) string {
	switch p.Type {
	case "slider":
		return fmt.Sprintf("%v  (%v–%v)", v, p.Min, p.Max)
	case "combo":
		var opts []string
		cur := fmt.Sprint(v)
		for _, o := range p.Options {
			if o.Value == cur {
				opts = append(opts, "["+o.Label+"]")
			} else {
				opts = append(opts, o.Label)
			}
		}
		return strings.Join(opts, " · ")
	case "bool":
		if v == true {
			return "on"
		}
		return "off"
	case "scenetexture": // un archivo de la carpeta de la escena, o la imagen del autor
		if v == "" || v == nil {
			return "(la del autor)  · archivo de la carpeta de la escena"
		}
		return fmt.Sprintf("%v  · archivo de la carpeta de la escena", v)
	}
	return fmt.Sprintf("%v", v)
}

func sceneTitle(dir string) string {
	if p, err := steam.ReadProject(dir); err == nil && p.Title != "" {
		return p.Title
	}
	return filepath.Base(dir)
}

// sceneFrame dibuja un fotograma en un PNG: --out archivo, --size 640x360, --time segundos y --set nombre=valor (para
// la vista previa: valores que aún no se guardan).
func (a *app) sceneFrame(dir, key string, o options) error {
	out, ok := o.value("--out")
	if !ok || out == "" {
		return errors.New("falta --out archivo.png")
	}
	w, h := 640, 360
	if s, ok := o.value("--size"); ok {
		if _, err := fmt.Sscanf(s, "%dx%d", &w, &h); err != nil || w <= 0 || h <= 0 || w > 7680 || h > 4320 {
			return fmt.Errorf("--size espera ANCHOxALTO, no «%s»", s)
		}
	}
	t, err := o.number("--time")
	if err != nil {
		return err
	}
	at := 1.5
	if t != nil {
		at = *t
	}
	we := steam.EngineAssetsFor(dir)
	if we == "" {
		return errNeedEngine
	}
	user := loadSceneValues(key)
	props, _ := sceneOptions(dir)
	applySetOptions(o, props, user)
	s, err := scene.LoadWith(dir, we, user)
	if err != nil {
		return err
	}
	defer s.Close()
	s.SetCamera(sceneCameraZoom(user, loadSceneSettings())) // con el ratón en el centro: lo que deja ver la ampliación
	pix, err := s.Still(scene.Options{Width: w, Height: h}, at)
	if err != nil {
		return err
	}
	return writeOpaquePNG(out, pix, w, h)
}

// applySetOptions pasa a user los valores de las opciones «--set nombre=valor» que son propiedades de la escena.
func applySetOptions(o options, props []scene.Property, user scene.Values) {
	for i, arg := range o {
		if arg != "--set" || i+1 >= len(o) {
			continue
		}
		name, value, _ := strings.Cut(o[i+1], "=")
		p, found := findProperty(props, name)
		if !found {
			continue
		}
		if v, err := p.Parse(value); err == nil {
			user[name] = v
		}
	}
}

// writeOpaquePNG guarda una imagen RGBA (w×h) en PNG, sin transparencia. Se escribe aparte y se cambia de nombre al
// final: quien la lea nunca ve una a medias.
func writeOpaquePNG(out string, pix []byte, w, h int) error {
	img := &image.NRGBA{Pix: pix, Stride: w * 4, Rect: image.Rect(0, 0, w, h)}
	for i := 3; i < len(img.Pix); i += 4 {
		img.Pix[i] = 255
	}
	tmp := out + ".tmp"
	f, err := os.Create(tmp)
	if err != nil {
		return err
	}
	if err := png.Encode(f, img); err != nil {
		f.Close()
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return os.Rename(tmp, out)
}

// ── Ponerla en el escritorio ────────────────────────────────────────────────

// sceneRenderVersion cambia cuando cambia cómo se graban las escenas: los bucles de antes se vuelven a grabar.
const sceneRenderVersion = "4" // 2: modos de mezcla de color; 3: textos, scripts, shaders relajados, efectos animados y zoom; 4: modelos 3D y luces

// Duración del bucle de las escenas y del fundido entre su final y su principio.
const (
	sceneSeconds = 30
	sceneFade    = 2
)

// sceneVideo es el vídeo que se pone en el escritorio para la escena (su project.json): su bucle de 30 s dibujado con
// las opciones elegidas, a la altura de la pantalla más alta. Se graba una vez por cada combinación de opciones; si ya
// existe, se usa tal cual.
func (a *app) sceneVideo(path string) (string, error) {
	dir, err := drawnFolder(filepath.Dir(path))
	if err != nil {
		return "", err
	}
	we := steam.EngineAssetsFor(dir)
	if we == "" {
		return "", errNeedEngine
	}
	sc, err := loadLive(dir, we)
	if err != nil {
		return "", err
	}
	defer sc.Close()
	h := 0
	for _, m := range a.Backend.Monitors() {
		h = max(h, m.Height)
	}
	if h <= 0 {
		h = 1080
	}
	h, fps := min(h, 2160), 30
	if gpu.Old() {
		h, fps = min(h, gpu.MaxHeight), min(fps, gpu.MaxFps)
	}
	h &^= 1
	w := int(float64(h)*sc.Width/sc.Height) &^ 1
	info := hardware()
	target := info.Target("auto", "", 8, true)
	codec := append(encoderArgs(target, !info.HWDecodes(target, 8)), "-pix_fmt", "yuv420p")

	sum := fnv.New64a()
	vals, _ := json.Marshal(sc.Values) // las claves salen ordenadas: el mismo resumen para las mismas opciones
	fmt.Fprintf(sum, "%s|%s|%dx%d@%d|%s", sceneRenderVersion, vals, w, h, fps, strings.Join(codec, " "))
	for _, f := range []string{backend.SceneFile, "scene.pkg", "scene.json"} {
		if st, err := os.Stat(filepath.Join(dir, f)); err == nil {
			fmt.Fprintf(sum, "|%s:%d:%d", f, st.Size(), st.ModTime().UnixNano())
		}
	}
	out := core.SceneVideoPath(path, fmt.Sprintf("%016x", sum.Sum64()))
	if sys.NotEmpty(out) {
		return out, nil
	}
	if err := os.MkdirAll(filepath.Dir(out), 0o755); err != nil {
		return "", err
	}
	tmp := filepath.Join(filepath.Dir(out), ".grabando-"+filepath.Base(out))
	defer os.Remove(tmp)
	if a.progress {
		wholeBar.report(0)
	} else if !a.json {
		fmt.Fprintf(os.Stderr, "Dibujando «%s» con sus opciones (%d×%d, %d s en bucle; solo la primera vez)…\n", sceneTitle(dir), w, h, sceneSeconds)
	}
	last := -1
	err = sc.Encode(context.Background(), scene.Options{Width: w, Height: h, FPS: fps, Seconds: sceneSeconds, Fade: sceneFade},
		tmp, codec, func(f float64) {
			if pct := int(f * 99); a.progress && pct != last {
				last = pct
				wholeBar.report(pct)
			}
		})
	if err != nil {
		return "", err
	}
	return out, os.Rename(tmp, out)
}

// ── En vivo ─────────────────────────────────────────────────────────────────

// liveScene es `wlselector _scene <escena> --shm archivo --size ANCHOxALTO [--fps N]`: dibuja la escena en vivo en esa
// memoria compartida (la lanza quien la muestra, p. ej. el complemento de fondo de Plasma) hasta que la cierren o el
// lector desaparezca. Con `--fifo tubería [--at X,Y]` la escribe en vídeo y4m para mpv (X11 y Wayland, ver
// internal/livefeed); --at es dónde está la pantalla, para el ratón en X11.
func liveScene(o options) error {
	args := o.args()
	if len(args) < 1 {
		return errors.New("uso: wlselector _scene <escena> (--shm archivo | --fifo tubería) --size ANCHOxALTO [--fps N]")
	}
	path := args[0]
	dir := path
	if filepath.Base(path) == backend.SceneFile {
		dir = filepath.Dir(path)
	}
	dir, err := drawnFolder(dir)
	if err != nil {
		return err
	}
	out, _ := o.value("--shm")
	fifo, _ := o.value("--fifo")
	if out == "" && fifo == "" {
		return errors.New("falta --shm o --fifo")
	}
	settings := loadSceneSettings()
	w, h := 1920, 1080
	if s, ok := o.value("--size"); ok {
		if _, err := fmt.Sscanf(s, "%dx%d", &w, &h); err != nil || w <= 0 || h <= 0 || w > 7680 || h > 4320 {
			return fmt.Errorf("--size espera ANCHOxALTO, no «%s»", s)
		}
	}
	fps, err := o.integer("--fps", settings.FPS)
	if err != nil {
		return err
	}
	fps = max(1, min(fps, 144))
	screenW, screenH := w, h
	quality := settings.Quality
	if q, err := o.number("--quality"); err == nil && q != nil {
		quality = *q
	}
	if quality > 0 && quality < 1 { // dibujar más pequeño y ampliar
		w, h = max(2, int(float64(w)*quality)), max(2, int(float64(h)*quality))
	}
	w, h = w&^1, h&^1
	if fifo != "" {
		return fifoScene(path, dir, fifo, w, h, fps, screenW, screenH, o)
	}
	shm, err := scene.CreateShm(out, w, h)
	if err != nil {
		return err
	}
	defer shm.Close()
	fail := func(err error) error { shm.SetStatus(2, fps, err.Error()); time.Sleep(30 * time.Second); return err }
	we := steam.EngineAssetsFor(dir)
	if we == "" {
		return fail(errNeedEngine)
	}
	sc, err := loadLive(dir, we)
	if err != nil {
		return fail(err)
	}
	defer sc.Close()
	sc.Storage = sceneStorageFile(sceneKey(dir))
	sc.StillOut = livefeed.StillPath(path) // para ponerla debajo la próxima vez, sin esperar a dibujarla
	if settings.Sound {
		a := audio.New()
		defer a.Close()
		sc.Sound = a
	}
	defer sceneSounds(sc)()
	defer sceneMedia(sc, settings.Media)()
	defer sceneCamera(sc, sceneKey(dir))()
	stop := make(chan struct{})
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGTERM, syscall.SIGINT, syscall.SIGHUP)
	go func() { <-sig; close(stop) }()
	return sc.RunLive(shm, fps, stop)
}

// sceneSounds hace sonar la música y los sonidos que trae la escena si está encendido en Ajustes (ver playing), al
// día mientras se ve. Devuelve con qué pararlos. Sin mpv, la escena no suena.
func sceneSounds(sc *scene.Scene) func() {
	if !sc.HasSounds() {
		return func() {}
	}
	p := audio.NewPlayer()
	if !p.Available() {
		p.Close()
		return func() {}
	}
	sc.Player = p
	apply := func() { p.SetLevel(loadSceneSettings().playing()) }
	apply()
	done := make(chan struct{})
	go func() {
		t := time.NewTicker(2 * time.Second)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				apply()
			}
		}
	}()
	return func() { close(done); p.Close() }
}

// sceneMedia sigue lo que suena en los reproductores del escritorio (MPRIS) si la escena lo usa y no se apagó en
// Ajustes; las portadas, solo si las muestra o usa sus colores. Devuelve con qué dejar de seguirlo.
func sceneMedia(sc *scene.Scene, on bool) func() {
	uses, art := sc.UsesMedia()
	if !on || !uses {
		return func() {}
	}
	w := media.Watch(art)
	sc.Media = w
	return w.Close
}

// fifoScene dibuja la escena en vivo en la tubería que lee mpv. Sin manejar SIGTERM: puede estar esperando a que mpv
// lea (en pausa) y así se cierra en el acto. Si no se puede dibujar (faltan los archivos de Wallpaper Engine, la
// escena está rota, la gráfica no deja…), pone su vista previa quieta: mejor eso que el fondo en negro. Lo mismo si
// se queda atascada sin dibujar el primer fotograma (ver sceneWatchdog). Lo que dice va al registro de la escena
// (livefeed.LogPath: ~/.cache/wlselector/escena-<pantalla>.log).
func fifoScene(path, dir, fifo string, w, h, fps, screenW, screenH int, o options) (err error) {
	if o.has("--still") { // la puso sceneWatchdog: la escena se atascó
		return stillScene(dir, fifo, w, h, errors.New("la escena se quedó atascada"))
	}
	logf("escena %s (%d×%d a %d fps)", path, w, h, fps)
	first := make(chan struct{})
	limit := sceneStartLimit
	if d, err := time.ParseDuration(os.Getenv("WLSELECTOR_SCENE_START_LIMIT")); err == nil { // pruebas: simular un atasco
		limit = d
	}
	go sceneWatchdog(first, limit)
	err = func() (err error) {
		defer func() {
			if r := recover(); r != nil {
				err = fmt.Errorf("la escena se cayó: %v\n%s", r, debug.Stack())
			}
		}()
		return fifoSceneLive(path, dir, fifo, w, h, fps, screenW, screenH, o, func() {
			close(first)
			logf("primer fotograma dibujado")
		})
	}()
	if err == nil {
		return nil
	}
	if _, gone := os.Stat(fifo); gone != nil { // la cerraron (se puso otro fondo): nada que hacer
		return err
	}
	return stillScene(dir, fifo, w, h, err)
}

// sceneStartLimit es cuánto puede tardar la escena en dibujar su primer fotograma (leer y descomprimir las texturas de
// las grandes lleva unos segundos en un equipo lento).
const sceneStartLimit = 25 * time.Second

// sceneWatchdog: si la escena no dibuja su primer fotograma a tiempo (se quedó atascada en la gráfica, el sonido…),
// apunta en el registro dónde estaba cada hilo y vuelve a arrancar este mismo proceso con --still: pone la vista previa
// quieta. Sin esto, mpv esperaba para siempre y el fondo se quedaba en negro.
func sceneWatchdog(first <-chan struct{}, limit time.Duration) {
	select {
	case <-first:
		return
	case <-time.After(limit):
	}
	buf := make([]byte, 1<<20)
	logf("la escena no dibujó su primer fotograma en %v; dónde estaba:\n%s", limit, buf[:runtime.Stack(buf, true)])
	exe, err := os.Executable()
	if err != nil {
		logf("no se pudo poner la vista previa: %v", err)
		return
	}
	args := append(slices.Clone(os.Args), "--still")
	if err := syscall.Exec(exe, args, os.Environ()); err != nil {
		logf("no se pudo poner la vista previa: %v", err)
	}
}

// stillScene pone la vista previa quieta de la escena en la tubería (porque no se pudo dibujar: why).
func stillScene(dir, fifo string, w, h int, why error) error {
	preview := scene.PreviewOf(dir)
	if preview == "" {
		logf("%v; y no tiene vista previa", why)
		return why
	}
	logf("%v; se pone su vista previa quieta", why)
	if e := scene.RunStillFifo(fifo, preview, w, h, 30*time.Second, nil); e != nil {
		logf("tampoco se pudo poner la vista previa: %v", e)
	}
	return why
}

// loadLive abre la escena para ponerla en vivo, con las opciones del usuario. Una que aún no se puede dibujar (una 3D)
// da error: quien la pone, pone entonces su vista previa.
func loadLive(dir, we string) (*scene.Scene, error) {
	sc, err := scene.LoadWith(dir, we, loadSceneValues(sceneKey(dir)))
	if err != nil {
		return nil, fmt.Errorf("no se pudo leer la escena: %w", err)
	}
	if err := sc.Drawable(); err != nil {
		sc.Close()
		return nil, err
	}
	return sc, nil
}

// logf escribe en el registro de la escena (su salida de errores: ver livefeed.Start), con la hora.
func logf(format string, a ...any) {
	fmt.Fprintf(os.Stderr, "%s wlselector: %s\n", time.Now().Format("15:04:05.000"), fmt.Sprintf(format, a...))
}

func fifoSceneLive(path, dir, fifo string, w, h, fps, screenW, screenH int, o options, firstFrame func()) error {
	we := steam.EngineAssetsFor(dir)
	if we == "" {
		return errNeedEngine
	}
	logf("Wallpaper Engine: %s", we)
	sc, err := loadLive(dir, we)
	if err != nil {
		return err
	}
	defer sc.Close()
	if len(sc.Missing) > 0 {
		logf("le faltan %d archivos: %s", len(sc.Missing), strings.Join(sc.Missing[:min(len(sc.Missing), 10)], ", "))
	}
	sc.FirstFrame = firstFrame
	sc.Storage = sceneStorageFile(sceneKey(dir))
	sc.StillOut = livefeed.StillPath(path) // para ponerla debajo la próxima vez, sin esperar a dibujarla
	settings := loadSceneSettings()
	if settings.Sound {
		a := audio.New()
		defer a.Close()
		sc.Sound = a
	}
	defer sceneSounds(sc)()
	defer sceneMedia(sc, settings.Media)()
	defer sceneCamera(sc, sceneKey(dir))()
	var mouse func() scene.Pointer
	var reader func()
	if layer, ok := o.value("--layer"); ok && os.Getenv("WAYLAND_DISPLAY") != "" {
		// Wayland: una capa transparente sobre el fondo recibe el ratón (ver internal/wl). Se crea un segundo después
		// de que mpv abra la tubería, y otra vez si se reinicia: así queda encima de la capa del vídeo (en algunos
		// compositores, como Wayfire, la de encima se queda el ratón aunque la del vídeo no lo quiera).
		output, _ := o.value("--output")
		l := uint32(wl.LayerBackground)
		if layer == "bottom" {
			l = wl.LayerBottom
		}
		var p *wl.Pointer
		var due time.Time
		tries := 0
		defer func() { p.Close() }()
		reader = func() {
			p.Close()
			p, due, tries = nil, time.Now().Add(time.Second), 0
		}
		mouse = func() scene.Pointer {
			if p != nil && p.Err() == nil {
				x, y, over := p.At()
				down, presses := p.Button()
				return scene.Pointer{X: x, Y: y, In: over, Free: over, Down: down, Presses: presses}
			}
			if due.IsZero() || time.Now().Before(due) || tries >= 3 {
				return scene.Pointer{}
			}
			p.Close()
			var err error
			if p, err = wl.Watch(output, l); err != nil {
				fmt.Fprintln(os.Stderr, "wlselector: la escena va sin ratón:", err)
				p = nil
			}
			tries++
			due = time.Now().Add(5 * time.Second) // si se corta, se reintenta (pocas veces)
			return scene.Pointer{}
		}
	} else if output, ok := o.value("--output"); ok && os.Getenv("WAYLAND_DISPLAY") != "" && wayfire.Socket() != "" {
		// Wayfire sin la capa del ratón (con pcmanfm-qt se quedaría los clics de sus iconos): se le pregunta dónde
		// está. Sin clics, pero la escena sigue al ratón (paralaje, efectos, scripts). Si se corta, se reintenta.
		var p *wayfire.Pointer
		var due time.Time
		defer func() { p.Close() }()
		mouse = func() scene.Pointer {
			if p != nil && p.Err() == nil {
				x, y, in, free := p.At()
				return scene.Pointer{X: x, Y: y, In: in, Free: free}
			}
			if time.Now().Before(due) {
				return scene.Pointer{}
			}
			p.Close()
			var err error
			if p, err = wayfire.WatchPointer(output); err != nil {
				if due.IsZero() {
					fmt.Fprintln(os.Stderr, "wlselector: la escena va sin ratón:", err)
				}
				p = nil
			}
			due = time.Now().Add(5 * time.Second)
			return scene.Pointer{}
		}
	} else if at, ok := o.value("--at"); ok && os.Getenv("WAYLAND_DISPLAY") == "" {
		var mx, my int
		if _, err := fmt.Sscanf(at, "%d,%d", &mx, &my); err == nil {
			// X11: se le pregunta al servidor. Cinnamon con Wayland (por Xwayland, que no ve el ratón encima de los iconos
			// de Nemo): a Cinnamon; si no contesta, como en X11.
			var state func() (xwin.PointerState, bool)
			if gnome.CinnamonWayland() {
				if c, err := gnome.WatchCinnamonPointer(); err == nil {
					defer c.Close()
					state = c.State
				} else {
					fmt.Fprintln(os.Stderr, "wlselector: Cinnamon no dice dónde está el ratón; se lee de Xwayland:", err)
				}
			}
			if state == nil {
				p := xwin.NewPointer()
				defer p.Close()
				state = p.State
			}
			mouse = func() scene.Pointer {
				st, ok := state()
				fx, fy := float64(st.X-mx)/float64(screenW), float64(st.Y-my)/float64(screenH)
				in := ok && fx >= 0 && fx <= 1 && fy >= 0 && fy <= 1
				return scene.Pointer{X: fx, Y: fy, In: in, Free: in && st.Desktop, Down: st.Down}
			}
		}
	}
	// Si nadie la lee en medio minuto (mpv se cerró sin avisar), se acaba.
	return sc.RunFifo(fifo, w, h, fps, 30*time.Second, mouse, reader, nil)
}

// ── Ajustes generales de las escenas ────────────────────────────────────────

// sceneSettings son los ajustes de todas las escenas: en vivo (si el escritorio sabe) o su bucle grabado, ritmo y
// calidad (dibujar más pequeño y ampliar: gasta menos).
type sceneSettings struct {
	Live    bool    `json:"live"`
	FPS     int     `json:"fps"`
	Quality float64 `json:"quality"`
	Sound   bool    `json:"sound"` // lo que reacciona a la música escucha lo que suena (internal/audio)
	// Media: las escenas con «integración multimedia» saben qué suena en los reproductores (internal/media)
	Media bool `json:"media"`
	// Camera: la cámara sigue al ratón (en vivo), con la escena ampliada CameraZoom % (ver camara.go)
	Camera     bool `json:"camera"`
	CameraZoom int  `json:"cameraZoom"`
	// GPU: con qué gráfica se dibujan: gpu.PreferAuto (la dedicada si hay dos) o gpu.PreferIntegrated
	GPU string `json:"gpu"`
	// Play: suenan la música y los sonidos que traen las escenas, a PlayVolume %. Sin elegir (nil), como el sonido de
	// los vídeos (lo que se usaba antes de tener su propio ajuste).
	Play       *bool `json:"play,omitempty"`
	PlayVolume *int  `json:"playVolume,omitempty"`
}

// playing dice si suenan la música y los sonidos de las escenas, y a qué volumen.
func (s sceneSettings) playing() (on bool, volume int) {
	on, volume = false, 50
	if s.Play == nil || s.PlayVolume == nil {
		if load, _, _, ok := videoSettings(detectBackend()); ok {
			v := load()
			on, volume = v.Sound, v.Volume
		}
	}
	if s.Play != nil {
		on = *s.Play
	}
	if s.PlayVolume != nil {
		volume = min(max(*s.PlayVolume, 0), 100)
	}
	return on, volume
}

// sceneDevice es la gráfica con la que se dibujan las escenas (ver gpu.ForScenes): el motor de escenas la pide al
// crear su contexto.
func sceneDevice() string { return gpu.ForScenes(loadSceneSettings().GPU) }

func init() { scene.ChooseDevice = sceneDevice }

func sceneSettingsFile() string { return filepath.Join(sys.ConfigDir(), "escenas", "ajustes.json") }

func loadSceneSettings() sceneSettings {
	s := sceneSettings{Live: true, FPS: 30, Quality: 1, Sound: true, Media: true, CameraZoom: cameraZoomDefault,
		GPU: gpu.PreferAuto}
	if b, err := os.ReadFile(sceneSettingsFile()); err == nil {
		json.Unmarshal(b, &s)
	}
	s.FPS = max(5, min(s.FPS, 144))
	if s.CameraZoom < cameraZoomMin || s.CameraZoom > cameraZoomMax {
		s.CameraZoom = cameraZoomDefault
	}
	if s.Quality < 0.25 || s.Quality > 1 {
		s.Quality = 1
	}
	if s.GPU != gpu.PreferIntegrated {
		s.GPU = gpu.PreferAuto
	}
	return s
}

// sceneLive dice si las escenas van en vivo (y deja el ritmo y la calidad para el escritorio). Con una gráfica
// antigua, siempre el bucle grabado: dibujar en vivo la ahogaría.
func (a *app) sceneLive() bool {
	s := loadSceneSettings()
	plasma.SceneSettings.FPS, plasma.SceneSettings.Quality = s.FPS, s.Quality
	return s.Live && !gpu.Old()
}

// sceneSettingsCmd es `wlselector scene settings [--live on|off] [--fps N] [--quality 0.25-1] [--sound on|off]
// [--media on|off] [--camera on|off] [--camera-zoom 105-130] [--gpu auto|integrada] [--play on|off] [--play-volume 0-100]`.
func (a *app) sceneSettingsCmd(o options) error {
	s := loadSceneSettings()
	changed, err := s.readOptions(o)
	if err != nil {
		return err
	}
	if changed {
		if err := saveSceneSettings(s); err != nil {
			return err
		}
	}
	scener, canLive := a.Backend.(backend.LiveScener)
	live := canLive && scener.LiveScenes()
	if a.json {
		used, dedicated := sceneGPUs()
		play, volume := s.playing()
		printJSON(map[string]any{"play": play, "playVolume": volume, "live": s.Live, "fps": s.FPS, "quality": s.Quality, "sound": s.Sound, "media": s.Media, "desktopLive": live,
			"oldGpu": gpu.Old(), "camera": s.Camera, "cameraZoom": s.CameraZoom, "gpu": s.GPU, "gpuUsed": used,
			"hasDedicated": dedicated})
		return nil
	}
	fmt.Println(s.describe(live))
	return nil
}

// readOptions cambia los ajustes que se pasan (--live, --sound, --media, --camera, --play on|off, --camera-zoom,
// --play-volume, --fps y --quality). changed: se cambió alguno.
func (s *sceneSettings) readOptions(o options) (changed bool, err error) {
	for _, t := range []struct {
		name string
		dst  *bool
	}{{"--live", &s.Live}, {"--sound", &s.Sound}, {"--media", &s.Media}, {"--camera", &s.Camera}} {
		set, err := o.toggle(t.name, t.dst)
		if err != nil {
			return false, err
		}
		changed = changed || set
	}
	play, volume := s.playing()
	if set, err := o.toggle("--play", &play); err != nil {
		return false, err
	} else if set {
		s.Play, changed = &play, true
	}
	if set, err := o.between("--play-volume", 0, 100, &volume); err != nil {
		return false, err
	} else if set {
		s.PlayVolume, changed = &volume, true
	}
	for _, t := range []struct {
		name   string
		lo, hi int
		dst    *int
	}{{"--camera-zoom", cameraZoomMin, cameraZoomMax, &s.CameraZoom}, {"--fps", 5, 144, &s.FPS}} {
		set, err := o.between(t.name, t.lo, t.hi, t.dst)
		if err != nil {
			return false, err
		}
		changed = changed || set
	}
	if v, ok := o.value("--gpu"); ok {
		if v != gpu.PreferAuto && v != gpu.PreferIntegrated {
			return false, errors.New("--gpu espera auto o integrada")
		}
		s.GPU, changed = v, true
	}
	q, err := o.number("--quality")
	if err != nil || q != nil && (*q < 0.25 || *q > 1) {
		return false, errors.New("--quality espera un número de 0.25 a 1")
	}
	if q != nil {
		s.Quality, changed = *q, true
	}
	return changed, nil
}

// saveSceneSettings guarda los ajustes de las escenas.
func saveSceneSettings(s sceneSettings) error {
	if err := os.MkdirAll(filepath.Dir(sceneSettingsFile()), 0o755); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(s, "", "  ")
	return os.WriteFile(sceneSettingsFile(), append(b, '\n'), 0o644)
}

// describe resume los ajustes de las escenas en una línea. live: el escritorio puede mostrarlas en vivo.
func (s sceneSettings) describe(live bool) string {
	mode := "bucle grabado de 30 s"
	switch {
	case s.Live && live && !gpu.Old():
		mode = "en vivo"
	case s.Live && gpu.Old():
		mode += " (gráfica antigua)"
	case s.Live:
		mode += " (este escritorio aún no las muestra en vivo)"
	}
	sound := "reaccionan al sonido"
	if !s.Sound {
		sound = "sin sonido"
	}
	music := "saben qué suena en los reproductores"
	if !s.Media {
		music = "sin saber qué suena"
	}
	if on, v := s.playing(); on {
		music += fmt.Sprintf(" · con su música (%d %%)", v)
	} else {
		music += " · sin su música"
	}
	cam := "cámara quieta"
	if s.Camera {
		cam = fmt.Sprintf("la cámara sigue al ratón (%d %%)", s.CameraZoom)
	}
	used, _ := sceneGPUs()
	return fmt.Sprintf("Escenas: %s · %d fps · calidad %.0f %% · %s · %s · %s · gráfica: %s", mode, s.FPS, s.Quality*100, sound,
		music, cam, used)
}

// sceneGPUs dice con qué gráfica se dibujan las escenas (para el usuario) y si el equipo tiene una dedicada aparte de
// la integrada (si no, no hay nada que elegir).
func sceneGPUs() (used string, dedicated bool) {
	ds := gpu.Devices()
	node := sceneDevice()
	for _, d := range ds {
		dedicated = dedicated || d.Dedicated && len(ds) > 1
		if node != "" && d.Render == node {
			used = d.Name()
		}
	}
	switch {
	case used != "":
	case len(ds) == 1:
		used = ds[0].Name()
	default:
		used = "la que elija el sistema"
	}
	return used, dedicated
}
