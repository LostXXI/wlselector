// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeSteamCMD hace de SteamCMD en una carpeta de prueba. Como el de verdad, steamcmd.sh no se sustituye por el programa:
// lo lanza como hijo (linux32/steamcmd), que es quien escribe. body es lo que hace ese hijo (sh).
func fakeSteamCMD(t *testing.T, body string) {
	t.Helper()
	t.Setenv("XDG_DATA_HOME", t.TempDir())
	os.MkdirAll(filepath.Join(Dir(), "linux32"), 0o755)
	os.WriteFile(script(), []byte("#!/bin/sh\n\"$(dirname \"$0\")/linux32/steamcmd\" \"$@\"\nexit $?\n"), 0o755)
	os.WriteFile(filepath.Join(Dir(), "linux32", "steamcmd"), []byte("#!/bin/sh\n"+body), 0o755)
}

// Lo que escribe SteamCMD hasta esperar la aprobación en el móvil (después de recibir la contraseña).
const phoneWait = `printf 'Logging in user '"'"'lostxxi'"'"' to Steam Public...\npassword: '
read pw
printf '\nThis account is protected by a Steam Guard mobile authenticator.\nPlease confirm the login in the Steam Mobile app on your phone.\n\nWaiting for confirmation...'
`

// saveSession hace lo que hace SteamCMD al aceptar Steam el inicio de sesión: guarda la sesión y apunta el «OK».
func saveSession() string {
	return `mkdir -p "$HOME/Steam/config" "$HOME/Steam/logs"
cat > "$HOME/Steam/config/config.vdf" <<'V'
` + configText + `
V
echo "[$(date '+%Y-%m-%d %H:%M:%S')] [Logging On, 4, 3] [U:1:1] RecvMsgClientLogOnResponse() : [U:1:1] 'OK'" >> "$HOME/Steam/logs/connection_log.txt"
`
}

// oldSession deja una sesión de la cuenta y un «OK» de hace rato, como si ya se hubiera iniciado sesión otro día.
func oldSession(t *testing.T) {
	t.Helper()
	os.MkdirAll(filepath.Dir(configVDF()), 0o755)
	os.MkdirAll(filepath.Join(steamDir(), "logs"), 0o755)
	os.WriteFile(configVDF(), []byte(configText), 0o644)
	old := time.Now().Add(-time.Hour).Format("2006-01-02 15:04:05")
	os.WriteFile(filepath.Join(steamDir(), "logs", "connection_log.txt"),
		[]byte("["+old+"] [Logging On, 4, 3] [U:1:1] RecvMsgClientLogOnResponse() : [U:1:1] 'OK'\n"), 0o644)
}

// login inicia sesión con el SteamCMD falso: contesta la contraseña la primera vez (la segunda, abandona, como la
// ventana), y devuelve cómo acabó y cuánto tardó. onPhone se llama al pedir la aprobación en el móvil.
func login(t *testing.T, onPhone func(*Login)) (Event, time.Duration) {
	t.Helper()
	start := time.Now()
	l, err := StartLogin("lostxxi")
	if err != nil {
		t.Fatal(err)
	}
	var last Event
	asked := false
	timeout := time.After(20 * time.Second)
	for {
		select {
		case ev, open := <-l.Events:
			if !open {
				return last, time.Since(start)
			}
			last = ev
			switch ev.Step {
			case NeedPassword:
				if asked {
					l.Cancel()
				}
				asked = true
				l.Answer("secreto")
			case NeedPhoneOK:
				if onPhone != nil {
					onPhone(l)
				}
			}
		case <-timeout:
			t.Fatal("el inicio de sesión no terminó: SteamCMD sigue vivo")
		}
	}
}

func shortTimeout(t *testing.T) {
	old := loginTimeout
	loginTimeout = 2 * time.Second
	t.Cleanup(func() { loginTimeout = old })
}

// Aprobado en el móvil: SteamCMD guarda la sesión, aunque no escriba el «Waiting for user info...OK» de siempre.
func TestLoginPhoneApprovedWithoutOKText(t *testing.T) {
	fakeSteamCMD(t, phoneWait+"sleep 0.5\n"+saveSession()+"printf '\\nUnloading Steam API...OK\\n'\n")
	if ev, _ := login(t, nil); ev.Step != LoggedInOK {
		t.Fatal("dijo que falló:", ev.Err)
	}
}

// Nadie aprueba en el móvil: se acaba el tiempo, se corta SteamCMD entero (también su hijo) y se dice que no.
func TestLoginTimeout(t *testing.T) {
	shortTimeout(t)
	fakeSteamCMD(t, phoneWait+"sleep 60\n"+saveSession())
	ev, took := login(t, nil)
	if ev.Step != LoginFailed || !strings.Contains(ev.Err.Error(), "se acabó el tiempo") {
		t.Fatal(ev)
	}
	if took > 10*time.Second {
		t.Fatal("tardó", took, "en cortar SteamCMD")
	}
	if LoggedIn() {
		t.Fatal("SteamCMD siguió vivo y guardó la sesión después de cortarlo")
	}
}

// Se acaba el tiempo habiendo ya una sesión de otro día de la misma cuenta: eso no convierte el intento en bueno.
func TestLoginTimeoutWithOldSession(t *testing.T) {
	shortTimeout(t)
	fakeSteamCMD(t, phoneWait+"sleep 60\n")
	oldSession(t)
	if ev, _ := login(t, nil); ev.Step != LoginFailed || !strings.Contains(ev.Err.Error(), "se acabó el tiempo") {
		t.Fatal(ev)
	}
}

// El propio SteamCMD se cansa de esperar la aprobación («ERROR (Timeout)»): falla y se explica.
func TestLoginSteamTimeout(t *testing.T) {
	fakeSteamCMD(t, phoneWait+"printf 'Waiting for confirmation...\\nWait for confirmation timed out.Timed out waiting for confirmation.\\nERROR (Timeout)\\n'\n")
	oldSession(t)
	ev, _ := login(t, nil)
	if ev.Step != LoginFailed || !strings.Contains(ev.Err.Error(), "no se aprobó a tiempo") {
		t.Fatal(ev)
	}
}

// Contraseña incorrecta con una sesión de otro día guardada: falla, y dice por qué.
func TestLoginWrongPasswordWithOldSession(t *testing.T) {
	fakeSteamCMD(t, `printf 'Logging in user x to Steam Public...\npassword: '
read pw
printf 'FAILED (Invalid Password)\npassword: '
read pw
`)
	oldSession(t)
	if ev, _ := login(t, nil); ev.Step != LoginFailed || ev.Err.Error() != "contraseña incorrecta" {
		t.Fatal(ev)
	}
}

// Se cancela mientras se espera el móvil: se corta SteamCMD entero y no llega a guardar nada después.
func TestLoginCancelled(t *testing.T) {
	fakeSteamCMD(t, phoneWait+"sleep 1.5\n"+saveSession())
	ev, took := login(t, func(l *Login) { l.Cancel() })
	if ev.Step != LoginFailed || !strings.Contains(ev.Err.Error(), "se canceló") || took > 10*time.Second {
		t.Fatal(ev, took)
	}
	time.Sleep(2500 * time.Millisecond) // lo que habría tardado el SteamCMD falso en «aprobarse»
	if LoggedIn() {
		t.Fatal("SteamCMD siguió vivo tras cancelar y guardó la sesión")
	}
}
