// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"context"
	"errors"
	"strings"

	"github.com/LostXXI/wlselector/internal/qml"
	"github.com/LostXXI/wlselector/internal/steam"
)

// Cuenta de Steam (para descargar fondos del Workshop de Wallpaper Engine). El inicio de sesión se hace aquí mismo,
// hablando con SteamCMD: la contraseña llega de la ventana, se le pasa a SteamCMD cuando la pide y se olvida. No se
// guarda en ningún sitio ni pasa por la línea de órdenes.

// steamHiddenKey: el usuario ocultó el aviso de Steam de arriba de la ventana («No uso Wallpaper Engine»).
const steamHiddenKey = "steam/hideBanner"

func (b *bridge) connectSteam() {
	b.Do("loadSteam", func(qml.Args) { b.loadSteam() })
	b.Do("openSteamPage", func(a qml.Args) {
		if id, ok := steam.IDFromURL(a.Str(0)); ok {
			openURL(steam.PageURL(id, steam.HasClient()))
		}
	})
	b.Do("steamLogin", func(a qml.Args) { b.steamLogin(a.Str(0), a.Str(1)) })
	b.Do("steamAnswer", func(a qml.Args) { b.steamAnswer(a.Str(0)) })
	b.Do("steamCancelLogin", func(qml.Args) { b.steamCancel() })
	b.Do("installEngine", func(qml.Args) { b.installEngine() })
	b.Do("setSteamHidden", func(a qml.Args) {
		qml.SetSetting(steamHiddenKey, a.Bool(0))
		b.Set(map[string]any{"steamHidden": a.Bool(0)})
	})
	b.Set(map[string]any{"steamHidden": qml.Setting(steamHiddenKey, "false") == "true"})
	b.Do("cancelEngine", func(qml.Args) {
		if b.engineCancel != nil {
			b.engineCancel()
		}
	})
	b.Do("trimEngine", func(qml.Args) {
		b.run(func(r result) {
			if r.err != nil {
				b.problem("No se pudo liberar espacio: %v", r.err)
			} else {
				b.notice("%s", strings.TrimSpace(r.out))
			}
			b.loadSteam()
		}, "steam", "engine", "trim")
	})
	b.Do("removeEngine", func(qml.Args) {
		b.run(func(r result) {
			if r.err != nil {
				b.problem("No se pudo borrar Wallpaper Engine: %v", r.err)
			} else {
				b.notice("Wallpaper Engine borrado")
			}
			b.loadSteam()
		}, "steam", "engine", "remove")
	})
	// La carpeta de Wallpaper Engine elegida a mano ("" vuelve a buscarla sola).
	b.Do("setEngineFolder", func(a qml.Args) {
		args := []string{"steam", "engine", "use", "--auto"}
		if dirs := localPaths([]string{a.Str(0)}); a.Str(0) != "" && len(dirs) > 0 {
			args = []string{"steam", "engine", "use", dirs[0]}
		}
		b.run(func(r result) {
			if r.err != nil {
				b.problem("%v", r.err)
			} else {
				b.notice("%s", strings.TrimSpace(r.out))
			}
			b.loadSteam()
		}, args...)
	})
	b.Do("steamLogout", func(qml.Args) {
		b.run(func(r result) {
			if r.err != nil {
				b.problem("No se pudo cerrar la sesión de Steam: %v", r.err)
			} else {
				b.notice("Sesión de Steam cerrada")
			}
			b.loadSteam()
		}, "steam", "logout")
	})
	b.Do("setSteamAdult", func(a qml.Args) {
		on := map[bool]string{true: "on", false: "off"}[a.Bool(0)]
		b.run(func(r result) {
			if r.err != nil {
				b.problem("No se pudo cambiar: %v", r.err)
			}
			b.loadSteam()
		}, "steam", "adult", on)
	})
	// La clave de la API de Steam: se prueba y se guarda aquí mismo (no pasa por una orden, donde se vería en la lista de
	// procesos).
	b.Do("setSteamApiKey", func(a qml.Args) {
		key := a.Str(0)
		b.Set(map[string]any{"steamKeyBusy": true, "steamKeyError": ""})
		go func() {
			err := steam.SetAPIKey(key)
			qml.Post(func() {
				msg := ""
				if err != nil {
					msg = tr(err.Error())
				} else {
					b.notice("Clave guardada: el Workshop se busca con la API oficial de Steam")
				}
				b.Set(map[string]any{"steamKeyBusy": false, "steamKeyError": msg})
				b.loadSteam()
			})
		}()
	})
	b.Do("removeSteamApiKey", func(qml.Args) {
		if err := steam.RemoveAPIKey(); err != nil {
			b.problem("No se pudo quitar la clave: %v", err)
		} else {
			b.notice("Clave quitada: el Workshop se busca en su página pública, como antes")
		}
		b.Set(map[string]any{"steamKeyError": ""})
		b.loadSteam()
	})
	b.loadSteam()
}

