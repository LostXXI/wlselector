// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package gnome

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/LostXXI/wlselector/internal/backend"
	"github.com/LostXXI/wlselector/internal/pause"
	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/xvideo"
	"github.com/LostXXI/wlselector/internal/xwin"
)

// Watcher es el subcomando interno del vigilante de los vídeos.
const Watcher = "_gnome-video"

func defaultConf() xvideo.Conf { return xvideo.UserConf("gnome.conf") }

func LoadSettings() pause.Settings        { return defaultConf().Settings() }
func SaveSettings(s pause.Settings) error { return defaultConf().SaveSettings(s) }

// host es GNOME, Cinnamon o Budgie (en X11) para el reproductor de vídeos de X11.
func host() *xvideo.Host {
	wayland := waylandSession() || os.Getenv(viaXwayland) != ""
	above := func(own []string) {
		if xwin.Covered(numbers(own)) {
			xvideo.Raise(own)
		}
	}
	return &xvideo.Host{
		Watcher: Watcher,
		Conf:    defaultConf(),
		Window: func() []string {
			// En Wayland (por Xwayland): una ventana administrada de tipo «escritorio», que Mutter pone debajo de las
			// demás. Una sin administrar (-ov) quedaría encima de todo.
			if wayland {
				return []string{"-fdt"}
			}
			// Con escritorio (Nemo, budgie-desktop-view, la extensión de iconos de GNOME): encima de él y del mismo tipo,
			// así «Mostrar escritorio» no lo oculta. Sin él, el fondo lo dibuja el propio Mutter/Muffin: una ventana que
			// el gestor no ve, debajo de todas.
			if xwin.DesktopDrawn() {
				return []string{"-fdt"}
			}
			return []string{"-b", "-ov"}
		},
		KeepAbove: above,
		Restacked: above,
		Render: func(mons []backend.Monitor) {
			b := New("")
			b.render(b.assignments(mons), mons)
		},
	}
}

func numbers(ids []string) (out []uint32) {
	for _, id := range ids {
		if n, err := strconv.ParseUint(id, 0, 32); err == nil {
			out = append(out, uint32(n))
		}
	}
	return
}

// viaXwayland marca, en el vigilante, que la sesión es Wayland aunque ya no tenga WAYLAND_DISPLAY.
const viaXwayland = "WLSELECTOR_XWAYLAND"

// RunWatcher es `wlselector _gnome-video`. En Wayland, el vigilante y lo que arranca (xwinwrap, mpv, las escenas) van
// sin WAYLAND_DISPLAY: mpv usaría Wayland y abriría una ventana normal en vez de dibujar en la de xwinwrap.
func RunWatcher() error {
	if waylandSession() {
		os.Setenv(viaXwayland, "1")
		os.Unsetenv("WAYLAND_DISPLAY")
	}
	return host().Run("")
}

// TogglePeek alterna «mostrar escritorio».
func TogglePeek() (bool, error) { return host().TogglePeek() }

// ── Autostart XDG ───────────────────────────────────────────────────────────

const videoAutostart = "wlselector-gnome-video.desktop"

func autostartFile() string { return filepath.Join(sys.ConfigHome(), "autostart", videoAutostart) }

// setAutostart arranca los vídeos al iniciar sesión (se leen de gnome.conf), solo en estos escritorios.
func setAutostart(exe string) error {
	file := autostartFile()
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	quoted := `"` + strings.NewReplacer(`\`, `\\`, `"`, `\"`).Replace(exe) + `"`
	return os.WriteFile(file, []byte("[Desktop Entry]\nType=Application\nName=WLSelector (fondo de vídeo)\nExec="+quoted+
		" "+Watcher+"\nOnlyShowIn=GNOME;X-Cinnamon;Budgie;\nNoDisplay=true\nX-GNOME-Autostart-Delay=3\n"), 0o644)
}

func removeAutostart() error {
	if err := os.Remove(autostartFile()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}
