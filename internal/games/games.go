// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package games sabe si hay un juego o un emulador abierto, para parar las escenas mientras tanto (modo juego): así
// la gráfica queda entera para el juego, esté o no a pantalla completa.
//
// No basta con una lista de nombres: hay emuladores de todo tipo. Cuenta como juego, para los programas del usuario:
//   - los que él añada a la lista, y los emuladores y juegos conocidos (known);
//   - los hechos con SDL o que cargan núcleos de libretro (casi todos los emuladores y muchos juegos) mientras dibujan
//     (usan algo la gráfica: así no cuenta un programa con SDL quieto, como un reproductor con libmpv en pausa);
//   - los de Windows (Wine, Proton), los juegos de Steam (los lanza «reaper SteamLaunch») y gamescope;
//   - cualquiera que gaste mucha gráfica unos segundos seguidos (lo dice el núcleo en /proc/<pid>/fdinfo);
//   - y todo mientras GameMode tenga algún programa apuntado.
//
// Nunca cuentan el escritorio (compositores, paneles), los reproductores de los fondos (mpv…), WLSelector, los
// navegadores y los programas de chat o de grabar (ver apps) ni los de la lista «no cuentan» del usuario. Su lista de
// juegos manda sobre todo lo demás.
package games

import (
	"bufio"
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/LostXXI/wlselector/internal/gpu"
)

// known son emuladores y programas de juegos conocidos (en minúsculas, como su ejecutable o su /proc/<pid>/comm,
// que se corta en 15 letras).
var known = words(`retroarch pcsx2 pcsx2-qt dolphin-emu dolphin-emu-nogui dolphin-emu-qt2 rpcs3 ppsspp ppssppsdl ppssppqt
	duckstation duckstation-qt duckstation-nogui ryujinx ryujinx.ava cemu yuzu yuzu-cmd suyu citron sudachi eden torzu
	citra citra-qt lime3ds lime3ds-gui azahar xemu xenia xenia_canary melonds mgba mgba-qt desmume desmume-cli snes9x
	snes9x-gtk mupen64plus rmg simple64 simple64-gui gopher64 flycast redream ares bsnes higan mednafen mame fceux
	nestopia vita3k shadps4 dosbox dosbox-x dosbox-staging scummvm pcsx-redux xqemu punes mesen bizhawk emuhawk
	gamescope gamescope-wl moonlight moonlight-qt`)

// system nunca cuentan: el escritorio (dibuja la escena o la muestra), los reproductores de los fondos y los que
// gastan gráfica sin ser juegos. Los programas de Wine que arranca siempre (services.exe…) tampoco.
var system = words(`kwin_wayland kwin_x11 kwin_wayland_w plasmashell xorg xwayland gnome-shell mutter cinnamon muffin
	marco mate-panel xfwm4 xfdesktop openbox wayfire sway swaybg hyprland niri mango mangowc labwc river wf-panel
	wf-background waybar pcmanfm-qt pcmanfm nemo-desktop caja budgie-wm budgie-panel cosmic-comp cosmic-panel
	mpv mpvpaper swww-daemon awww-daemon waywallen linux-wallpaperengine ffmpeg ffplay wlselector wlselector-gui
	steam steamwebhelper steam-runtime-l pressure-vessel srt-bwrap xdg-desktop-portal xdg-desktop-por
	celluloid haruna mpc-qt smplayer vlc totem showtime clapper kodi kodi.bin jellyfin-desktop jellyfinmediaplayer
	services.exe explorer.exe winedevice.exe plugplay.exe svchost.exe rpcss.exe conhost.exe tabtip.exe start.exe
	wineboot.exe winemenubuilder rundll32.exe steam.exe wineserver
	` + apps)

// apps gastan gráfica a ratos sin ser juegos: navegadores (un vídeo de YouTube, sus procesos de contenido y de
// gráfica), programas de chat y de llamadas (compartir pantalla en Discord) y de grabar o emitir. Si alguien juega en
// el navegador, lo puede añadir a su lista de juegos.
const apps = `firefox firefox-bin librewolf floorp waterfox zen zen-bin mullvadbrowser tor-browser palemoon
	isolated\x20web\x20co web\x20content gpu\x20process rdd\x20process socket\x20process utility\x20process
	chrome chromium chromium-browser google-chrome brave brave-browser msedge microsoft-edge vivaldi vivaldi-bin opera
	thorium yandex_browser epiphany falkon konqueror qutebrowser webkitwebproces webkitgpuproces qtwebengineproc
	discord discordcanary discordptb vesktop webcord legcord armcord equibop electron slack telegram-deskto
	telegram-desktop signal-desktop element-deskto teams-for-linu zoom skypeforlinux whatsapp-for-li spotify code
	obs obs-ffmpeg-mux gpu-screen-reco wf-recorder kooha peek simplescreenrec`

