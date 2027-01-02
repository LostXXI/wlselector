// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package wayfire

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/LostXXI/wlselector/internal/jsonv"
)

// fakeWayfire contesta como el canal de control de Wayfire 0.11 (respuestas copiadas de uno de verdad) con el ratón
// en *cursor.
func fakeWayfire(t *testing.T, cursor *[2]float64, mu *sync.Mutex) string {
	t.Helper()
	sock := filepath.Join(t.TempDir(), "wayfire-wayland-1-.socket")
	l, err := net.Listen("unix", sock)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { l.Close() })
	go func() {
		for {
			conn, err := l.Accept()
			if err != nil {
				return
			}
			go func() {
				defer conn.Close()
				for {
					var size [4]byte
					if _, err := io.ReadFull(conn, size[:]); err != nil {
						return
					}
					body := make([]byte, binary.LittleEndian.Uint32(size[:]))
					if _, err := io.ReadFull(conn, body); err != nil {
						return
					}
					var req struct{ Method string }
					json.Unmarshal(body, &req)
					var resp any
					switch req.Method {
					case "window-rules/list-outputs":
						resp = []any{map[string]any{"name": "eDP-1", "geometry": map[string]any{"x": 0.0, "y": 0.0, "width": 1920.0, "height": 1080.0}},
							map[string]any{"name": "HDMI-A-1", "geometry": map[string]any{"x": 1920.0, "y": 0.0, "width": 1280.0, "height": 1024.0}}}
					case "window-rules/get_cursor_position":
						mu.Lock()
						resp = map[string]any{"result": "ok", "pos": map[string]any{"x": cursor[0], "y": cursor[1]}}
						mu.Unlock()
					case "window-rules/list-views":
						view := func(app, layer, out string, mapped, minimized bool, x, y, w, h float64) map[string]any {
							return map[string]any{"app-id": app, "layer": layer, "output-name": out, "mapped": mapped, "minimized": minimized,
								"geometry": map[string]any{"x": x, "y": y, "width": w, "height": h}}
						}
						resp = []any{
							view("waybar", "top", "eDP-1", true, false, 0, 1050, 1920, 30),
							view("qterminal", "workspace", "eDP-1", true, false, 905, 450, 922, 578),
							view("vivaldi-stable", "workspace", "eDP-1", true, true, 0, 0, 1920, 1050), // minimizada
							view("dolphin", "workspace", "eDP-1", true, false, 2262, 186, 1125, 822),   // otro escritorio virtual
							view("Steam", "none", "eDP-1", false, false, 88, 56, 24, 56),               // sin mostrar
							view("mpvpaper", "background", "eDP-1", true, false, 0, 0, 1920, 1080),
							view("desktop", "background", "eDP-1", true, false, 0, 0, 1920, 1080),
						}
					default:
						resp = map[string]any{"error": "No such method found!"}
					}
					b, _ := json.Marshal(resp)
					conn.Write(binary.LittleEndian.AppendUint32(nil, uint32(len(b))))
					conn.Write(b)
				}
			}()
		}
	}()
	return sock
}

func TestPointer(t *testing.T) {
	var mu sync.Mutex
	cursor := [2]float64{0, 0}
	t.Setenv("WAYFIRE_SOCKET", fakeWayfire(t, &cursor, &mu))
	if _, err := WatchPointer("DP-9"); err == nil {
		t.Fatal("aceptó una pantalla que no existe")
	}
	p, err := watchPointer("eDP-1") // sin preguntar aparte: cada read es una pregunta
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, c := range []struct {
		x, y         float64
		in, free     bool
		wantX, wantY float64
	}{
		{480, 270, true, true, 0.25, 0.25},                    // escritorio (bajo la ventana minimizada)
		{1000, 500, true, false, 1000.0 / 1920, 500.0 / 1080}, // sobre el terminal
		{960, 1060, true, false, 0.5, 1060.0 / 1080},          // sobre la barra
		{1500, 200, true, true, 1500.0 / 1920, 200.0 / 1080},  // la ventana de otro escritorio virtual no tapa
		{2500, 300, false, false, 0, 0},                       // en la otra pantalla
	} {
		mu.Lock()
		cursor = [2]float64{c.x, c.y}
		mu.Unlock()
		p.asked = p.asked.AddDate(-1, 0, 0) // que vuelva a mirar las ventanas
		if err := p.read(); err != nil {
			t.Fatal(err)
		}
		x, y, in, free := p.At()
		if in != c.in || free != c.free || in && (x != c.wantX || y != c.wantY) {
			t.Errorf("ratón en %v,%v: %v,%v in=%v free=%v", c.x, c.y, x, y, in, free)
		}
	}
	if p.Err() != nil {
		t.Fatal(p.Err())
	}
}

