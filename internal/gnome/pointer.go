// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package gnome

import (
	"encoding/json"
	"errors"
	"os"
	"sync"
	"time"

	"github.com/godbus/dbus/v5"

	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/xwin"
)

// CinnamonWayland dice si esto corre en una sesión Wayland de Cinnamon (los vídeos y las escenas, por Xwayland). Ahí
// Xwayland solo sabe dónde está el ratón cuando pasa por encima de una ventana de X11, y los iconos del escritorio
// (Nemo) son una ventana de Wayland que tapa la del fondo: hay que preguntárselo a Cinnamon.
func CinnamonWayland() bool {
	return os.Getenv(viaXwayland) != "" && (sys.CurrentDesktopIs("X-Cinnamon") || sys.CurrentDesktopIs("Cinnamon"))
}

// pointerJS devuelve [x, y, botones, hay una ventana debajo]: el ratón en el escritorio de Cinnamon y si encima del
// fondo hay una ventana (no cuentan las de tipo escritorio: la de los iconos de Nemo ni la del propio fondo).
const pointerJS = `(function(){const [x,y,m]=global.get_pointer();const Meta=imports.gi.Meta;` +
	`const ws=global.workspace_manager.get_active_workspace();let over=0;` +
	`for(const a of global.get_window_actors()){const w=a.meta_window;` +
	`if(!w||w.minimized||!a.visible||!w.located_on_workspace(ws))continue;` +
	`if(w.get_window_type()===Meta.WindowType.DESKTOP)continue;const r=w.get_frame_rect();` +
	`if(x>=r.x&&y>=r.y&&x<r.x+r.width&&y<r.y+r.height){over=1;break;}}return [x,y,m,over];})()`

// button1 es el botón izquierdo en la máscara de Clutter (CLUTTER_BUTTON1_MASK).
const button1 = 1 << 8

// CinnamonPointer lee el ratón preguntándole a Cinnamon (org.Cinnamon.Eval) unas 60 veces por segundo (como el ritmo
// rápido de las escenas mientras se mueve), en segundo plano:
// State da siempre la última respuesta sin esperar.
type CinnamonPointer struct {
	conn *dbus.Conn
	stop chan struct{}
	done chan struct{}

	mu    sync.Mutex
	state xwin.PointerState
	ok    bool
	err   error
}

// WatchCinnamonPointer empieza a preguntar. Falla si Cinnamon no contesta (p. ej. si algún día quita Eval).
func WatchCinnamonPointer() (*CinnamonPointer, error) {
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return nil, err
	}
	p := &CinnamonPointer{conn: conn, stop: make(chan struct{}), done: make(chan struct{})}
	if err := p.ask(); err != nil {
		conn.Close()
		return nil, err
	}
	go func() {
		defer close(p.done)
		t := time.NewTicker(16 * time.Millisecond)
		defer t.Stop()
		for {
			select {
			case <-p.stop:
				return
			case <-t.C:
				if err := p.ask(); err != nil {
					return
				}
			}
		}
	}()
	return p, nil
}

func (p *CinnamonPointer) ask() error {
	var ok bool
	var out string
	err := p.conn.Object("org.Cinnamon", "/org/Cinnamon").Call("org.Cinnamon.Eval", 0, pointerJS).Store(&ok, &out)
	var v []int
	if err == nil && (!ok || json.Unmarshal([]byte(out), &v) != nil || len(v) != 4) {
		err = errors.New("Cinnamon no dice dónde está el ratón: " + out)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if err != nil {
		p.ok, p.err = false, err
		return err
	}
	p.state = xwin.PointerState{X: v[0], Y: v[1], Down: v[2]&button1 != 0, Desktop: v[3] == 0}
	p.ok = true
	return nil
}

// State es la última posición leída (ok = false si aún no hay o si Cinnamon dejó de contestar).
func (p *CinnamonPointer) State() (xwin.PointerState, bool) {
	if p == nil {
		return xwin.PointerState{}, false
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.state, p.ok
}

// Err es el error por el que dejó de preguntar, o nil.
func (p *CinnamonPointer) Err() error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.err
}

// Close deja de preguntar.
func (p *CinnamonPointer) Close() {
	if p == nil {
		return
	}
	close(p.stop)
	<-p.done
	p.conn.Close()
}
