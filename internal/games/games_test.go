// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package games

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

// fakeProc es un /proc de mentira: cada programa con su nombre, su ejecutable, su línea de órdenes, sus
// bibliotecas y, si se le da, una conexión con la gráfica.
type fakeProc struct {
	t    *testing.T
	root string
}

func newFake(t *testing.T) *fakeProc { return &fakeProc{t: t, root: t.TempDir()} }

func (f *fakeProc) add(pid int, comm, exe, cmdline, libs string) string {
	dir := filepath.Join(f.root, strconv.Itoa(pid))
	must(f.t, os.MkdirAll(filepath.Join(dir, "fd"), 0o755))
	must(f.t, os.MkdirAll(filepath.Join(dir, "fdinfo"), 0o755))
	must(f.t, os.WriteFile(filepath.Join(dir, "comm"), []byte(comm+"\n"), 0o644))
	must(f.t, os.WriteFile(filepath.Join(dir, "cmdline"), []byte(cmdline+"\x00"), 0o644))
	maps := "7f00-7f01 r-xp 00000000 08:01 1 /usr/lib/libc.so.6\n"
	if libs != "" {
		maps += "7f02-7f03 r-xp 00000000 08:01 2 /usr/lib/" + libs + "\n"
	}
	must(f.t, os.WriteFile(filepath.Join(dir, "maps"), []byte(maps), 0o644))
	if exe != "" {
		must(f.t, os.Symlink(exe, filepath.Join(dir, "exe")))
	}
	return dir
}

// gpu pone (o cambia) cuánto lleva dibujando el programa, en nanosegundos, por una conexión con la gráfica.
func (f *fakeProc) gpu(pid int, ns uint64) {
	dir := filepath.Join(f.root, strconv.Itoa(pid))
	link := filepath.Join(dir, "fd", "7")
	if _, err := os.Lstat(link); err != nil {
		must(f.t, os.Symlink("/dev/dri/renderD128", link))
	}
	info := fmt.Sprintf("pos:\t0\ndrm-driver:\ti915\ndrm-client-id:\t%d\ndrm-engine-render:\t%d ns\ndrm-engine-video:\t999999999999 ns\n", pid, ns)
	must(f.t, os.WriteFile(filepath.Join(dir, "fdinfo", "7"), []byte(info), 0o644))
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestByName(t *testing.T) {
	cases := []struct {
		name, comm, exe, cmdline, libs string
		extra, skip                    []string
		want                           string
	}{
		{"emulador conocido", "duckstation-qt", "/usr/bin/duckstation-qt", "duckstation-qt", "", nil, nil, "duckstation-qt"},
		{"AppImage", "AppRun", "/tmp/.mount_PCSX2x/usr/bin/pcsx2-qt", "/home/u/PCSX2.AppImage", "", nil, nil, "pcsx2-qt"},
		{"con SDL pero sin dibujar", "miemulador", "/opt/mi/miemulador", "/opt/mi/miemulador", "libSDL2-2.0.so.0.3000.0", nil, nil, ""},
		{"Wine", "Juego.exe", "/usr/bin/wine64-preloader", `C:\Juegos\Juego.exe`, "", nil, nil, "Juego.exe"},
		{"Wine, nombre largo", "UnJuegoConNombr", "/usr/bin/wine64-preloader", `Z:\home\u\UnJuegoConNombreLargo.exe`, "", nil, nil, "UnJuegoConNombreLargo.exe"},
		{"lo que arranca Wine siempre", "services.exe", "/usr/bin/wine64-preloader", `C:\windows\system32\services.exe`, "", nil, nil, ""},
		{"Steam", "reaper", "/home/u/.steam/ubuntu12_32/reaper", "reaper", "", nil, nil, ""},
		{"mpv con SDL (el de los fondos)", "mpv", "/usr/bin/mpv", "mpv", "libSDL2-2.0.so.0", nil, nil, ""},
		{"el cliente de Steam", "steam", "/home/u/.steam/ubuntu12_32/steam", "steam", "libSDL3.so.0", nil, nil, ""},
		{"lista del usuario", "minecraft-launc", "/usr/bin/minecraft-launcher", "minecraft-launcher", "", []string{"Minecraft-Launcher"}, nil, "minecraft-launcher"},
		{"reproductor con libmpv", "celluloid", "/usr/bin/celluloid", "celluloid", "libSDL2-2.0.so.0", nil, nil, ""},
		{"un programa cualquiera", "kate", "/usr/bin/kate", "kate", "", nil, nil, ""},
		{"el navegador, aunque cargue SDL", "firefox", "/usr/lib/firefox/firefox", "/usr/lib/firefox/firefox", "libSDL2-2.0.so.0", nil, nil, ""},
		{"el navegador, si el usuario lo cuenta", "firefox", "/usr/lib/firefox/firefox", "firefox", "", []string{"firefox"}, nil, "firefox"},
		{"un emulador que el usuario no cuenta", "duckstation-qt", "/usr/bin/duckstation-qt", "duckstation-qt", "", nil, []string{"duckstation-qt"}, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(t)
			f.add(100, c.comm, c.exe, c.cmdline, c.libs)
			if got := newWatcher(f.root).Check(c.extra, c.skip); got != c.want {
				t.Errorf("Check = %q, quiero %q", got, c.want)
			}
		})
	}
}