// Aparte, el ratón se sigue solo: At da dónde está sin preguntar.
func TestPointerFollows(t *testing.T) {
	var mu sync.Mutex
	cursor := [2]float64{480, 270}
	t.Setenv("WAYFIRE_SOCKET", fakeWayfire(t, &cursor, &mu))
	p, err := WatchPointer("eDP-1")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if x, y, _, _ := p.At(); x != 0.25 || y != 0.25 {
		t.Fatalf("al empezar: %v,%v", x, y)
	}
	mu.Lock()
	cursor = [2]float64{960, 540}
	mu.Unlock()
	deadline := time.Now().Add(2 * time.Second)
	for {
		if x, y, _, _ := p.At(); x == 0.5 && y == 0.5 {
			break
		}
		if time.Now().After(deadline) {
			t.Fatal("no siguió al ratón")
		}
		time.Sleep(5 * time.Millisecond)
	}
	p.Close()
	p.Close() // dos veces no pasa nada
}

func TestPointerOtherOutput(t *testing.T) {
	var mu sync.Mutex
	cursor := [2]float64{1920 + 640, 512}
	t.Setenv("WAYFIRE_SOCKET", fakeWayfire(t, &cursor, &mu))
	p, err := WatchPointer("HDMI-A-1")
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	if x, y, in, free := p.At(); !in || !free || x != 0.5 || y != 0.5 {
		t.Fatalf("%v,%v in=%v free=%v", x, y, in, free)
	}
}

func TestNoSocket(t *testing.T) {
	t.Setenv("WAYFIRE_SOCKET", "")
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	t.Setenv("WAYLAND_DISPLAY", "wayland-1")
	if _, err := WatchPointer("eDP-1"); err == nil {
		t.Fatal("sin Wayfire no debería seguir el ratón")
	}
}

// Se pregunta más a menudo mientras el ratón se mueve, y casi nada si nadie lo pide.
func TestPointerEvery(t *testing.T) {
	now := time.Now()
	p := &Pointer{}
	if d := p.every(now); d != pointerIdle {
		t.Fatalf("sin que nadie lo pida: %v", d)
	}
	p.wanted = now
	if d := p.every(now); d != pointerSlow {
		t.Fatalf("quieto: %v", d)
	}
	p.moved = now
	if d := p.every(now.Add(100 * time.Millisecond)); d != pointerFast {
		t.Fatalf("moviéndose: %v", d)
	}
}

// TestWindows: lo que Wayfire da en list-views (sacado de una sesión real, con la cuadrícula de escritorios virtuales
// de 3×3 y el segundo a la vista). Solo se ven las ventanas del escritorio a la vista y no minimizadas.
func TestWindows(t *testing.T) {
	outputs, _ := jsonv.Parse([]byte(`[{"name":"WL-1","geometry":{"x":0,"y":0,"width":1920,"height":1080},
		"wset-index":1,"workspace":{"x":1,"y":0,"grid_width":3,"grid_height":3}}]`))
	view := func(title string, x, y float64, extra string) string {
		return `{"title":"` + title + `","type":"toplevel","mapped":true,"output-name":"WL-1","wset-index":1,
			"geometry":{"x":` + fmt.Sprint(x) + `,"y":` + fmt.Sprint(y) + `,"width":1920,"height":1080}` + extra + `}`
	}
	views, _ := jsonv.Parse([]byte(`[
		{"app-id":"mpvpaper","type":"background","mapped":true,"output-name":"WL-1","geometry":{"x":0,"y":0,"width":1920,"height":1080}},
		` + view("a la izquierda, a pantalla completa", -1920, 0, `,"fullscreen":true`) + `,
		` + view("abajo, maximizada", 0, 1080, `,"tiled-edges":15`) + `,
		` + view("a la vista, maximizada", 0, 0, `,"tiled-edges":15,"activated":true`) + `,
		` + view("a la vista, minimizada", 0, 0, `,"fullscreen":true,"minimized":true`) + `,
		` + view("de otro grupo de escritorios", 0, 0, `,"wset-index":2`) + `,
		` + view("asomando por la derecha", 1900, 0, `,"tiled-edges":5`) + `,
		` + view("sin abrir aún", 0, 0, `,"mapped":false`) + `]`))
	got := windows(outputs, views)
	want := []Window{
		{Name: "a la izquierda, a pantalla completa", Output: "WL-1", Big: true},
		{Name: "abajo, maximizada", Output: "WL-1", Big: true},
		{Name: "a la vista, maximizada", Output: "WL-1", Big: true, Active: true, Shown: true},
		{Name: "a la vista, minimizada", Output: "WL-1", Big: true},
		{Name: "de otro grupo de escritorios", Output: "WL-1"},
		{Name: "asomando por la derecha", Output: "WL-1", Shown: true},
	}
	if fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("ventanas:\n got  %v\n want %v", got, want)
	}
}
