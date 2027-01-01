// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"bufio"
	"bytes"
	"image"
	"image/color"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func TestPreviewOf(t *testing.T) {
	dir := t.TempDir()
	if p := PreviewOf(dir); p != "" {
		t.Fatalf("sin vista previa debería dar \"\", da %q", p)
	}
	os.WriteFile(filepath.Join(dir, "preview.jpg"), []byte("x"), 0o644)
	if p := PreviewOf(dir); filepath.Base(p) != "preview.jpg" {
		t.Fatalf("debería encontrar preview.jpg, da %q", p)
	}
	os.WriteFile(filepath.Join(dir, "otra.gif"), []byte("x"), 0o644)
	os.WriteFile(filepath.Join(dir, "project.json"), []byte("\ufeff{\"preview\": \"otra.gif\"}"), 0o644)
	if p := PreviewOf(dir); filepath.Base(p) != "otra.gif" {
		t.Fatalf("debería usar la de project.json, da %q", p)
	}
	os.WriteFile(filepath.Join(dir, "project.json"), []byte(`{"preview": "../fuera.jpg"}`), 0o644)
	if p := PreviewOf(dir); filepath.Base(p) != "preview.jpg" {
		t.Fatalf("no debería salir de la carpeta, da %q", p)
	}
}

func TestStillFrameColors(t *testing.T) {
	// Mitad izquierda blanca, derecha negra: en Y, 235 y 16; el color (U, V) neutro: 128.
	img := image.NewRGBA(image.Rect(0, 0, 40, 20))
	for y := range 20 {
		for x := range 40 {
			c := color.RGBA{255, 255, 255, 255}
			if x >= 20 {
				c = color.RGBA{0, 0, 0, 255}
			}
			img.Set(x, y, c)
		}
	}
	w, h := 80, 40
	f := StillFrame(img, w, h)
	if len(f) != FifoFrameSize(w, h) {
		t.Fatalf("tamaño %d, debería ser %d", len(f), FifoFrameSize(w, h))
	}
	if y := f[10*w+5]; y < 233 {
		t.Errorf("blanco: Y=%d, debería ser ~235", y)
	}
	if y := f[10*w+75]; y > 18 {
		t.Errorf("negro: Y=%d, debería ser ~16", y)
	}
	if u, v := f[w*h], f[w*h+(w/2)*(h/2)]; u < 126 || u > 130 || v < 126 || v > 130 {
		t.Errorf("gris: U=%d V=%d, deberían ser ~128", u, v)
	}
}

func TestRunStillFifo(t *testing.T) {
	dir := t.TempDir()
	img := image.NewRGBA(image.Rect(0, 0, 16, 9))
	var b bytes.Buffer
	png.Encode(&b, img)
	pic := filepath.Join(dir, "preview.png")
	os.WriteFile(pic, b.Bytes(), 0o644)
	fifo := filepath.Join(dir, "vivo.y4m")
	if err := syscall.Mkfifo(fifo, 0o600); err != nil {
		t.Skip("sin tuberías:", err)
	}
	stop := make(chan struct{})
	done := make(chan error, 1)
	go func() { done <- RunStillFifo(fifo, pic, 64, 36, 5*time.Second, stop) }()

	f, err := os.Open(fifo)
	if err != nil {
		t.Fatal(err)
	}
	r := bufio.NewReader(f)
	header, err := r.ReadString('\n')
	if err != nil || header != "YUV4MPEG2 W64 H36 F1:1 Ip A1:1 C420jpeg XYSCSS=420JPEG\n" {
		t.Fatalf("cabecera %q (%v)", header, err)
	}
	frame := make([]byte, len("FRAME\n")+FifoFrameSize(64, 36))
	if _, err := io.ReadFull(r, frame); err != nil || string(frame[:6]) != "FRAME\n" {
		t.Fatalf("fotograma: %v", err)
	}
	close(stop)
	f.Close()
	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("no se cerró al pedírselo")
	}
}
