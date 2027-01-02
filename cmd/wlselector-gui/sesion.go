// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"fmt"
	"net"
	"os"
	"os/signal"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/LostXXI/wlselector/internal/qml"
	"github.com/LostXXI/wlselector/internal/sys"
)

// session es el selector rápido de una sola instancia: si ya hay uno abierto, se le pide que se cierre y este proceso
// termina sin arrancar siquiera Qt. Así, pulsar Meta+Alt+W muchas veces lo abre y lo cierra en vez de amontonar ventanas.
//
// Preparado (resident): al cerrarse, el selector se oculta en vez de terminar, y la siguiente pulsación solo lo vuelve a
// mostrar (casi al instante: Qt, la ventana y la lista ya están). Las pulsaciones llegan por el socket o, desde el
// lanzador del AppImage (sin montar el AppImage), con SIGUSR1 al proceso apuntado en hudPidFile.
type session struct {
	l       net.Listener
	post    func(func()) // qml.Post (otra cosa en las pruebas)
	presses chan bool    // una pulsación del atajo (true: «--imagenes», empezar en las imágenes)
	// Se ejecutan en el hilo principal. onPress: acaba de llegar una pulsación, la ventana ya puede empezar a irse. Después, una
	// de las otras dos: onToggle (se cierra) u onStay (llegó otra enseguida: se queda).
	onPress, onToggle, onStay func()
	resident                  bool
	shown                     atomic.Bool // (preparado) la ventana está a la vista
	onShow                    func(images bool)
}

// notAPress es lo que envía «--oculto» si ya hay un selector: solo mira si está.
const notAPress = "existe"

func hudSocket() string {
	dir := os.Getenv("XDG_RUNTIME_DIR")
	if dir == "" {
		dir = os.TempDir()
	}
	return filepath.Join(dir, fmt.Sprintf("wlselector-hud-%d.sock", os.Getuid()))
}

// hudPidFile apunta el selector preparado (para el lanzador del AppImage, que le avisa con una señal).
func hudPidFile() string { return strings.TrimSuffix(hudSocket(), ".sock") + ".pid" }

// hudResident dice si el selector se queda preparado al cerrarse. De serie sí; Ajustes → Selector rápido lo apaga
// (setHudResident) y WLSELECTOR_HUD_RESIDENT=0 lo apaga para esa vez.
func hudResident() bool {
	if v, ok := os.LookupEnv("WLSELECTOR_HUD_RESIDENT"); ok {
		return v != "0" && v != ""
	}
	return strings.TrimSpace(sys.ReadText(hudResidentFile())) != "off"
}

func hudResidentFile() string { return filepath.Join(sys.ConfigDir(), "selector-preparado") }

// setHudResident guarda si el selector se queda preparado. Al apagarlo se cierra el que está oculto esperando.
func setHudResident(on bool) {
	if on {
		os.Remove(hudResidentFile())
		return
	}
	os.MkdirAll(filepath.Dir(hudResidentFile()), 0o755)
	os.WriteFile(hudResidentFile(), []byte("off\n"), 0o644)
	closeHiddenHud()
}

// closeHiddenHud cierra el selector que está preparado esperando (solo si de verdad es el selector: el apunte puede ser
// de un proceso que ya terminó).
func closeHiddenHud() {
	if pid, err := strconv.Atoi(strings.TrimSpace(sys.ReadText(hudPidFile()))); err == nil && pid != os.Getpid() {
		if cmd, _ := os.ReadFile(fmt.Sprintf("/proc/%d/cmdline", pid)); strings.Contains(strings.ReplaceAll(string(cmd), "\x00", " "), "wlselector-gui --hud") {
			syscall.Kill(pid, syscall.SIGTERM)
		}
	}
}

// takeTurn coge el candado con el que las pulsaciones muy seguidas deciden de una en una (si no, dos procesos que arrancan a
// la vez podían no verse). Devuelve la función que lo suelta.
func takeTurn() func() {
	f, err := os.OpenFile(hudSocket()+".lock", os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		return func() {}
	}
	syscall.Flock(int(f.Fd()), syscall.LOCK_EX)
	return func() { f.Close() }
}