// words lee una lista de nombres separados por espacios; \x20 es un espacio dentro de un nombre («isolated web co»).
func words(s string) map[string]bool {
	m := map[string]bool{}
	for _, w := range strings.Fields(s) {
		m[strings.ReplaceAll(w, `\x20`, " ")] = true
	}
	return m
}

// Umbrales de «gasta mucha gráfica»: una cuarta parte del tiempo de la gráfica, en dos vistazos seguidos. A los
// hechos con SDL o libretro les basta con dibujar algo (drawShare) en un vistazo.
const (
	heavyShare  = 0.25
	heavyRounds = 2
	drawShare   = 0.05
)

// Watcher mira los programas abiertos cada vez que se le pregunta (Check). Recuerda lo que ya leyó de cada uno (las
// bibliotecas no cambian) y cuánta gráfica llevaba gastada.
type Watcher struct {
	root  string // /proc (otro en las pruebas)
	uid   int
	self  int
	procs map[int]*proc
	last  time.Time
	// GameMode dice cuántos programas tiene apuntados (nil: no se pregunta).
	GameMode func() int
}

type proc struct {
	libs  bool // SDL o libretro (se mira una vez)
	read  bool
	gpu   uint64   // nanosegundos de gráfica gastados (todas sus conexiones)
	heavy int      // vistazos seguidos gastando mucha
	drm   []string // sus archivos abiertos que son la gráfica
	scans int      // vistazos (lo demás se vuelve a mirar cada fdRescan)
	kind  int
	name  string
	lists string // las listas del usuario con las que se miró
	other bool   // de otro usuario
}

// fdRescan: cada cuántos vistazos se vuelve a mirar qué archivos tiene abiertos un programa (es lo que más cuesta).
const fdRescan = 8

// New prepara el vigilante de los programas del usuario.
func New() *Watcher { return newWatcher("/proc") }

func newWatcher(root string) *Watcher {
	return &Watcher{root: root, uid: os.Getuid(), self: os.Getpid(), procs: map[int]*proc{}}
}

// Check dice qué juego hay abierto ("" si ninguno). extra son programas que el usuario quiere que cuenten como juego
// y skip los que no (nombres de ejecutable, sin importar mayúsculas).
func (w *Watcher) Check(extra, skip []string) string {
	now := time.Now()
	elapsed := now.Sub(w.last)
	first := w.last.IsZero()
	w.last = now
	add, no := lower(extra), lower(skip)
	lists := strings.Join(extra, "\x00") + "\x01" + strings.Join(skip, "\x00")
	entries, err := os.ReadDir(w.root)
	if err != nil {
		return ""
	}
	found := ""
	seen := map[int]bool{}
	for _, e := range entries {
		pid, err := strconv.Atoi(e.Name())
		if err != nil || pid == w.self {
			continue
		}
		seen[pid] = true
		p := w.procs[pid]
		if p == nil {
			p = &proc{other: !w.mine(pid)}
			w.procs[pid] = p
		}
		if p.other {
			continue
		}
		if name := w.game(pid, p, add, no, lists, elapsed, first); name != "" && found == "" {
			found = name
		}
	}
	for pid := range w.procs {
		if !seen[pid] {
			delete(w.procs, pid)
		}
	}
	if found == "" && w.GameMode != nil && w.GameMode() > 0 {
		found = "GameMode"
	}
	return found
}

func lower(list []string) map[string]bool {
	m := map[string]bool{}
	for _, s := range list {
		if s = strings.ToLower(strings.TrimSpace(s)); s != "" {
			m[s] = true
			if len(s) > 15 { // /proc/<pid>/comm se corta ahí
				m[s[:15]] = true
			}
		}
	}
	return m
}

// mine dice si el programa es del usuario (los del sistema no son juegos suyos).
func (w *Watcher) mine(pid int) bool {
	var st syscall.Stat_t
	return syscall.Stat(filepath.Join(w.root, strconv.Itoa(pid)), &st) == nil && int(st.Uid) == w.uid
}

