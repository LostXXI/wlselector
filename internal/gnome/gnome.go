// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package gnome pone los fondos en GNOME, Cinnamon y Budgie, que dibujan el fondo ellos mismos y lo leen de gsettings.
//
//   - Imágenes: `picture-uri` (y `picture-uri-dark` en GNOME 42 o posterior, para que no cambie con el modo oscuro) de
//     `org.gnome.desktop.background`; en Cinnamon, de `org.cinnamon.desktop.background`. El escritorio la cambia al
//     momento.
//   - Varias pantallas: como en MATE, solo admiten UNA imagen; se compone una del tamaño de todo el escritorio, cada
//     fondo recortado a su pantalla, y se muestra con `picture-options = spanned`.
//   - Vídeos y escenas: los de internal/xvideo (xwinwrap + mpv). En una sesión X11, encima del escritorio de Nemo o de
//     Budgie si lo hay y, si no, debajo de todas las ventanas. En Wayland, GNOME no deja a los programas poner capas de
//     fondo, pero sí respeta las ventanas de X11 (por Xwayland) de tipo «escritorio»: las pone debajo de todas, en
//     todas las áreas de trabajo, fuera de la vista general y de Alt+Tab. Ahí el vídeo va en una de esas. Lo que no se
//     puede desde X11 es saber qué ventanas de Wayland hay: en Wayland no se pausa con ventanas encima.
package gnome

import (
	"errors"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"strings"

	"github.com/LostXXI/wlselector/internal/backend"
	"github.com/LostXXI/wlselector/internal/gvar"
	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/xvideo"
)

// Backend es GNOME, Cinnamon o Budgie.
type Backend struct {
	run     sys.Runner
	kind    string // "gnome", "cinnamon" o "budgie"
	x11     bool   // hay X11 (la sesión o, en Wayland, Xwayland): se pueden poner vídeos
	wayland bool   // sesión Wayland (los vídeos van por Xwayland)
	conf    xvideo.Conf
}

// Kind es el escritorio de la sesión ("gnome", "cinnamon" o "budgie"), o "" si no es ninguno de ellos. (Ubuntu dice
// «ubuntu:GNOME»; Budgie, «Budgie:GNOME».)
func Kind() string {
	switch {
	case sys.CurrentDesktopIs("X-Cinnamon") || sys.CurrentDesktopIs("Cinnamon"):
		return "cinnamon"
	case sys.CurrentDesktopIs("Budgie"):
		return "budgie"
	case sys.CurrentDesktopIs("GNOME"):
		return "gnome"
	}
	return ""
}

func IsCurrentDesktop() bool { return Kind() != "" }

// New es el escritorio actual, o ese si kind no es "".
func New(kind string) *Backend {
	if kind == "" {
		kind = Kind()
	}
	if kind == "" {
		kind = "gnome"
	}
	return &Backend{sys.Exec, kind, os.Getenv("DISPLAY") != "", waylandSession(), defaultConf()}
}

func waylandSession() bool { return os.Getenv("WAYLAND_DISPLAY") != "" }

func (b *Backend) Name() string { return b.kind }

func (b *Backend) schema() string {
	if b.kind == "cinnamon" {
		return "org.cinnamon.desktop.background"
	}
	return "org.gnome.desktop.background"
}

// title es el nombre del escritorio para los mensajes.
func (b *Backend) title() string {
	return map[string]string{"gnome": "GNOME", "cinnamon": "Cinnamon", "budgie": "Budgie"}[b.kind]
}

// VideoAvailable dice si se pueden poner vídeos: con X11 (o Xwayland), mpv y xwinwrap.
func (b *Backend) VideoAvailable() bool { return b.x11 && sys.Has("mpv") && sys.Has("xwinwrap") }

// LiveScenes: las escenas se ven en vivo con el mismo mpv que los vídeos (ver internal/livefeed).
func (b *Backend) LiveScenes() bool { return b.VideoAvailable() }

func (b *Backend) Capabilities() backend.Capabilities {
	v := b.VideoAvailable()
	// En Wayland no se ven las ventanas de Wayland desde X11: no se puede pausar con ventanas encima.
	return backend.Capabilities{Static: true, Video: v, PerMonitor: true, PauseVideo: v && !b.wayland}
}

// Monitors son las pantallas (xrandr; en Wayland, el de Xwayland). Sin xrandr, una sola llamada «default».
func (b *Backend) Monitors() []backend.Monitor {
	out, _, _ := b.run("xrandr", "--listmonitors")
	return xvideo.Screens(out)
}

func (b *Backend) gsettings(args ...string) (string, error) {
	stdout, stderr, err := b.run("gsettings", args...)
	if errors.Is(err, exec.ErrNotFound) {
		return "", backend.ErrUnavailable("no se encontró `gsettings` (paquete glib)")
	}
	if sys.ExitedWithError(err) {
		detail := strings.TrimSpace(stderr)
		if detail == "" {
			detail = "sin salida (¿hay sesión de " + b.title() + "?)"
		}
		return "", backend.ErrCommand("gsettings "+strings.Join(args, " "), detail)
	}
	if err != nil {
		return "", fmt.Errorf("error de E/S: %w", err)
	}
	return strings.TrimSpace(stdout), nil
}

func (b *Backend) set(key, value string) error {
	_, err := b.gsettings("set", b.schema(), key, value)
	return err
}

