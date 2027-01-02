// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package livefeed muestra las escenas en vivo en los escritorios que ponen los vídeos con mpv (X11 con xwinwrap,
// Wayland con mpvpaper): por cada pantalla, una tubería (FIFO) en la que `wlselector _scene --fifo` escribe la escena
// como vídeo y4m, y mpv la reproduce como si fuera un vídeo. Así las escenas tienen todo lo de los vídeos: pausas
// (mpv deja de leer y la escena deja de dibujarse), varias pantallas, «mostrar escritorio»…
package livefeed

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"time"

	"github.com/LostXXI/wlselector/internal/backend"
	"github.com/LostXXI/wlselector/internal/sys"
)

// Is dice si el fondo es una escena.
func Is(path string) bool { return backend.KindOf(path) == backend.Scene }

// Moving dice si el fondo se reproduce con mpv: un vídeo o una escena.
func Moving(path string) bool {
	k := backend.KindOf(path)
	return k == backend.Video || k == backend.Scene
}

var notSafe = regexp.MustCompile(`[^A-Za-z0-9-]`)

func file(monitor, ext string) string {
	return filepath.Join(sys.RuntimeDir(), "vivo-"+notSafe.ReplaceAllString(monitor, "_")+ext)
}

// Fifo es la tubería de la escena de esa pantalla.
func Fifo(monitor string) string { return file(monitor, ".y4m") }

// LogPath es el registro de la escena en vivo de esa pantalla (~/.cache/wlselector/escena-<pantalla>.log): lo que dice
// al arrancar, sus errores y, si se cae o se atasca, dónde. Se empieza de nuevo cada vez que se pone una escena.
func LogPath(monitor string) string {
	return filepath.Join(sys.CacheDir(), "escena-"+notSafe.ReplaceAllString(monitor, "_")+".log")
}

// Start lanza el dibujo en vivo de la escena para esa pantalla (cerrando el anterior) y da la tubería que se le pasa
// a mpv en vez del vídeo. mouseLayer: en Wayland, la capa («background», «bottom») donde poner la capa transparente
// que recibe el ratón (ver internal/wl); "" = sin ratón (o X11, donde se lee directamente).
func Start(scene string, m backend.Monitor, mouseLayer string) (string, error) {
	Stop(m.Name)
	fifo := Fifo(m.Name)
	if err := os.MkdirAll(filepath.Dir(fifo), 0o700); err != nil {
		return "", err
	}
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		return "", fmt.Errorf("no se pudo crear %s: %w", fifo, err)
	}
	exe, err := sys.Self()
	if err != nil {
		return "", err
	}
	w, h := m.Width, m.Height
	if w <= 0 || h <= 0 {
		w, h = 1920, 1080
	}
	args := []string{"_scene", scene, "--fifo", fifo, "--size", fmt.Sprintf("%dx%d", w, h), "--at", fmt.Sprintf("%d,%d", m.X, m.Y),
		"--output", m.Name}
	if mouseLayer != "" {
		args = append(args, "--layer", mouseLayer)
	}
	c := exec.Command(exe, args...)
	if os.MkdirAll(sys.CacheDir(), 0o755) == nil {
		if lf, err := os.Create(LogPath(m.Name)); err == nil {
			c.Stdout, c.Stderr = lf, lf
			defer lf.Close() // el proceso de la escena ya tiene el suyo
		}
	}
	pid, err := sys.Detach(c)
	if err != nil {
		os.Remove(fifo)
		return "", err
	}
	os.WriteFile(file(m.Name, ".pid"), []byte(strconv.Itoa(pid)), 0o600)
	return fifo, nil
}

// Stop cierra el dibujo en vivo de esa pantalla, si lo hay.
func Stop(monitor string) {
	pidFile := file(monitor, ".pid")
	var pids []int
	if b, err := os.ReadFile(pidFile); err == nil {
		if pid, err := strconv.Atoi(strings.TrimSpace(string(b))); err == nil && sys.IsProgram(pid, "wlselector") &&
			slices.Contains(sys.Cmdline(pid), "_scene") {
			pids = append(pids, pid)
		}
	}
	// Y las de esa pantalla que no estén apuntadas (el archivo se perdió o se reescribió): se reconocen por su tubería.
	fifo := Fifo(monitor)
	for _, pid := range sys.PidsOf("wlselector") {
		if a := sys.Cmdline(pid); pid != os.Getpid() && !slices.Contains(pids, pid) && slices.Contains(a, "_scene") &&
			ValueAfter(a, "--fifo") == fifo {
			pids = append(pids, pid)
		}
	}
	sys.Stop(2*time.Second, pids...)
	os.Remove(pidFile)
	os.Remove(fifo)
}

// ValueAfter es el argumento que sigue a flag ("" si no está).
func ValueAfter(args []string, flag string) string {
	if i := slices.Index(args, flag); i >= 0 && i+1 < len(args) {
		return args[i+1]
	}
	return ""
}

// MpvOptions son las opciones de mpv para una escena (sin «--»): mostrar cada fotograma en cuanto llega (la escena
// ya va a su ritmo) y sin leer por adelantado (el ratón y las pausas se notan al momento). Y sin los filtros de
// calidad que mpv pone de serie para las películas (escalado lanczos, tramado, corrección de la luz al reducir): la
// escena ya llega a su tamaño, y con ellos mpv gastaba más gráfica en mostrarla que la escena en dibujarse (41 %
// contra 20 % en una Intel UHD 620, y la escena se quedaba en 15 fotogramas por segundo en vez de 30).
func MpvOptions() []string {
	return []string{"untimed", "cache=no", "demuxer-readahead-secs=0", "demuxer-max-bytes=32MiB", "hwdec=no",
		"scale=bilinear", "dscale=bilinear", "cscale=bilinear", "dither-depth=no", "correct-downscaling=no",
		"linear-downscaling=no", "sigmoid-upscaling=no", "hdr-compute-peak=no", "deband=no"}
}

// StillPath es dónde va la imagen fija de la escena (~/.cache/wlselector/frame-<id>.png). La escena en vivo la
// vuelve a guardar al segundo de empezar (con las opciones de ese momento).
func StillPath(scene string) string {
	return filepath.Join(sys.CacheDir(), "frame-"+backend.IDForPath(scene)+".png")
}

// CachedStill es la imagen fija de la escena si ya está hecha ("" si no): para poner algo debajo sin esperar a
// dibujarla (la primera vez, la escena en vivo la deja hecha para la siguiente).
func CachedStill(scene string) string {
	if out := StillPath(scene); sys.Fresh(out, scene) {
		return out
	}
	return ""
}

// Still es una imagen fija de la escena para poner debajo de ella, dibujada con las opciones elegidas si aún no
// estaba. "" si no se pudo.
func Still(scene string) string {
	out := StillPath(scene)
	if sys.Fresh(out, scene) {
		return out
	}
	exe, err := sys.Self()
	if err != nil || os.MkdirAll(sys.CacheDir(), 0o755) != nil {
		return ""
	}
	if sys.OK(exe, "scene", "frame", scene, "--out", out, "--size", "1920x1080") && sys.NotEmpty(out) {
		return out
	}
	return ""
}
