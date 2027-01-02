// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"bytes"
	"errors"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
)

// En vivo (Plasma), la lectura sin esperar entrega en cada fotograma exactamente el anterior, y el primero tal cual.
func TestLiveAsyncRead(t *testing.T) {
	s := fakeScene(t, lluvia, `{}`)
	defer s.Close()
	l, err := s.NewLive(96, 54, 30)
	if err != nil {
		t.Skip("sin OpenGL:", err)
	}
	defer l.Close()
	if gl.MapBufferRange == nil {
		t.Skip("el controlador no tiene glMapBufferRange")
	}
	n := 96 * 54 * 4
	var exact [][]byte
	for i := range 6 {
		got, now := make([]byte, n), make([]byte, n)
		l.Draw(2+float64(i)*0.4, got)
		l.r.frame.readAs(now, glBGRA) // lo que se acaba de dibujar, leído esperando
		exact = append(exact, now)
		if want := exact[max(0, i-1)]; !bytes.Equal(got, want) {
			t.Fatalf("fotograma %d: no es el anterior", i)
		}
	}
	if l.pbo[0] == 0 || l.sync {
		t.Fatal("no usó los búferes alternos")
	}
	if bytes.Equal(exact[0], exact[5]) {
		t.Fatal("la escena de prueba debería moverse")
	}
}

// after da true a partir de la llamada n+1.
func after(n int) func() bool {
	calls := 0
	return func() bool { calls++; return calls > n }
}

// Al volver a arrancar (el programa se actualizó), RunLive para y la memoria compartida sigue en su sitio para el
// proceso nuevo: el fondo de Plasma la tiene abierta.
func TestRunLiveRestart(t *testing.T) {
	s := fakeScene(t, lluvia, `{}`)
	defer s.Close()
	if l, err := s.NewLive(8, 8, 30); err != nil {
		t.Skip("sin OpenGL:", err)
	} else {
		l.Close()
	}
	path := filepath.Join(t.TempDir(), "escena.shm")
	shm, err := CreateShm(path, 64, 36)
	if err != nil {
		t.Fatal(err)
	}
	s.Restart = after(3)
	if err := s.RunLive(shm, 30, make(chan struct{})); !errors.Is(err, ErrRestart) {
		t.Fatal(err)
	}
	shm.Detach()
	if _, err := os.Stat(path); err != nil {
		t.Fatal("la memoria compartida tiene que seguir:", err)
	}
	again, err := CreateShm(path, 64, 36) // el proceso nuevo la abre: sigue contando fotogramas
	if err != nil {
		t.Fatal(err)
	}
	if seq := *again.u64(offSeq); seq != 3 {
		t.Fatal("fotogramas publicados antes de volver a arrancar:", seq)
	}
	again.Close()
	if _, err := os.Stat(path); err == nil {
		t.Fatal("Close sí la borra")
	}
}

// Al volver a arrancar, la tubería pasa abierta al proceso nuevo, que sigue escribiendo fotogramas sin volver a poner
// la cabecera: mpv ve un solo vídeo, sin cortes.
func TestRunFifoHandsOver(t *testing.T) {
	s := fakeScene(t, lluvia, `{}`)
	defer s.Close()
	if l, err := s.NewLive(8, 8, 30); err != nil {
		t.Skip("sin OpenGL:", err)
	} else {
		l.Close()
	}
	const w, h = 64, 36
	path := filepath.Join(t.TempDir(), "escena.y4m")
	if err := syscall.Mkfifo(path, 0o600); err != nil {
		t.Fatal(err)
	}
	got := make(chan []byte, 1)
	go func() {
		f, err := os.Open(path)
		if err != nil {
			got <- nil
			return
		}
		defer f.Close()
		b, _ := io.ReadAll(f)
		got <- b
	}()
	s.Restart = after(4)
	if err := s.RunFifo(path, w, h, 30, 0, nil, nil, nil); !errors.Is(err, ErrRestart) || s.Kept == nil {
		t.Fatal("primera vez:", err, s.Kept)
	}
	s.Handed, s.Kept = s.Kept, nil
	s.Restart = after(3)
	if err := s.RunFifo(path, w, h, 30, 0, nil, nil, nil); !errors.Is(err, ErrRestart) || s.Kept == nil {
		t.Fatal("segunda vez:", err, s.Kept)
	}
	if s.Handed != nil {
		t.Fatal("la tubería heredada ya se usó")
	}
	s.Kept.Close()
	b := <-got
	header := []byte("YUV4MPEG2 W64 H36 F30:1 Ip A1:1 C420jpeg XYSCSS=420JPEG\n")
	if !bytes.HasPrefix(b, header) || bytes.Count(b, []byte("YUV4MPEG2")) != 1 {
		t.Fatal("tiene que haber una sola cabecera, al principio")
	}
	if frame := 6 + FifoFrameSize(w, h); len(b) != len(header)+7*frame || bytes.Count(b, []byte("FRAME\n")) < 7 {
		t.Fatalf("esperaba 7 fotogramas enteros (4 + 3): %d bytes", len(b))
	}
}
