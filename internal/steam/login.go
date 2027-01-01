// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"context"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LostXXI/wlselector/internal/sys"
)

// ansiEnd dice si un código de color ya llegó entero (desde su «ESC»).
var ansiEnd = regexp.MustCompile(`^\x1b\[[0-9;]*[A-Za-z]`)

// Step es lo que pide SteamCMD durante el inicio de sesión.
type Step int

const (
	NeedPassword  Step = iota // contraseña
	NeedEmailCode             // código de Steam Guard enviado por correo
	NeedAppCode               // código de la app de Steam del móvil
	LoggedInOK                // sesión iniciada y guardada
	LoginFailed               // Err dice por qué
	NeedPhoneOK               // aprobar el inicio de sesión en la app de Steam del móvil (Steam Guard): no se escribe nada
)

// Event es un paso del inicio de sesión.
type Event struct {
	Step Step
	Err  error
}

// Login es un inicio de sesión en curso. Los pasos llegan por Events; las respuestas se mandan con Answer. La
// contraseña y los códigos van directos a la entrada de SteamCMD: no se guardan ni aparecen en la lista de procesos.
type Login struct {
	Events    chan Event
	stdin     io.WriteCloser
	cancel    context.CancelFunc
	once      sync.Once
	cancelled atomic.Bool // lo abandonó quien lo empezó (Cancel)
}

// prompts son los textos con los que SteamCMD pide algo (sin salto de línea detrás). El último no pide escribir: SteamCMD
// espera a que se apruebe el inicio de sesión en el móvil («Please confirm the login in the Steam Mobile app on your
// phone.»).
var prompts = []struct {
	text string
	step Step
}{
	{"password:", NeedPassword},
	{"Steam Guard code:", NeedEmailCode},
	{"Two-factor code:", NeedAppCode},
	{"confirm the login in the Steam Mobile app", NeedPhoneOK},
}

// StartLogin empieza a iniciar sesión con esa cuenta. Al terminar (bien o mal) llega LoggedInOK o LoginFailed y Events se
// cierra.
func StartLogin(user string) (*Login, error) {
	user = strings.TrimSpace(user)
	if user == "" || strings.ContainsAny(user, " \t\"+") {
		return nil, errors.New("escribe tu nombre de cuenta de Steam (el que usas para entrar, sin espacios)")
	}
	if !Installed() {
		return nil, errors.New("falta SteamCMD")
	}
	ctx, cancel := context.WithTimeout(context.Background(), loginTimeout)
	c := command(ctx, "+login", user, "+quit")
	stdin, err := c.StdinPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	stdout, err := c.StdoutPipe()
	if err != nil {
		cancel()
		return nil, err
	}
	if err := c.Start(); err != nil {
		cancel()
		return nil, err
	}
	l := &Login{Events: make(chan Event, 4), stdin: stdin, cancel: cancel}
	before, since := sessionStamp(), time.Now().Truncate(time.Second)
	go func() {
		defer close(l.Events)
		defer cancel()
		ok, reason := watchLogin(stdout, func(s Step) { l.Events <- Event{Step: s} })
		if !ok {
			// Ya se sabe que no salió (p. ej. contraseña incorrecta), pero SteamCMD vuelve a preguntar y se quedaría
			// esperando: se le cierra la entrada y, si aun así no termina, se corta.
			stdin.Close()
			stop := time.AfterFunc(5*time.Second, cancel)
			defer stop.Stop()
		}
		io.Copy(io.Discard, stdout) // lo que escriba hasta cerrarse: hay que leerlo todo antes de Wait
		c.Wait()
		switch {
		case ok && LoggedIn():
			l.Events <- Event{Step: LoggedInOK}
		case newSession(user, before, since):
			// SteamCMD guardó una sesión nueva de esta cuenta y Steam respondió «OK» aunque no se leyera el texto de
			// siempre (p. ej. al aprobar en el móvil): la sesión está iniciada, y eso es lo que cuenta.
			l.Events <- Event{Step: LoggedInOK}
		case ok:
			l.Events <- Event{Step: LoginFailed, Err: errors.New("Steam aceptó el inicio de sesión, pero SteamCMD no guardó la sesión")}
		case reason != "": // lo que dijo Steam, aunque después se cortara SteamCMD
			l.Events <- Event{Step: LoginFailed, Err: loginError(reason)}
		case l.cancelled.Load():
			l.Events <- Event{Step: LoginFailed, Err: errors.New("se canceló el inicio de sesión")}
		case errors.Is(ctx.Err(), context.DeadlineExceeded):
			l.Events <- Event{Step: LoginFailed, Err: errors.New("se acabó el tiempo para iniciar sesión")}
		default:
			l.Events <- Event{Step: LoginFailed, Err: errors.New("SteamCMD se cerró sin iniciar sesión")}
		}
	}()
	return l, nil
}