// openSession devuelve nil si había un selector abierto (y le ha pasado la pulsación) o si este proceso no tiene nada
// que hacer: «--oculto» (al iniciar sesión) solo deja preparado el selector si está activado y aún no hay otro.
func openSession() *session {
	path := hudSocket()
	images := slices.Contains(os.Args, "--imagenes")
	hidden := slices.Contains(os.Args, "--oculto")
	if hidden && !hudResident() {
		return nil
	}
	defer takeTurn()()
	if c, err := net.DialTimeout("unix", path, 200*time.Millisecond); err == nil {
		switch {
		case hidden:
			c.Write([]byte(notAPress)) // ya está: no es una pulsación
		case images:
			c.Write([]byte("imagenes"))
		}
		c.Close()
		return nil
	}
	os.Remove(path) // resto de un selector que no pudo limpiar
	s := &session{post: qml.Post, presses: make(chan bool, 8), resident: hudResident()}
	l, err := net.Listen("unix", path)
	if err != nil {
		if hidden {
			return nil // oculto y sin socket, nadie podría mostrarlo
		}
		return s // sin instancia única, pero se abre
	}
	s.l = l
	s.shown.Store(!hidden) // la primera vez se abre solo (salvo al iniciar sesión)
	go s.accept()
	go s.serve()
	if s.resident {
		sig := make(chan os.Signal, 4)
		signal.Notify(sig, syscall.SIGUSR1)
		go func() {
			for range sig {
				s.presses <- false
			}
		}()
		os.WriteFile(hudPidFile(), []byte(strconv.Itoa(os.Getpid())), 0o600)
	}
	return s
}

// accept recibe las pulsaciones que llegan por el socket.
func (s *session) accept() {
	for {
		c, err := s.l.Accept()
		if err != nil {
			return
		}
		c.SetReadDeadline(time.Now().Add(50 * time.Millisecond))
		buf := make([]byte, 16)
		n, _ := c.Read(buf)
		c.Close()
		if string(buf[:n]) == notAPress {
			continue
		}
		s.presses <- strings.Contains(string(buf[:n]), "imagenes")
	}
}

// serve cuenta las pulsaciones. Las que llegan muy juntas se cuentan todas antes de decidir (se espera 80 ms por si llega
// otra): un número impar cierra y uno par deja el selector como está. Preparado y oculto, una pulsación lo muestra.
func (s *session) serve() {
	for images := range s.presses {
		if s.resident && !s.shown.Load() {
			s.shown.Store(true)
			s.post(func() {
				if s.onShow != nil {
					s.onShow(images)
				}
			})
			continue
		}
		s.run(func() func() { return s.onPress })
		if s.settle() {
			s.run(func() func() { return s.onToggle })
		} else {
			s.run(func() func() { return s.onStay })
		}
	}
}

// run ejecuta uno de los avisos, si ya está puesto (se ponen desde el hilo principal).
func (s *session) run(f func() func()) {
	s.post(func() {
		if f := f(); f != nil {
			f()
		}
	})
}

// settle decide tras la primera pulsación de un grupo. Si toca cerrar, deja de atender el atajo en ese mismo momento.
func (s *session) settle() (closing bool) {
	n := 1
	count := func(quiet time.Duration) {
		for {
			select {
			case <-s.presses:
				n++
			case <-time.After(quiet):
				return
			}
		}
	}
	count(80 * time.Millisecond)
	// Con el candado nadie más puede estar llamando: se cuentan las últimas y la siguiente pulsación ya abre otro.
	defer takeTurn()()
	count(5 * time.Millisecond)
	if n%2 == 1 {
		s.hidden()
		return true
	}
	return false
}

// stays dice si la ventana se oculta al cerrarse en vez de terminar: preparado y con el socket (sin él, nadie podría
// volver a mostrarla).
func (s *session) stays() bool { return s.resident && s.l != nil }

// hidden: la ventana se va (atajo, Esc o fondo aplicado). Preparado, la siguiente pulsación la vuelve a mostrar; si no,
// deja de atender el atajo: mientras se cierra (animación de 0,15 s), la siguiente pulsación abre otro selector.
func (s *session) hidden() {
	if s.stays() {
		s.shown.Store(false)
		return
	}
	s.close()
}

// close deja de atender el atajo (también borra su socket) y el apunte del selector preparado.
func (s *session) close() {
	if s.l != nil {
		s.l.Close()
	}
	if s.resident {
		if b, _ := os.ReadFile(hudPidFile()); strings.TrimSpace(string(b)) == strconv.Itoa(os.Getpid()) {
			os.Remove(hudPidFile())
		}
	}
}
