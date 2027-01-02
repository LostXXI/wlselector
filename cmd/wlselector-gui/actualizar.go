// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/LostXXI/wlselector"
	"github.com/LostXXI/wlselector/internal/apps"
	"github.com/LostXXI/wlselector/internal/qml"
	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/update"
)

// Actualizaciones del AppImage integrado (internal/update): al abrir la ventana se mira en GitHub si hay una versión
// nueva y, si la hay, un aviso ofrece «Actualizar». Se descarga, se comprueba su suma, se pone en el sitio del integrado
// (~/Applications/WLSelector.AppImage) y se vuelve a integrar sin preguntas (--integrar --actualizar: sin instalar
// paquetes ni tocar nada opcional). Los lanzadores apuntan a ese archivo: desde ahí, todo abre la versión nueva.
//
// Solo con el AppImage integrado: instalado desde el código, se actualiza con git pull e install.sh.
//
// updateState: "" (nada), "checking", "available", "downloading", "installing", "done", "uptodate", "error" o
// "terminal" (ya está la versión nueva, pero hay que terminar de integrarla en una terminal).

const (
	updateCheckKey      = "update/check"      // buscar al abrir la ventana
	updatePrereleaseKey = "update/prerelease" // contar también las versiones de prueba
)

// updatesSupported: hay un AppImage integrado (y es un equipo x86_64, el único AppImage que se publica).
func updatesSupported() bool {
	img := integratedAppImage()
	return runtime.GOARCH == "amd64" && img != "" && sys.IsFile(img)
}

// prereleaseDefault: mientras WLSelector no llegue a la 1.0, todas las versiones son de prueba.
func prereleaseDefault() string {
	if update.Newer("1.0.0", wlselector.Version()) {
		return "true"
	}
	return "false"
}

func (b *bridge) connectUpdates() {
	b.Do("checkUpdate", func(a qml.Args) { b.checkUpdate(true) })
	b.Do("setUpdateOptions", func(a qml.Args) {
		qml.SetSetting(updateCheckKey, a.Bool(0))
		qml.SetSetting(updatePrereleaseKey, a.Bool(1))
		b.loadUpdateOptions()
	})
	b.Do("installUpdate", func(qml.Args) { b.installUpdate() })
	b.Do("dismissUpdate", func(qml.Args) { b.Set(map[string]any{"updateDismissed": true}) })
	b.Do("restartApp", func(qml.Args) { b.restartApp() })
}

// restartApp abre la ventana otra vez y cierra esta: un momento después, para que no se encuentren las dos abiertas.
func (b *bridge) restartApp() {
	gui := filepath.Join(os.Getenv("HOME"), ".local", "bin", "wlselector-gui")
	if !sys.IsFile(gui) {
		gui = integratedAppImage()
	}
	if !sys.IsFile(gui) { // sin integrar (desde el código, una prueba): este mismo programa
		gui, _ = os.Executable()
	}
	apps.Start(os.Getenv("HOME"), "sh", "-c", `sleep 1; exec "$0"`, gui)
	qml.Post(func() { b.Emit("quitRequested") })
}

func (b *bridge) loadUpdateOptions() {
	b.Set(map[string]any{
		"updateSupported":  updatesSupported(),
		"updateCheck":      qml.Setting(updateCheckKey, "true") == "true",
		"updatePrerelease": qml.Setting(updatePrereleaseKey, prereleaseDefault()) == "true",
		"updateCurrent":    wlselector.Version(),
	})
}

// loadUpdates: al abrir la ventana, si está activado, se busca (sin avisar si falla: no es algo que se haya pedido).
func (b *bridge) loadUpdates() {
	b.loadUpdateOptions()
	if updatesSupported() && qml.Setting(updateCheckKey, "true") == "true" {
		b.checkUpdate(false)
	}
}

var pendingUpdate *update.Release

// checkUpdate busca una versión nueva. asked: lo pidió el usuario (se dice también si ya está al día o si falla).
func (b *bridge) checkUpdate(asked bool) {
	if !updatesSupported() {
		return
	}
	current, pre := wlselector.Version(), qml.Setting(updatePrereleaseKey, prereleaseDefault()) == "true"
	if asked {
		b.Set(map[string]any{"updateState": "checking", "updateError": ""})
	}
	go func() {
		rel, err := update.Latest(current, pre)
		qml.Post(func() {
			switch {
			case err != nil && asked:
				b.Set(map[string]any{"updateState": "error", "updateError": err.Error()})
			case err != nil:
			case rel == nil:
				if asked {
					b.Set(map[string]any{"updateState": "uptodate"})
				}
			default:
				pendingUpdate = rel
				b.Set(map[string]any{"updateState": "available", "updateVersion": rel.Version, "updatePage": rel.Page,
					"updateNotes": rel.Notes, "updateTest": rel.Prerelease, "updateDismissed": false, "updateError": ""})
			}
		})
	}()
}

// installUpdate descarga la versión nueva encima del AppImage integrado y lo vuelve a integrar.
func (b *bridge) installUpdate() {
	rel, dest := pendingUpdate, integratedAppImage()
	if rel == nil || dest == "" {
		return
	}
	b.Set(map[string]any{"updateState": "downloading", "updateProgress": 0, "updateError": ""})
	go func() {
		err := update.Download(rel, dest, func(pct int) {
			qml.Post(func() { b.Set(map[string]any{"updateProgress": pct}) })
		})
		if err != nil {
			qml.Post(func() { b.Set(map[string]any{"updateState": "error", "updateError": err.Error()}) })
			return
		}
		qml.Post(func() { b.Set(map[string]any{"updateState": "installing"}) })
		// Volver a integrar (menú, atajo, fondo de escenas de KDE, el selector rápido…) con la versión nueva.
		log := filepath.Join(sys.CacheDir(), "actualizacion.log")
		os.MkdirAll(filepath.Dir(log), 0o755)
		out, _ := os.Create(log)
		c := exec.Command(dest, "--integrar", "--actualizar")
		c.Dir, c.Env, c.Stdout, c.Stderr = os.Getenv("HOME"), sys.ExternalEnv(), out, out
		done := make(chan error, 1)
		go func() { done <- c.Run() }()
		var ierr error
		select {
		case ierr = <-done:
		case <-time.After(5 * time.Minute):
			ierr = os.ErrDeadlineExceeded
			if c.Process != nil {
				c.Process.Kill()
			}
		}
		if out != nil {
			out.Close()
		}
		qml.Post(func() {
			if ierr != nil {
				// El AppImage nuevo ya está en su sitio (y lo abren los lanzadores): solo faltó volver a integrarlo.
				// Se termina en una terminal, como la primera vez (allí se ve qué falla y se puede responder).
				b.Set(map[string]any{"updateState": "terminal", "appImageOffer": "", "updateError": trf(
					"La versión %s ya está instalada, pero falta terminar de integrarla: sigue los pasos en la terminal.", rel.Version)})
				b.integrateIn(dest)
				return
			}
			pendingUpdate = nil
			b.Set(map[string]any{"updateState": "done", "updateVersion": rel.Version})
		})
	}()
}
