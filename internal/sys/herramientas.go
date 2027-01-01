// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package sys

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
)

// ── Programas que trae el AppImage ──────────────────────────────────────────
// El AppImage lleva los programas que dibujan el fondo (mpv, mpvpaper, swaybg, xwinwrap…) y ffmpeg, para que funcione
// en las distribuciones que no los tienen (ver packaging/appimage/herramientas.sh). Son programas aparte, cada uno con
// su licencia (usr/herramientas/LICENCIAS). No se usan desde el AppImage montado: el fondo dura más que este proceso y
// el montaje desaparece al cerrarlo. Se copian una vez a una carpeta fija y van al FINAL del PATH: si el sistema tiene
// el suyo, se usa el del sistema.

// toolsStamp es el archivo con la marca del contenido (la escribe el empaquetado): una carpeta por contenido distinto.
const toolsStamp = "SELLO"

// ToolsDir es la carpeta de las copias de los programas del AppImage.
func ToolsDir() string { return filepath.Join(LauncherDir(), "herramientas") }

// AddBundledTools, dentro de un AppImage, copia sus programas (si no estaban ya) y añade su carpeta bin al final del
// PATH. Fuera de un AppImage no hace nada. Un fallo no impide arrancar: sin ellos se usan los del sistema.
func AddBundledTools() {
	if AppImage() == "" {
		return
	}
	bin, err := installTools(filepath.Join(os.Getenv("APPDIR"), "usr", "herramientas"), ToolsDir())
	if err != nil || bin == "" {
		return
	}
	path := os.Getenv("PATH")
	if slices.Contains(filepath.SplitList(path), bin) {
		return
	}
	if path != "" {
		bin = path + string(os.PathListSeparator) + bin
	}
	os.Setenv("PATH", bin)
}

// installTools deja una copia de src en base/<marca> y devuelve su carpeta bin ("" si src no trae programas). Las
// copias de otras marcas (versiones anteriores) se borran.
func installTools(src, base string) (string, error) {
	b, err := os.ReadFile(filepath.Join(src, toolsStamp))
	if err != nil {
		return "", nil // (un AppImage sin programas)
	}
	stamp := strings.TrimSpace(string(b))
	if stamp == "" || strings.ContainsAny(stamp, "/.") {
		return "", errors.New("marca de los programas del AppImage no válida")
	}
	dst := filepath.Join(base, stamp)
	if !IsFile(filepath.Join(dst, toolsStamp)) {
		if err := os.MkdirAll(base, 0o755); err != nil {
			return "", err
		}
		// Se copia aparte y se renombra: otro WLSelector que arranque a la vez no ve nunca una copia a medias.
		tmp := filepath.Join(base, "."+stamp+"-"+strconv.Itoa(os.Getpid()))
		os.RemoveAll(tmp)
		if err := copyTree(src, tmp); err != nil {
			os.RemoveAll(tmp)
			return "", err
		}
		if err := os.Rename(tmp, dst); err != nil {
			os.RemoveAll(tmp)
			if !IsFile(filepath.Join(dst, toolsStamp)) { // (si no, la dejó otro a la vez: vale esa)
				return "", err
			}
		}
	}
	// Las de versiones anteriores. Si alguno de sus programas sigue en marcha, no le pasa nada: Linux mantiene el
	// archivo abierto hasta que termina.
	if old, err := os.ReadDir(base); err == nil {
		for _, e := range old {
			if e.Name() != stamp && !strings.HasPrefix(e.Name(), ".") {
				os.RemoveAll(filepath.Join(base, e.Name()))
			}
		}
	}
	return filepath.Join(dst, "bin"), nil
}

// copyTree copia la carpeta src en dst (que no existe): archivos con sus permisos, carpetas y enlaces simbólicos.
func copyTree(src, dst string) error {
	return filepath.WalkDir(src, func(p string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(src, p)
		if err != nil {
			return err
		}
		to := filepath.Join(dst, rel)
		switch {
		case d.Type()&os.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, to)
		case d.IsDir():
			return os.MkdirAll(to, 0o755)
		case !d.Type().IsRegular():
			return nil
		}
		info, err := d.Info()
		if err != nil {
			return err
		}
		return copyFile(p, to, info.Mode().Perm())
	})
}

func copyFile(from, to string, mode os.FileMode) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, mode)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// SystemHas dice si el sistema tiene ese programa, sin contar los que trae el AppImage. Sirve para elegir entre dos
// programas que hacen lo mismo (awww o swaybg): los del AppImage completan lo que falta, no cambian la elección.
func SystemHas(cmd string) bool {
	tools := ToolsDir() + string(filepath.Separator)
	for _, d := range filepath.SplitList(os.Getenv("PATH")) {
		if !strings.HasPrefix(filepath.Clean(d)+string(filepath.Separator), tools) && IsFile(filepath.Join(d, cmd)) {
			return true
		}
	}
	return false
}
