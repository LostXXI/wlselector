// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package gpu

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Lo que gasta cada programa en la gráfica lo cuenta el núcleo en /proc/<pid>/fdinfo de sus conexiones con ella
// (i915, xe, amdgpu, nouveau, panfrost…; el controlador de NVIDIA no). Lo usan el modo juego (internal/games: un
// programa que gasta mucha gráfica es un juego) y el límite de gráfica de las escenas (internal/scene).

// DRMFiles son los números de los archivos abiertos del programa (dir: /proc/<pid>) que son la gráfica (/dev/dri/…).
func DRMFiles(dir string) []string {
	fds, err := os.ReadDir(filepath.Join(dir, "fd"))
	if err != nil {
		return nil
	}
	var out []string
	for _, fd := range fds {
		if t, err := os.Readlink(filepath.Join(dir, "fd", fd.Name())); err == nil && strings.HasPrefix(t, "/dev/dri/") {
			out = append(out, fd.Name())
		}
	}
	return out
}

// DRMTime son los nanosegundos de dibujo que lleva gastados el programa en esas conexiones con la gráfica
// (drm-engine-render en Intel, -gfx en AMD, -compute…; no el vídeo ni las copias). Cada conexión cuenta una vez
// aunque el programa la tenga abierta varias veces. ok = false si el controlador no lo cuenta.
func DRMTime(dir string, fds []string) (ns uint64, ok bool) {
	clients := map[string]bool{}
	for _, fd := range fds {
		info, _ := os.ReadFile(filepath.Join(dir, "fdinfo", fd))
		client, sum, engines := "", uint64(0), false
		for l := range bytes.SplitSeq(info, []byte("\n")) {
			k, v, found := bytes.Cut(l, []byte(":"))
			if !found {
				continue
			}
			key := string(k)
			switch {
			case key == "drm-client-id":
				client = string(bytes.TrimSpace(v))
			case drawEngine(key):
				if f := bytes.Fields(v); len(f) > 0 {
					n, _ := strconv.ParseUint(string(f[0]), 10, 64)
					sum += n
					engines = true
				}
			}
		}
		if client == "" || clients[client] {
			continue
		}
		clients[client] = true
		ns += sum
		ok = ok || engines
	}
	return ns, ok
}

// DeviceTime son los nanosegundos de dibujo que llevan gastados en la gráfica pci (0000:00:02.0) todos los programas
// que se pueden leer (los del usuario; cada conexión una vez). Para saber cuánto trabaja una gráfica que no lo dice
// sola (Intel): la diferencia entre dos lecturas. ok = false si el controlador no lo cuenta.
func DeviceTime(pci string) (ns uint64, ok bool) {
	procs, _ := os.ReadDir("/proc")
	clients := map[string]bool{}
	for _, p := range procs {
		if p.Name()[0] < '0' || p.Name()[0] > '9' {
			continue
		}
		dir := filepath.Join("/proc", p.Name())
		for _, fd := range DRMFiles(dir) {
			info, _ := os.ReadFile(filepath.Join(dir, "fdinfo", fd))
			client, dev, sum, engines := "", "", uint64(0), false
			for l := range bytes.SplitSeq(info, []byte("\n")) {
				k, v, found := bytes.Cut(l, []byte(":"))
				if !found {
					continue
				}
				key := string(k)
				switch {
				case key == "drm-client-id":
					client = string(bytes.TrimSpace(v))
				case key == "drm-pdev":
					dev = string(bytes.TrimSpace(v))
				case drawEngine(key):
					if f := bytes.Fields(v); len(f) > 0 {
						n, _ := strconv.ParseUint(string(f[0]), 10, 64)
						sum += n
						engines = true
					}
				}
			}
			if client == "" || dev != pci || clients[client] {
				continue
			}
			clients[client] = true
			ns += sum
			ok = ok || engines
		}
	}
	return ns, ok
}

// drawEngine dice si la línea de fdinfo es el tiempo de dibujo (drm-engine-render en Intel, -gfx en AMD…).
func drawEngine(key string) bool {
	return strings.HasPrefix(key, "drm-engine-") && (strings.HasSuffix(key, "render") || strings.HasSuffix(key, "gfx") ||
		strings.HasSuffix(key, "compute") || strings.HasSuffix(key, "graphics"))
}
