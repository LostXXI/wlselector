// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package pause

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/LostXXI/wlselector/internal/sys"
)

// Reason es por qué está parado el fondo, para enseñarlo en la ventana (un fondo que se para sin decir nada parece
// roto): Kind y, si se sabe, el programa (Who). El Reason vacío es que no está parado.
type Reason struct {
	Kind string
	Who  string
}

// Qué para el fondo (Reason.Kind).
const (
	ByBattery = "bateria"    // la batería bajó del límite
	ByBig     = "maximizada" // una ventana maximizada o a pantalla completa
	ByActive  = "activa"     // una ventana con el foco
	ByVisible = "visible"    // una ventana a la vista
	ByGame    = "juego"      // el modo juego de las escenas
)

// WindowReason es el motivo de pausar por la ventana who con ese modo de pausa.
func WindowReason(mode int, who string) Reason {
	switch mode {
	case WhenActive:
		return Reason{ByActive, who}
	case WhenVisible:
		return Reason{ByVisible, who}
	}
	return Reason{ByBig, who}
}

// Un archivo por motivo en la carpeta de WLSelector ($XDG_RUNTIME_DIR/wlselector/motivo-<clave>): el pid de quien lo
// escribe, el motivo y el programa. Quien lo escribe lo borra al reanudar; si se muere antes, su pid ya no está y el
// motivo no cuenta.
const reasonPrefix = "motivo-"

var unsafeKey = regexp.MustCompile(`[^A-Za-z0-9_.-]`)

func reasonPath(key string) string {
	return filepath.Join(sys.RuntimeDir(), reasonPrefix+unsafeKey.ReplaceAllString(key, "_"))
}

// SetReason guarda (o, con el Reason vacío, borra) el motivo con esa clave: «pantalla-<nombre>» para la pausa de una
// pantalla, «juego» para el modo juego.
func SetReason(key string, r Reason) {
	p := reasonPath(key)
	if r.Kind == "" {
		os.Remove(p)
		return
	}
	if os.MkdirAll(filepath.Dir(p), 0o700) != nil {
		return
	}
	who := strings.Join(strings.Fields(r.Who), " ") // en una línea
	sys.WriteIfChanged(p, strconv.Itoa(os.Getpid())+"\n"+r.Kind+"\n"+who+"\n")
}

// ScreenKey es la clave del motivo de pausa de una pantalla.
func ScreenKey(monitor string) string { return "pantalla-" + monitor }

// Reasons son los motivos vigentes, por clave (ordenados por clave al recorrerlos con ReasonKeys).
func Reasons() map[string]Reason {
	files, _ := filepath.Glob(filepath.Join(sys.RuntimeDir(), reasonPrefix+"*"))
	out := map[string]Reason{}
	for _, f := range files {
		data, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		lines := strings.Split(strings.TrimRight(string(data), "\n"), "\n")
		if len(lines) < 2 {
			continue
		}
		if pid, err := strconv.Atoi(lines[0]); err != nil || pid <= 0 || !sys.Alive(pid) {
			os.Remove(f) // de un programa que ya no está
			continue
		}
		r := Reason{Kind: lines[1]}
		if len(lines) > 2 {
			r.Who = lines[2]
		}
		out[strings.TrimPrefix(filepath.Base(f), reasonPrefix)] = r
	}
	return out
}

// ReasonKeys son las claves de m, en orden.
func ReasonKeys(m map[string]Reason) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}
