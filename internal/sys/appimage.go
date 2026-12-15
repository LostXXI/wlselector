// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package sys

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// ── AppImage ────────────────────────────────────────────────────────────────
// Dentro de un AppImage, los programas viven en una carpeta temporal (/tmp/.mount_…) que desaparece al cerrarlo. Lo que
// dura más que este proceso (el arranque al iniciar sesión, los atajos, el fondo de escenas de KDE, los procesos de
// fondo) no puede apuntar ahí: apunta a un lanzador fijo, en la carpeta de datos, que abre el AppImage. Se reescribe en
// cada arranque, así que sigue funcionando aunque se mueva el AppImage (basta con abrirlo una vez desde el sitio nuevo).

// Lo que el AppImage deja abierto al programa (el descriptor 1023 de su carpeta y una tubería) lo mantiene montado
// mientras alguien lo tenga: los programas que se lanzan desde aquí no deben heredarlo, o cada orden dejaría su
// montaje vivo tanto como el fondo (mpvpaper, mpv, la escena…), que dura toda la sesión. Los de WLSelector que siguen
// en marcha usan su lanzador (Self), con su propio montaje.
func init() {
	if AppImage() == "" {
		return
	}
	fds, _ := os.ReadDir("/proc/self/fd")
	for _, f := range fds {
		if fd, err := strconv.Atoi(f.Name()); err == nil && fd > 2 {
			syscall.CloseOnExec(fd)
		}
	}
}

// AppImage es la ruta del archivo .AppImage si este programa se está ejecutando desde uno, o "".
func AppImage() string {
	img, dir := os.Getenv("APPIMAGE"), os.Getenv("APPDIR")
	if img == "" || dir == "" {
		return ""
	}
	exe, err := os.Executable()
	if err != nil || !strings.HasPrefix(exe, filepath.Clean(dir)+"/") {
		return "" // (variables heredadas de otro AppImage)
	}
	return img
}

// Self es el programa que hay que apuntar en lo que dura más que este proceso: el propio ejecutable o, dentro de un
// AppImage, su lanzador fijo.
func Self() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	img := AppImage()
	if img == "" {
		return exe, nil
	}
	return appImageLauncher(img, filepath.Base(exe))
}

// LauncherDir es la carpeta de los lanzadores del AppImage.
func LauncherDir() string { return filepath.Join(DataDir(), "appimage") }

// appImageLauncher escribe (si cambió) el lanzador de `name` (wlselector o wlselector-gui) que abre el AppImage `img`.
func appImageLauncher(img, name string) (string, error) {
	mode := "cli"
	if strings.HasSuffix(name, "-gui") {
		mode = "gui"
	}
	path := filepath.Join(LauncherDir(), name)
	script := launcherScript(img, mode)
	if old, err := os.ReadFile(path); err == nil && string(old) == script {
		return path, nil
	}
	if err := os.MkdirAll(LauncherDir(), 0o755); err != nil {
		return "", err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, []byte(script), 0o755); err != nil {
		return "", err
	}
	return path, os.Rename(tmp, path)
}

// launcherScript es el lanzador: un script de sh que abre el AppImage en el modo cli o gui (ver packaging/appimage/AppRun).
func launcherScript(img, mode string) string {
	return "#!/bin/sh\n# WLSelector (AppImage): lo reescribe WLSelector cada vez que se abre.\nexec " +
		shellQuote(img) + " " + mode + " \"$@\"\n"
}

// shellQuote pone s entre comillas simples para sh.
func shellQuote(s string) string { return "'" + strings.ReplaceAll(s, "'", `'\''`) + "'" }
