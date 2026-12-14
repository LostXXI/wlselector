// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"context"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/LostXXI/wlselector/internal/sys"
)

// Wallpaper Engine instalado con SteamCMD. Las escenas solo necesitan su carpeta assets (shaders base, efectos,
// partículas, fuentes…, unos 90 MB): al terminar de instalarlo, WLSelector se queda con esa carpeta en la suya propia y
// borra el resto (el programa de Windows, sus fondos de ejemplo, la interfaz…, unos 680 MB). Se instala con la cuenta
// del usuario, que tiene que tener Wallpaper Engine: WLSelector no reparte nada de Wallpaper Engine.

// engineSize es lo que ocupa Wallpaper Engine entero (para el avance cuando SteamCMD no dice cuánto lleva).
const engineSize = 780 << 20

// OwnAssets es la carpeta assets de Wallpaper Engine que guarda WLSelector (lo único que queda tras instalarlo).
func OwnAssets() string { return filepath.Join(sys.DataDir(), "wallpaper-engine", "assets") }

// engineDir es donde SteamCMD instala Wallpaper Engine entero.
func engineDir() string { return filepath.Join(steamDir(), "steamapps", "common", "wallpaper_engine") }

func engineManifest() string {
	return filepath.Join(steamDir(), "steamapps", "appmanifest_"+AppID+".acf")
}

func engineDownloading() string { return filepath.Join(steamDir(), "steamapps", "downloading", AppID) }

// hasAssets dice si en esa carpeta hay una carpeta assets de Wallpaper Engine que se pueda usar.
func hasAssets(d string) bool { return sys.IsFile(filepath.Join(d, "shaders", "genericimage2.frag")) }

// FullEngine dice si Wallpaper Engine está instalado entero (de antes, o una instalación que se cortó al recortarse):
// entonces Trim puede liberar espacio.
func FullEngine() bool { return sys.IsDir(engineDir()) }

// EngineState es cómo va la instalación de Wallpaper Engine.
type EngineState struct {
	Phase string // preparing | downloading | verifying | trimming
	Done  int64  // bytes descargados (0 si no se sabe)
	Total int64  // bytes en total (0 si no se sabe)
	Pct   int    // 0–100
}

var (
	updateRe      = regexp.MustCompile(`Update state \(0x([0-9a-fA-F]+)\) ([a-z ]+), progress: ([0-9.]+) \((\d+) / (\d+)\)`)
	installedRe   = regexp.MustCompile(`Success! App '` + AppID + `' (?:fully installed|already up to date)`)
	installFailRe = regexp.MustCompile(`(?i)ERROR! Failed to install app '` + AppID + `' \(([^)]*)\)`)
	stateFailRe   = regexp.MustCompile(`Error! App '` + AppID + `' state is (0x[0-9a-fA-F]+) after update job`)
)

// parseUpdate lee la última línea de avance de SteamCMD («Update state (0x61) downloading, progress: 45.23 (352321536 /
// 778956800)»). ok es false si en ese texto no hay ninguna.
func parseUpdate(text string) (st EngineState, ok bool) {
	all := updateRe.FindAllStringSubmatch(text, -1)
	if len(all) == 0 {
		return st, false
	}
	m := all[len(all)-1]
	pct, _ := strconv.ParseFloat(m[3], 64)
	st.Done, _ = strconv.ParseInt(m[4], 10, 64)
	st.Total, _ = strconv.ParseInt(m[5], 10, 64)
	st.Pct = int(min(max(pct, 0), 100))
	switch {
	case strings.Contains(m[2], "download"):
		st.Phase = "downloading"
	case strings.Contains(m[2], "verif"), strings.Contains(m[2], "commit"):
		st.Phase = "verifying"
	default: // preallocating, reconfiguring…
		st.Phase = "preparing"
	}
	return st, true
}

// parseInstall interpreta cómo terminó la instalación.
func parseInstall(out string) error {
	switch {
	case installedRe.MatchString(out):
		return nil
	case strings.Contains(out, "Cached credentials not found") || strings.Contains(out, "No cached credentials"):
		return ErrNeedLogin
	}
	if m := installFailRe.FindStringSubmatch(out); m != nil {
		if strings.Contains(strings.ToLower(m[1]), "subscription") {
			return errors.New("tu cuenta de Steam no tiene Wallpaper Engine: hay que comprarlo en Steam para poder usar las escenas")
		}
		if strings.Contains(strings.ToLower(m[1]), "disk") {
			return errors.New("no hay espacio libre suficiente: hacen falta unos 800 MB mientras se instala")
		}
		return errors.New("Steam no pudo instalar Wallpaper Engine: " + m[1])
	}
	if m := loginFail.FindStringSubmatch(out); m != nil {
		return loginError(m[1])
	}
	if m := stateFailRe.FindStringSubmatch(out); m != nil {
		return errors.New("la instalación de Wallpaper Engine se cortó (estado " + m[1] + "): vuelve a intentarlo, sigue donde lo dejó")
	}
	return errors.New("SteamCMD no terminó la instalación: " + sys.LastLine(out, "sin respuesta"))
}