// loadSteam lee el estado: si SteamCMD está, con qué cuenta y si hay sesión guardada.
func (b *bridge) loadSteam() {
	b.run(func(r result) {
		if r.err == nil {
			b.Set(map[string]any{"steam": r.json().Any})
		}
	}, "steam", "status", "--json")
}

// steamStep avisa a la ventana: password, emailCode, appCode, working (con el texto), done o failed (con el motivo).
func (b *bridge) steamStep(step, message string) { b.Emit("steamLoginStep", step, tr(message)) }

func (b *bridge) steamLogin(user, password string) {
	if b.login != nil {
		b.login.Cancel()
		b.login = nil
	}
	b.loginGen++
	gen := b.loginGen
	// post manda a la ventana lo de este inicio de sesión, salvo que ya haya otro (o se haya cancelado): si no, el «no se
	// pudo» de uno abandonado taparía al que sigue en marcha.
	post := func(f func()) {
		qml.Post(func() {
			if gen == b.loginGen {
				f()
			}
		})
	}
	go func() {
		if !steam.Installed() {
			if err := steam.Install(func(s string) { post(func() { b.steamStep("working", s) }) }); err != nil {
				post(func() { b.steamStep("failed", err.Error()) })
				return
			}
		}
		post(func() { b.steamStep("working", "Iniciando sesión…") })
		l, err := steam.StartLogin(user)
		if err != nil {
			post(func() { b.steamStep("failed", err.Error()) })
			return
		}
		qml.Post(func() {
			if gen == b.loginGen {
				b.login = l
			} else {
				l.Cancel() // se canceló o se empezó otro mientras arrancaba
			}
		})
		for ev := range l.Events {
			switch ev.Step {
			case steam.NeedPassword:
				if password == "" { // ya se usó: Steam la pide otra vez
					l.Cancel()
					break
				}
				l.Answer(password)
				password = "" // no se guarda más de lo necesario
			case steam.NeedEmailCode:
				post(func() { b.steamStep("emailCode", "") })
			case steam.NeedAppCode:
				post(func() { b.steamStep("appCode", "") })
			case steam.NeedPhoneOK:
				post(func() { b.steamStep("phone", "") })
			case steam.LoggedInOK:
				qml.Post(b.loadSteam) // la sesión quedó guardada aunque ya no se esté mirando
				post(func() {
					b.login = nil
					b.steamStep("done", steam.Account())
				})
			case steam.LoginFailed:
				err := ev.Err
				if err == nil {
					err = errors.New("no se pudo iniciar sesión")
				}
				post(func() {
					b.login = nil
					b.steamStep("failed", err.Error())
					b.loadSteam()
				})
			}
		}
	}()
}

func (b *bridge) steamAnswer(code string) {
	if b.login == nil {
		b.steamStep("failed", "el inicio de sesión ya terminó: vuelve a empezar")
		return
	}
	b.steamStep("working", "Comprobando el código…")
	// Si falla, es que SteamCMD ya terminó (p. ej. se aprobó en el móvil mientras tanto): cómo acabó lo dice el evento
	// que llega justo después, no esto.
	b.login.Answer(code)
}

func (b *bridge) steamCancel() {
	if b.login != nil {
		b.login.Cancel()
		b.login = nil
	}
	b.loginGen++ // lo que aún llegue de él ya no cuenta
}

// installEngine instala Wallpaper Engine con la sesión guardada (solo se queda lo que usan las escenas). El avance va a
// Bridge.engineJob.
func (b *bridge) installEngine() {
	if b.engineCancel != nil {
		return
	}
	ctx, cancel := context.WithCancel(context.Background())
	b.engineCancel = cancel
	job := func(phase string, st steam.EngineState, err string) {
		b.Set(map[string]any{"engineJob": map[string]any{"running": phase != "done" && phase != "failed" && phase != "cancelled",
			"phase": phase, "pct": st.Pct, "doneMB": st.Done >> 20, "totalMB": st.Total >> 20, "error": err}})
	}
	job("preparing", steam.EngineState{}, "")
	go func() {
		err := steam.InstallEngine(ctx, func(st steam.EngineState) { qml.Post(func() { job(st.Phase, st, "") }) })
		qml.Post(func() {
			b.engineCancel = nil
			cancel()
			switch {
			case errors.Is(err, context.Canceled):
				job("cancelled", steam.EngineState{}, "")
			case err != nil:
				job("failed", steam.EngineState{}, err.Error())
				if errors.Is(err, steam.ErrNeedLogin) {
					b.Emit("steamLoginNeeded")
				}
			default:
				job("done", steam.EngineState{Pct: 100}, "")
				b.notice("Wallpaper Engine listo: ya se pueden usar las escenas")
			}
			b.loadSteam()
		})
	}()
}