// loginTimeout es cuánto se espera como mucho a que termine un inicio de sesión (con tiempo para aprobarlo en el móvil o
// buscar el código en el correo).
var loginTimeout = 10 * time.Minute

// sessionStamp resume la sesión guardada ahora mismo, para ver después si SteamCMD guardó otra.
func sessionStamp() string {
	cache, _ := parseVDF(sys.ReadText(configVDF())).path("InstallConfigStore", "Software", "Valve", "Steam", "ConnectCache").(vdf)
	return Account() + "\n" + fmt.Sprint(map[string]any(cache))
}

// newSession dice si, desde since, quedó guardada una sesión nueva de user que Steam aceptó. Hacen falta las dos pruebas:
// que config.vdf tenga una sesión de esa cuenta distinta de la de antes (before), y que el registro de conexiones de
// SteamCMD diga que Steam respondió «OK» desde since. Con una sola, una sesión de antes o el «OK» de otra descarga
// harían pasar por bueno un inicio de sesión que no lo fue.
func newSession(user, before string, since time.Time) bool {
	if !LoggedIn() || !strings.EqualFold(Account(), user) || sessionStamp() == before {
		return false
	}
	return logonOKSince(sys.ReadText(filepath.Join(steamDir(), "logs", "connection_log.txt")), since)
}

// logonOKSince busca en el registro de conexiones de SteamCMD un inicio de sesión aceptado por Steam desde since:
//
//	[2027-01-01 02:35:03] [Logging On, 4, 3] [U:1:…] RecvMsgClientLogOnResponse() : [U:1:…] 'OK'
func logonOKSince(log string, since time.Time) bool {
	lines := strings.Split(log, "\n")
	for i := len(lines) - 1; i >= 0; i-- {
		line := lines[i]
		if len(line) < 21 || line[0] != '[' {
			continue
		}
		at, err := time.ParseInLocation("2006-01-02 15:04:05", line[1:20], time.Local)
		if err != nil {
			continue
		}
		if at.Before(since) {
			return false // de aquí hacia arriba, todo es de antes
		}
		if strings.Contains(line, "RecvMsgClientLogOnResponse()") && strings.HasSuffix(strings.TrimSpace(line), "'OK'") {
			return true
		}
	}
	return false
}

// watchLogin lee la salida de SteamCMD y avisa de cada cosa que pide. Devuelve si la sesión quedó iniciada o, si
// falló, el motivo que dio SteamCMD.
func watchLogin(r io.Reader, ask func(Step)) (ok bool, reason string) {
	pending := "" // lo leído desde la última pregunta
	carry := ""   // un código de color cortado entre dos lecturas: se limpia con la siguiente
	buf := make([]byte, 4096)
	for {
		n, err := r.Read(buf)
		data := carry + string(buf[:n])
		carry = ""
		if i := strings.LastIndex(data, "\x1b"); i >= 0 && err == nil && !ansiEnd.MatchString(data[i:]) {
			data, carry = data[:i], data[i:]
		}
		pending += clean(data)
		for at, step, size := firstPrompt(pending); at >= 0; at, step, size = firstPrompt(pending) {
			if ok, why, ended := loginResult(pending[:at]); ended {
				return ok, why // si falló y vuelve a preguntar, mejor decir por qué
			}
			ask(step)
			pending = pending[at+size:]
		}
		ok, why, ended := loginResult(pending)
		if ok {
			return true, ""
		}
		if ended {
			reason = why
		}
		if err != nil {
			return false, reason
		}
	}
}

// firstPrompt busca la primera pregunta de SteamCMD en text: dónde está, qué pide y cuánto ocupa (at < 0: ninguna).
func firstPrompt(text string) (at int, step Step, size int) {
	at = -1
	for _, p := range prompts {
		if i := strings.Index(text, p.text); i >= 0 && (at < 0 || i < at) {
			at, step, size = i, p.step, len(p.text)
		}
	}
	return at, step, size
}

// loginResult mira si SteamCMD ya dijo cómo acabó el inicio de sesión: bien, o mal y por qué (ended: lo dijo).
func loginResult(text string) (ok bool, reason string, ended bool) {
	if strings.Contains(text, "Waiting for user info...OK") {
		return true, "", true
	}
	if m := loginFail.FindStringSubmatch(text); m != nil {
		return false, m[1], true
	}
	return false, "", false
}

// Answer manda la respuesta a lo último que pidió SteamCMD (contraseña o código).
func (l *Login) Answer(text string) error {
	if strings.ContainsAny(text, "\r\n") {
		return errors.New("no puede tener saltos de línea")
	}
	_, err := io.WriteString(l.stdin, text+"\n")
	return err
}

// Cancel abandona el inicio de sesión.
func (l *Login) Cancel() {
	l.once.Do(func() { l.cancelled.Store(true); l.stdin.Close(); l.cancel() })
}
