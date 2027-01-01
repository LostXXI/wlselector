// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/LostXXI/wlselector/internal/steam"
)

// fakeLogin hace de SteamCMD para loginLoop: manda los pasos de steps y apunta lo que recibe.
type fakeLogin struct {
	mu        sync.Mutex
	events    chan steam.Event
	answers   []string
	cancelled bool
	done      bool
}

func (f *fakeLogin) answer(s string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.answers = append(f.answers, s)
	return nil
}
func (f *fakeLogin) cancel() { f.mu.Lock(); f.cancelled = true; f.mu.Unlock() }

func runLogin(t *testing.T, f *fakeLogin, read func(bool) (string, error)) error {
	t.Helper()
	res := make(chan error, 1)
	go func() { res <- loginLoop(f.events, f.answer, f.cancel, read, func() { f.done = true }) }()
	select {
	case err := <-res:
		return err
	case <-time.After(3 * time.Second):
		t.Fatal("loginLoop se quedó esperando")
		return nil
	}
}

// Aprobado en el móvil: tras la contraseña no se pide escribir nada más.
func TestLoginPhoneApproval(t *testing.T) {
	f := &fakeLogin{events: make(chan steam.Event)}
	reads := 0
	go func() {
		f.events <- steam.Event{Step: steam.NeedPassword}
		for {
			f.mu.Lock()
			n := len(f.answers)
			f.mu.Unlock()
			if n == 1 {
				break
			}
			time.Sleep(time.Millisecond)
		}
		f.events <- steam.Event{Step: steam.NeedPhoneOK}
		f.events <- steam.Event{Step: steam.LoggedInOK}
		close(f.events)
	}()
	err := runLogin(t, f, func(bool) (string, error) { reads++; return "contraseña", nil })
	if err != nil || !f.done || reads != 1 || len(f.answers) != 1 || f.cancelled {
		t.Fatal(err, f.done, reads, f.answers, f.cancelled)
	}
}

// Pide el código, pero se aprueba en el móvil mientras tanto: la sesión quedó iniciada y no se espera a que se escriba.
func TestLoginFinishesWhileTyping(t *testing.T) {
	f := &fakeLogin{events: make(chan steam.Event, 2)}
	f.events <- steam.Event{Step: steam.NeedAppCode}
	never := make(chan struct{})
	defer close(never)
	go func() {
		time.Sleep(20 * time.Millisecond)
		f.events <- steam.Event{Step: steam.LoggedInOK}
		close(f.events)
	}()
	err := runLogin(t, f, func(bool) (string, error) { <-never; return "", errors.New("cerrado") })
	if err != nil || !f.done || f.cancelled {
		t.Fatal(err, f.done, f.cancelled)
	}
}

// Sin terminal para escribir: se abandona y se dice por qué.
func TestLoginNoTerminal(t *testing.T) {
	f := &fakeLogin{events: make(chan steam.Event, 1)}
	f.events <- steam.Event{Step: steam.NeedPassword}
	want := errors.New("EOF")
	err := runLogin(t, f, func(bool) (string, error) { return "", want })
	if err != want || !f.cancelled || f.done {
		t.Fatal(err, f.cancelled, f.done)
	}
}