// hasKey dice si el esquema tiene esa clave (`picture-uri-dark` solo existe desde GNOME 42).
func (b *Backend) hasKey(key string) bool {
	_, err := b.gsettings("range", b.schema(), key)
	return err == nil
}

// uriKeys son las claves que llevan la imagen.
func (b *Backend) uriKeys() []string {
	if b.kind != "cinnamon" && b.hasKey("picture-uri-dark") {
		return []string{"picture-uri", "picture-uri-dark"}
	}
	return []string{"picture-uri"}
}

// fileURI es la ruta como URI file:// (con los caracteres raros escapados).
func fileURI(path string) string { return (&url.URL{Scheme: "file", Path: path}).String() }

// uriPath es la inversa: la ruta de un URI file://, o "" si no lo es.
func uriPath(uri string) string {
	u, err := url.Parse(uri)
	if err != nil || u.Scheme != "file" {
		return ""
	}
	return u.Path
}

// shown es la imagen que muestra el escritorio ahora, o "".
func (b *Backend) shown() string {
	raw, err := b.gsettings("get", b.schema(), "picture-uri")
	if err != nil {
		return ""
	}
	return uriPath(gvar.Parse(raw))
}

// assignments es el fondo de cada pantalla. Las que aún no tienen toman el que muestra el escritorio (si no lo puso
// WLSelector: sus fotogramas y composiciones no son «el fondo»).
func (b *Backend) assignments(mons []backend.Monitor) xvideo.Assignments {
	a := b.conf.Assignments()
	if a.Missing(mons) {
		now := b.shown()
		if strings.HasPrefix(now, sys.CacheDir()+"/") {
			now = ""
		}
		a.Fill(mons, now)
	}
	return a
}

// render pone la imagen que debe mostrar el escritorio: el fondo, o una compuesta con varias pantallas.
func (b *Backend) render(a xvideo.Assignments, mons []backend.Monitor) error {
	stills := xvideo.Stills(a, mons)
	if len(stills) == 0 {
		return nil
	}
	options, _ := b.gsettings("get", b.schema(), "picture-options")
	options = strings.Trim(options, "'")
	file := stills[0].Path
	if len(mons) == 1 {
		// Un solo fondo: el modo de antes (se deshace el «spanned» que puso WLSelector).
		if options == "spanned" || options == "none" {
			back, _ := b.conf.Get("options_before")
			if back == "" || back == "spanned" || back == "none" {
				back = "zoom"
			}
			if err := b.set("picture-options", gvar.String(back)); err != nil {
				return err
			}
		}
	} else {
		if file = xvideo.Compose(stills, mons); file == "" {
			return backend.ErrCommand("ffmpeg (componer el fondo de varias pantallas)", "no se pudo crear la imagen; ¿está instalado ffmpeg?")
		}
		if options != "spanned" {
			if err := b.conf.Set("options_before", options); err != nil {
				return err
			}
			if err := b.set("picture-options", "'spanned'"); err != nil {
				return err
			}
		}
	}
	for _, k := range b.uriKeys() {
		if err := b.set(k, gvar.String(fileURI(file))); err != nil {
			return err
		}
	}
	return nil
}

func (b *Backend) Apply(w *backend.Wallpaper, monitor string) error {
	if (w.Kind == backend.Video || w.Kind == backend.Scene) && !b.VideoAvailable() {
		if !b.x11 {
			return backend.ErrUnsupported("en %s con Wayland los vídeos y las escenas van por Xwayland, y esta sesión no lo "+
				"tiene (falta la variable DISPLAY). Las imágenes sí funcionan", b.title())
		}
		return backend.ErrUnsupported("para fondos de vídeo en %s instala `mpv` y `xwinwrap` (%s)", b.title(), sys.InstallHint("mpv", "xwinwrap"))
	}
	if !sys.IsFile(w.Path) {
		return backend.ErrNotFound(w.Path)
	}
	mons := b.Monitors()
	targets, err := backend.Targets(monitor, mons)
	if err != nil {
		return err
	}
	a := b.assignments(mons)
	for _, t := range targets {
		a[t] = w.Path
	}
	// Primero la imagen (un fotograma donde vaya vídeo), luego el estado, que hace que el vigilante cree, cambie o
	// cierre los reproductores.
	if err := b.render(a, mons); err != nil {
		return err
	}
	if err := b.conf.SaveAssignments(a); err != nil {
		return err
	}
	if !b.VideoAvailable() {
		return nil
	}
	if a.HasVideo(mons) {
		exe, err := sys.Self()
		if err != nil {
			return err
		}
		if err := host().Start(exe); err != nil {
			return err
		}
		if !sys.Trial() { // modo prueba de la portable: solo esta sesión
			return setAutostart(exe)
		}
		return nil
	}
	host().Stop()
	return removeAutostart()
}

func (b *Backend) Current(monitor string) (*backend.Wallpaper, error) {
	mons := b.Monitors()
	if monitor == "" {
		monitor = backend.PrimaryName(mons)
	}
	if p := b.assignments(mons)[monitor]; p != "" {
		return backend.FromPath(p), nil
	}
	raw, err := b.gsettings("get", b.schema(), "picture-uri")
	if err != nil {
		return nil, err
	}
	return backend.FromPath(uriPath(gvar.Parse(raw))), nil
}
