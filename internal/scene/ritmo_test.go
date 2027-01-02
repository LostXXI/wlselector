// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"testing"
	"time"
)

// Mientras el ratón se mueve sobre el escritorio, la escena que lo sigue va a 60; quieto, sobre una ventana o si la
// escena no lo sigue, al ritmo elegido.
func TestPacer(t *testing.T) {
	now := time.Now()
	yes := func() bool { return true }
	no := func() bool { return false }
	slow, fast := time.Second/30, time.Second/60
	pc := newPacer(30)
	at := func(x float64, free bool) Pointer { return Pointer{X: x, Y: 0.5, In: true, Free: free} }
	if d := pc.next(at(0.1, true), yes, now); d != slow {
		t.Fatalf("primer fotograma: %v", d)
	}
	if d := pc.next(at(0.2, true), yes, now.Add(slow)); d != fast {
		t.Fatalf("moviéndose: %v, quiero %v", d, fast)
	}
	if d := pc.next(at(0.2, true), yes, now.Add(slow+500*time.Millisecond)); d != fast {
		t.Fatalf("medio segundo después: %v, quiero %v", d, fast)
	}
	if d := pc.next(at(0.2, true), yes, now.Add(slow+fastFor+time.Millisecond)); d != slow {
		t.Fatalf("quieto más de %v: %v, quiero %v", fastFor, d, slow)
	}
	later := now.Add(10 * time.Second)
	if d := pc.next(at(0.5, false), yes, later); d != slow {
		t.Fatalf("sobre una ventana: %v", d)
	}
	other := newPacer(30)
	other.next(at(0.1, true), no, now)
	if d := other.next(at(0.9, true), no, now.Add(slow)); d != slow {
		t.Fatalf("escena que no sigue al ratón: %v", d)
	}
	if d := newPacer(60).next(at(0.3, true), yes, now); d != fast {
		t.Fatalf("a 60: %v", d)
	}
	hi := newPacer(144)
	hi.next(at(0.1, true), yes, now)
	if d := hi.next(at(0.2, true), yes, now); d != time.Second/144 {
		t.Fatalf("a 144 no baja al moverse: %v", d)
	}
}

// Hold para la escena, pero nunca antes del primer fotograma.
func TestHeld(t *testing.T) {
	var s Scene
	if s.held(5) {
		t.Fatal("sin Hold se paró")
	}
	s.Hold = func() bool { return true }
	if s.held(0) {
		t.Fatal("se paró antes del primer fotograma")
	}
	if !s.held(1) {
		t.Fatal("no se paró")
	}
}

// El límite de gráfica baja los fotogramas por segundo hasta caber (de golpe), nunca de 10, y vuelve a subir poco a
// poco si le sobra; sin límite o sin poder medir, nada.
func TestGPUBudget(t *testing.T) {
	var used uint64
	read := func() (uint64, bool) { return used, true }
	if newBudget(0, 30, read) != nil || newBudget(0.35, 30, func() (uint64, bool) { return 0, false }) != nil {
		t.Fatal("sin límite, o si el controlador no lo cuenta, no hay límite")
	}
	b := newBudget(0.35, 30, read)
	now := time.Now()
	run := func(perFrame time.Duration, fps int) (int, bool) { // una medición entera a ese ritmo
		b.restart(now)
		for {
			now = now.Add(time.Second / time.Duration(fps))
			used += uint64(perFrame)
			n, changed := b.drawn(now)
			if now.Sub(b.since) == 0 { // acaba de decidir
				return n, changed
			}
		}
	}
	if _, changed := run(5*time.Millisecond, 30); changed || b.limited() {
		t.Fatal("5 ms por fotograma caben a 30")
	}
	if fps, _ := run(20*time.Millisecond, 30); fps != 17 || !b.limited() {
		t.Fatalf("20 ms por fotograma con un 35 %%: 17 fps, no %d", fps)
	}
	if fps, _ := run(100*time.Millisecond, 17); fps != 10 {
		t.Fatalf("nunca menos de 10: %d", fps)
	}
	if fps, _ := run(5*time.Millisecond, 10); fps != 15 {
		t.Fatalf("sube de 5 en 5: %d", fps)
	}
	run(5*time.Millisecond, 15)
	run(5*time.Millisecond, 20)
	if fps, _ := run(5*time.Millisecond, 25); fps != 30 || b.limited() {
		t.Fatalf("vuelve a lo elegido: %d", fps)
	}
	b.restart(now.Add(time.Hour)) // tras una pausa empieza a medir de nuevo
	if fps, changed := b.drawn(now.Add(time.Hour + time.Second)); changed || fps != 30 {
		t.Fatal("lo de la pausa no cuenta")
	}

	pc := newPacer(30)
	pc.setFPS(17, true)
	if pc.frame != time.Second/17 || pc.fast != pc.frame {
		t.Fatal("limitada por la gráfica, el ratón no la sube a 60")
	}
	pc.setFPS(30, false)
	if pc.fast != time.Second/60 {
		t.Fatal("sin límite, el ratón la sube a 60")
	}
}