// InstallEngine instala Wallpaper Engine con SteamCMD y la sesión guardada, y se queda solo con su carpeta assets.
// progress recibe cómo va (desde otra goroutine). Se corta cancelando ctx; lo descargado se aprovecha la próxima vez.
func InstallEngine(ctx context.Context, progress func(EngineState)) error {
	if !Installed() {
		return errors.New("falta SteamCMD: inicia sesión en Steam primero")
	}
	user := Account()
	if user == "" || !LoggedIn() {
		return ErrNeedLogin
	}
	progress(EngineState{Phase: "preparing"})
	ctx, cancel := context.WithTimeout(ctx, 4*time.Hour)
	defer cancel()
	// Wallpaper Engine es un programa de Windows: sin forzar la plataforma, SteamCMD de Linux no lo baja.
	c := command(ctx, "+@sSteamCmdForcePlatformType", "windows", "+@NoPromptForPassword", "1", "+login", user,
		"+app_update", AppID, "+quit")
	stdout, err := c.StdoutPipe()
	if err != nil {
		return err
	}
	c.Stderr = io.Discard
	if err := c.Start(); err != nil {
		return err
	}
	out := followInstall(ctx, stdout, progress)
	c.Wait()
	switch err := ctx.Err(); {
	case errors.Is(err, context.Canceled):
		return context.Canceled
	case err != nil:
		return errors.New("la instalación tardó demasiado: vuelve a intentarlo, sigue donde lo dejó")
	}
	if err := parseInstall(out); err != nil {
		return err
	}
	progress(EngineState{Phase: "trimming", Pct: 100})
	return Trim()
}

// followInstall pasa a progress el avance de la instalación hasta que SteamCMD termina, y devuelve todo lo que escribió.
func followInstall(ctx context.Context, stdout io.Reader, progress func(EngineState)) string {
	chunks, read := readChunks(ctx, stdout)
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
	var out strings.Builder
	last, parsed := EngineState{Phase: "preparing"}, false
	report := func(st EngineState) {
		if st != last {
			last = st
			progress(st)
		}
	}
	for {
		select {
		case s := <-chunks:
			out.WriteString(s)
			// las líneas pueden llegar partidas en dos trozos: se mira el final de todo lo leído
			text := out.String()
			if st, ok := parseUpdate(text[max(0, len(text)-len(s)-300):]); ok {
				parsed = true
				report(st)
			}
		case <-tick.C:
			if parsed {
				continue // SteamCMD da su avance: no hace falta medir
			}
			if st, ok := sizeProgress(); ok {
				report(st)
			}
		case <-read:
			for len(chunks) > 0 {
				out.WriteString(<-chunks)
			}
			return out.String()
		}
	}
}

// readChunks lee r a trozos y los manda limpios por chunks (SteamCMD a veces escribe el avance sin salto de línea);
// done se cierra cuando r se acaba.
func readChunks(ctx context.Context, r io.Reader) (chunks chan string, done chan struct{}) {
	chunks, done = make(chan string, 16), make(chan struct{})
	go func() {
		defer close(done)
		buf := make([]byte, 4096)
		for {
			n, err := r.Read(buf)
			if n > 0 {
				select {
				case chunks <- clean(string(buf[:n])):
				case <-ctx.Done():
				}
			}
			if err != nil {
				return
			}
		}
	}()
	return chunks, done
}

// sizeProgress es el avance según lo que ocupa lo descargado, para cuando SteamCMD no escribe líneas de avance (a veces
// no lo hace por una tubería). Se queda en el 95 % como mucho: lo que ocupa al final no se sabe exacto.
func sizeProgress() (EngineState, bool) {
	got := dirSize(engineDownloading()) + dirSize(engineDir())
	if got <= 0 {
		return EngineState{}, false
	}
	return EngineState{Phase: "downloading", Done: got, Total: engineSize, Pct: int(min(got*100/engineSize, 95))}, true
}

// Trim deja solo lo que necesitan las escenas: mueve la carpeta assets de Wallpaper Engine instalado entero a la de
// WLSelector y borra el resto. Si ya estaba recortado, no hace nada.
func Trim() error {
	src := filepath.Join(engineDir(), "assets")
	if !hasAssets(src) {
		if hasAssets(OwnAssets()) {
			return nil
		}
		return errors.New("Wallpaper Engine no está instalado (falta su carpeta assets)")
	}
	dst := OwnAssets()
	if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
		return err
	}
	old := dst + ".vieja"
	if err := os.RemoveAll(old); err != nil {
		return err
	}
	if sys.Exists(dst) { // la de antes se aparta hasta que la nueva esté en su sitio
		if err := os.Rename(dst, old); err != nil {
			return err
		}
	}
	if err := os.Rename(src, dst); err != nil { // misma carpeta de datos: no copia nada
		if sys.Exists(old) {
			os.Rename(old, dst)
		}
		return err
	}
	os.RemoveAll(old)
	// El resto de Wallpaper Engine sobra. Sin su manifiesto, SteamCMD lo da por desinstalado (la licencia sigue en la
	// cuenta y el Workshop se descarga igual).
	if err := os.RemoveAll(engineDir()); err != nil {
		return err
	}
	os.Remove(engineManifest())
	return os.RemoveAll(engineDownloading())
}

// RemoveEngine borra lo que WLSelector guarda de Wallpaper Engine (y una instalación entera, si la hay). Las escenas
// dejan de poder dibujarse hasta que se vuelva a instalar.
func RemoveEngine() error {
	for _, d := range []string{filepath.Dir(OwnAssets()), engineDir(), engineDownloading()} {
		if err := os.RemoveAll(d); err != nil {
			return err
		}
	}
	os.Remove(engineManifest())
	return nil
}

// EngineBytes es lo que ocupa Wallpaper Engine en el equipo (la carpeta assets propia más una instalación entera).
func EngineBytes() int64 {
	return dirSize(filepath.Dir(OwnAssets())) + dirSize(engineDir())
}