// game dice si ese programa es un juego: su nombre, o "".
func (w *Watcher) game(pid int, p *proc, add, no map[string]bool, lists string, elapsed time.Duration, first bool) string {
	dir := filepath.Join(w.root, strconv.Itoa(pid))
	// lo que no cambia casi nunca, de vez en cuando (y repartido: no todos los programas en el mismo vistazo)
	if p.scans == 0 || (p.scans+pid)%fdRescan == 0 || p.lists != lists {
		p.lists = lists
		p.kind, p.name = w.identify(dir, p, add, no)
		if p.kind == maybe || p.kind == drawing {
			p.drm = gpu.DRMFiles(dir)
		}
	}
	p.scans++
	switch p.kind {
	case isGame:
		return p.name
	case never:
		return ""
	}
	// Cuánta gráfica gasta: lo que lleva gastado desde el vistazo anterior.
	used, _ := gpu.DRMTime(dir, p.drm)
	share := 0.0
	if used > p.gpu && !first && elapsed > 0 {
		share = float64(used-p.gpu) / float64(elapsed.Nanoseconds())
	}
	p.gpu = used
	if p.kind == drawing {
		if share >= drawShare {
			return p.name
		}
		return ""
	}
	if share >= heavyShare {
		p.heavy++
	} else {
		p.heavy = 0
	}
	if p.heavy >= heavyRounds {
		return p.name
	}
	return ""
}

// Lo que es un programa por su nombre y sus bibliotecas.
const (
	maybe   = iota // según cuánta gráfica gaste
	drawing        // hecho con SDL o libretro: un juego si dibuja
	isGame         // un juego
	never          // nunca cuenta
)

// identify dice qué es el programa por su nombre, su línea de órdenes y sus bibliotecas, y con qué nombre mostrarlo.
func (w *Watcher) identify(dir string, p *proc, add, no map[string]bool) (int, string) {
	comm := readTrim(filepath.Join(dir, "comm"))
	if comm == "" {
		return never, ""
	}
	exe := ""
	if t, err := os.Readlink(filepath.Join(dir, "exe")); err == nil {
		exe = filepath.Base(strings.TrimSuffix(t, " (deleted)"))
	}
	cmdline := readFile(filepath.Join(dir, "cmdline"))
	arg0, _, _ := bytes.Cut(cmdline, []byte{0})
	if i := bytes.LastIndexAny(arg0, `/\`); i >= 0 {
		arg0 = arg0[i+1:] // los de Wine llevan la ruta de Windows: C:\Juegos\Juego.exe
	}
	names := []string{strings.ToLower(comm), strings.ToLower(exe), strings.ToLower(string(arg0))}
	shown := comm
	if exe != "" && !strings.EqualFold(exe, "apprun") && !strings.HasPrefix(strings.ToLower(exe), "wine") {
		shown = exe
	}
	// las listas del usuario mandan (puede contar su navegador como juego)
	for _, n := range names {
		if n != "" && no[n] {
			return never, ""
		}
	}
	for _, n := range names {
		if n != "" && add[n] {
			return isGame, shown
		}
	}
	for _, n := range names {
		if n != "" && system[n] {
			return never, ""
		}
	}
	for _, n := range names {
		if n != "" && known[n] {
			return isGame, shown
		}
	}
	if strings.HasSuffix(names[2], ".exe") {
		return isGame, string(arg0) // un programa de Windows (Wine, Proton)
	}
	if names[0] == "reaper" && bytes.Contains(cmdline, []byte("SteamLaunch")) {
		return isGame, "Steam"
	}
	if !p.read {
		p.read, p.libs = true, gameLibs(filepath.Join(dir, "maps"))
	}
	if p.libs {
		return drawing, shown
	}
	return maybe, shown
}

// gameLibs dice si el programa carga SDL o un núcleo de libretro.
func gameLibs(maps string) bool {
	f, err := os.Open(maps)
	if err != nil {
		return false
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 64*1024), 1024*1024)
	for sc.Scan() {
		l := sc.Bytes()
		i := bytes.LastIndexByte(l, '/')
		if i < 0 {
			continue
		}
		lib := l[i+1:]
		if bytes.HasPrefix(lib, []byte("libSDL2")) || bytes.HasPrefix(lib, []byte("libSDL3")) ||
			bytes.Contains(lib, []byte("_libretro")) {
			return true
		}
	}
	return false
}

func readFile(path string) []byte {
	b, _ := os.ReadFile(path)
	return b
}

func readTrim(path string) string { return strings.TrimSpace(string(readFile(path))) }