func TestSteamGame(t *testing.T) {
	f := newFake(t)
	f.add(100, "reaper", "/home/u/.steam/ubuntu12_32/reaper", "reaper\x00SteamLaunch\x00AppId=620\x00--\x00portal2", "")
	if got := newWatcher(f.root).Check(nil, nil); got != "Steam" {
		t.Errorf("Check = %q, quiero «Steam»", got)
	}
}

// Los hechos con SDL o libretro cuentan en cuanto dibujan (aunque sea poco); quietos, no. Los de la lista «no
// cuentan» del usuario, nunca.
func TestDrawingLibs(t *testing.T) {
	for _, c := range []struct{ name, comm, libs string }{
		{"SDL2", "miemulador", "libSDL2-2.0.so.0.3000.0"},
		{"SDL3", "raro", "libSDL3.so.0"},
		{"libretro", "frontend", "libretro/snes9x_libretro.so"},
	} {
		t.Run(c.name, func(t *testing.T) {
			f := newFake(t)
			f.add(100, c.comm, "/usr/bin/"+c.comm, c.comm, c.libs)
			f.gpu(100, 1e9)
			w := newWatcher(f.root)
			step := func(ns uint64, skip []string) string {
				w.last = time.Now().Add(-2 * time.Second)
				f.gpu(100, ns)
				return w.Check(nil, skip)
			}
			if got := w.Check(nil, nil); got != "" {
				t.Fatalf("primer vistazo = %q", got)
			}
			if got := step(1.01e9, nil); got != "" { // 0,5 %: quieto
				t.Fatalf("quieto = %q, quiero nada", got)
			}
			if got := step(1.31e9, nil); got != c.comm { // 15 %: dibujando
				t.Fatalf("dibujando = %q, quiero %q", got, c.comm)
			}
			if got := step(1.61e9, []string{c.comm}); got != "" {
				t.Fatalf("en «no cuentan» = %q", got)
			}
		})
	}
}

// Un programa que no se conoce por nada cuenta si gasta mucha gráfica dos vistazos seguidos; uno que gasta poca, no.
func TestHeavyGPU(t *testing.T) {
	f := newFake(t)
	f.add(100, "emurarisimo", "/opt/emurarisimo", "emurarisimo", "")
	f.add(200, "editor", "/usr/bin/editor", "editor", "")
	f.gpu(100, 5e9)
	f.gpu(200, 5e9)
	w := newWatcher(f.root)
	step := func(heavy, light uint64) string {
		w.last = time.Now().Add(-2 * time.Second) // el vistazo anterior fue hace 2 s
		f.gpu(100, heavy)
		f.gpu(200, light)
		return w.Check(nil, nil)
	}
	if got := w.Check(nil, nil); got != "" {
		t.Fatalf("primer vistazo = %q: sin saber cuánto gastaba antes, nada", got)
	}
	if got := step(6.5e9, 5.1e9); got != "" { // 75 % de 2 s: una vez no basta
		t.Fatalf("un vistazo gastando mucho = %q, quiero nada", got)
	}
	if got := step(8e9, 5.2e9); got != "emurarisimo" {
		t.Fatalf("dos vistazos gastando mucho = %q, quiero «emurarisimo»", got)
	}
	if got := step(8.1e9, 5.3e9); got != "" { // dejó de gastar (en pausa, minimizado…)
		t.Fatalf("gastando poco otra vez = %q, quiero nada", got)
	}
}

// Un vídeo de YouTube, o compartir pantalla en Discord, gasta gráfica sin ser un juego: la escena no se para.
func TestHeavyApps(t *testing.T) {
	f := newFake(t)
	f.add(100, "Isolated Web Co", "/usr/lib/firefox/firefox", "/usr/lib/firefox/firefox", "")
	f.add(200, "Discord", "/opt/discord/Discord", "/opt/discord/Discord", "")
	w := newWatcher(f.root)
	for i, ns := range []uint64{1e9, 3e9, 5e9, 7e9} {
		if i > 0 {
			w.last = time.Now().Add(-2 * time.Second)
		}
		f.gpu(100, ns)
		f.gpu(200, ns)
		if got := w.Check(nil, nil); got != "" {
			t.Fatalf("vistazo %d = %q: ni el navegador ni Discord son juegos", i, got)
		}
	}
}

func TestGameMode(t *testing.T) {
	f := newFake(t)
	f.add(100, "kate", "/usr/bin/kate", "kate", "")
	w := newWatcher(f.root)
	n := 0
	w.GameMode = func() int { return n }
	if got := w.Check(nil, nil); got != "" {
		t.Fatalf("sin nadie en GameMode = %q", got)
	}
	n = 1
	if got := w.Check(nil, nil); got != "GameMode" {
		t.Fatalf("con un juego en GameMode = %q", got)
	}
}

// Los programas que ya no están se olvidan.
func TestForgets(t *testing.T) {
	f := newFake(t)
	dir := f.add(100, "duckstation-qt", "/usr/bin/duckstation-qt", "duckstation-qt", "")
	w := newWatcher(f.root)
	if w.Check(nil, nil) == "" {
		t.Fatal("no vio el emulador")
	}
	must(t, os.RemoveAll(dir))
	if got := w.Check(nil, nil); got != "" || len(w.procs) != 0 {
		t.Fatalf("tras cerrarlo = %q (%d recordados)", got, len(w.procs))
	}
}
