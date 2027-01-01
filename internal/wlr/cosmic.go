// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package wlr

// COSMIC (System76): su compositor tiene capas de fondo, así que los vídeos y las escenas van con mpvpaper como en
// wlroots. Pero el fondo lo dibuja su propio programa, cosmic-bg, en la capa «background»: otro swaybg ahí podría
// quedar debajo del suyo. Por eso:
//
//   - Imágenes: se escriben en la configuración de cosmic-bg, que la vuelve a leer al momento (vigila su carpeta).
//     Son archivos RON, uno por clave, en ~/.config/cosmic/com.system76.CosmicBackground.<Dark|Light>/v1/: `all` (el
//     fondo de todas las pantallas), `same-on-all`, `backgrounds` (las pantallas con fondo propio) y `output.<pantalla>`.
//     Se escriben los dos modos, claro y oscuro, para que el fondo no cambie con el tema.
//   - Vídeos y escenas: en la capa «bottom», justo encima de la de cosmic-bg y debajo de las ventanas.
//   - Antes de tocar nada se guarda una copia de esos archivos; al desinstalar se devuelven tal cual.

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/LostXXI/wlselector/internal/sys"
)

const cosmicID = "com.system76.CosmicBackground"

var cosmicModes = []string{"Dark", "Light"}

// Cosmic dice si el escritorio es COSMIC.
func Cosmic() bool { return compositor() == "cosmic" }

// videoLayer es la capa de los vídeos: en COSMIC, encima de la de cosmic-bg.
func videoLayer() string {
	if Cosmic() {
		return "bottom"
	}
	return "background"
}

func cosmicDir(mode string) string {
	return filepath.Join(sys.ConfigHome(), "cosmic", cosmicID+"."+mode, "v1")
}

func cosmicBackupDir() string { return filepath.Join(sys.ConfigDir(), "cosmic-antes") }

// ronString es s como cadena de RON (como en Rust).
func ronString(s string) string {
	return `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`, "\n", `\n`, "\r", `\r`, "\t", `\t`).Replace(s) + `"`
}

// cosmicEntry es un fondo de cosmic-bg (su tipo Entry; no admite campos desconocidos).
func cosmicEntry(output, path string) string {
	return "(\n    output: " + ronString(output) + ",\n    source: Path(" + ronString(path) + "),\n" +
		"    filter_by_theme: false,\n    rotation_frequency: 300,\n    transition_duration: 500,\n" +
		"    filter_method: Lanczos,\n    scaling_mode: Zoom,\n    sampling_method: Alphanumeric,\n)"
}

var ronStrings = regexp.MustCompile(`"((?:[^"\\]|\\.)*)"`)

// parseRonStrings son las cadenas de una lista de RON (`["eDP-1", "HDMI-1"]`).
func parseRonStrings(text string) []string {
	var out []string
	un := strings.NewReplacer(`\\`, `\`, `\"`, `"`, `\n`, "\n", `\r`, "\r", `\t`, "\t")
	for _, m := range ronStrings.FindAllStringSubmatch(text, -1) {
		out = append(out, un.Replace(m[1]))
	}
	return out
}

func ronList(items []string) string {
	if len(items) == 0 {
		return "[]"
	}
	var b strings.Builder
	b.WriteString("[\n")
	for _, s := range items {
		b.WriteString("    " + ronString(s) + ",\n")
	}
	b.WriteString("]")
	return b.String()
}

// cosmicWrite escribe una clave si cambia. El temporal se llama «.atomicwrite…»: cosmic-bg no hace caso a esos, así
// solo ve el archivo terminado.
func cosmicWrite(dir, key, text string) error {
	p := filepath.Join(dir, key)
	if b, err := os.ReadFile(p); err == nil && string(b) == text {
		return nil
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := filepath.Join(dir, ".atomicwrite-wlselector-"+key)
	if err := os.WriteFile(tmp, []byte(text), 0o644); err != nil {
		return err
	}
	if err := os.Rename(tmp, p); err != nil {
		os.Remove(tmp)
		return err
	}
	return nil
}

// cosmicKey dice si un archivo es de los que escribe WLSelector.
func cosmicKey(name string) bool {
	return name == "all" || name == "same-on-all" || name == "backgrounds" || strings.HasPrefix(name, "output.")
}

// cosmicBackup guarda, la primera vez, los archivos de cosmic-bg que se van a cambiar (si no había, la copia queda
// vacía: al desinstalar se borran los que puso WLSelector).
func cosmicBackup() error {
	if sys.IsDir(cosmicBackupDir()) {
		return nil
	}
	tmp := cosmicBackupDir() + ".tmp"
	os.RemoveAll(tmp)
	for _, mode := range cosmicModes {
		dst := filepath.Join(tmp, mode)
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return err
		}
		entries, _ := os.ReadDir(cosmicDir(mode))
		for _, e := range entries {
			if !e.Type().IsRegular() || !cosmicKey(e.Name()) {
				continue
			}
			b, err := os.ReadFile(filepath.Join(cosmicDir(mode), e.Name()))
			if err != nil {
				return err
			}
			if err := os.WriteFile(filepath.Join(dst, e.Name()), b, 0o644); err != nil {
				return err
			}
		}
	}
	return os.Rename(tmp, cosmicBackupDir())
}

// cosmicSetImage pone la imagen en esas pantallas (all = son todas).
func cosmicSetImage(path string, targets []string, all bool) error {
	if err := cosmicBackup(); err != nil {
		return err
	}
	for _, mode := range cosmicModes {
		dir := cosmicDir(mode)
		if all {
			// Todas iguales: `all`, y que cosmic-bg no use los de cada pantalla.
			if err := cosmicWrite(dir, "all", cosmicEntry("all", path)); err != nil {
				return err
			}
			if err := cosmicWrite(dir, "same-on-all", "true"); err != nil {
				return err
			}
			continue
		}
		// Una pantalla: su entrada, la lista de pantallas con fondo propio y, al final, `same-on-all` (cada archivo
		// hace que cosmic-bg relea; así no se ve un estado a medias). Las demás pantallas siguen con `all`.
		have := parseRonStrings(sys.ReadText(filepath.Join(dir, "backgrounds")))
		for _, t := range targets {
			if err := cosmicWrite(dir, "output."+t, cosmicEntry(t, path)); err != nil {
				return err
			}
			if !slices.Contains(have, t) {
				have = append(have, t)
			}
		}
		if err := cosmicWrite(dir, "backgrounds", ronList(have)); err != nil {
			return err
		}
		if err := cosmicWrite(dir, "same-on-all", "false"); err != nil {
			return err
		}
	}
	return nil
}

// cosmicReset devuelve los archivos de cosmic-bg como estaban antes de WLSelector (si se cambiaron).
func cosmicReset() error {
	backup := cosmicBackupDir()
	if !sys.IsDir(backup) {
		return nil
	}
	for _, mode := range cosmicModes {
		dir := cosmicDir(mode)
		entries, _ := os.ReadDir(dir)
		for _, e := range entries {
			if e.Type().IsRegular() && cosmicKey(e.Name()) {
				if err := os.Remove(filepath.Join(dir, e.Name())); err != nil {
					return err
				}
			}
		}
		saved, _ := os.ReadDir(filepath.Join(backup, mode))
		for _, e := range saved {
			b, err := os.ReadFile(filepath.Join(backup, mode, e.Name()))
			if err != nil {
				return err
			}
			if err := cosmicWrite(dir, e.Name(), string(b)); err != nil {
				return err
			}
		}
	}
	return os.RemoveAll(backup)
}
