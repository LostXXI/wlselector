// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package plasma

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/LostXXI/wlselector/internal/jsonv"
	"github.com/LostXXI/wlselector/internal/sys"
)

// Reset pone en todos los escritorios la imagen original (o la predeterminada del tema de Plasma) con el plugin de
// imágenes de siempre: el de vídeo deja de usarse.
func (b *Backend) Reset(original string) error {
	img := original
	if img == "" {
		img = defaultImage()
	}
	url := ""
	if img != "" {
		url = "file://" + img
		if sys.IsDir(img) && !strings.HasSuffix(url, "/") {
			url += "/" // así guarda Plasma los fondos que son una carpeta (Next, Flow…)
		}
	}
	// Sin imagen conocida se deja vacía: Plasma usa entonces la de su tema.
	_, err := b.evaluate(allDesktops(activate(imagePlugin) + "\n  d.writeConfig(\"Image\", " + jsonv.Text(url) + ");"))
	return err
}

// launchers recorre los lanzadores fijados en las barras de tareas del usuario: change recibe la lista (l) y la
// cambia; solo se guarda si cambió. Lo demás de la barra no se toca.
func launchers(change string) string {
	return `panels().forEach(function (p) {
  p.widgets().forEach(function (w) {
    if (w.type != "org.kde.plasma.icontasks" && w.type != "org.kde.plasma.taskmanager") return;
    w.currentConfigGroup = ["General"];
    var l = w.readConfig("launchers", []);
    if (typeof l == "string") l = l == "" ? [] : l.split(",");
    var antes = l.join(",");
    function suyo(x, nombre) { return String(x).indexOf(nombre + ".desktop") >= 0; }
    ` + change + `
    if (l.join(",") != antes) w.writeConfig("launchers", l);
  });
});`
}

// Unpin quita WLSelector (y NekoWall, su nombre de antes) de los lanzadores fijados en las barras de tareas (al
// desinstalar: si no, queda un icono roto).
func (b *Backend) Unpin() error {
	_, err := b.evaluate(launchers(`l = l.filter(function (x) { return !suyo(x, "` + sys.Name + `") && !suyo(x, "` +
		sys.LegacyName + `"); });`))
	return err
}

// RenamePin cambia el lanzador de NekoWall, si el usuario lo había fijado en una barra de tareas, por el de WLSelector
// en el mismo sitio (al instalar sobre NekoWall: si no, queda un icono roto).
func (b *Backend) RenamePin() error {
	_, err := b.evaluate(launchers(`var hay = l.some(function (x) { return suyo(x, "` + sys.Name + `"); });
    l = l.reduce(function (r, x) {
      if (!suyo(x, "` + sys.LegacyName + `")) r.push(x);
      else if (!hay) { r.push("applications:` + sys.Name + `.desktop"); hay = true; }
      return r;
    }, []);`))
	return err
}

// systemDataDirs son las carpetas del sistema donde mirar además de XDG_DATA_DIRS (las pruebas las cambian).
var systemDataDirs = []string{"/usr/local/share", "/usr/share"}

// defaultImage es el fondo del tema global de Plasma (Breeze: «Next»), o "".
func defaultImage() string {
	theme := "org.kde.breeze.desktop"
	for _, l := range sys.Lines(sys.ReadText(filepath.Join(sys.ConfigHome(), "kdeglobals"))) {
		if v, ok := strings.CutPrefix(strings.TrimSpace(l), "LookAndFeelPackage="); ok && v != "" {
			theme = v
		}
	}
	dirs := dataDirs()
	name := themeWallpaper(dirs, theme)
	if filepath.IsAbs(name) && sys.Exists(name) {
		return name
	}
	for _, d := range dirs {
		if p := filepath.Join(d, "wallpapers", name); sys.IsDir(p) {
			return p
		}
	}
	return ""
}

// dataDirs son las carpetas de datos donde Plasma busca, de la del usuario a las del sistema.
func dataDirs() []string {
	dirs := []string{sys.DataHome()}
	for _, d := range strings.Split(os.Getenv("XDG_DATA_DIRS"), ":") {
		if d != "" {
			dirs = append(dirs, d)
		}
	}
	return append(dirs, systemDataDirs...)
}

// themeWallpaper es el fondo que trae un tema global de Plasma (su Image= del grupo [Wallpaper]), o «Next». El primer tema
// que se encuentra es el que usa Plasma (el del usuario antes que el del sistema).
func themeWallpaper(dirs []string, theme string) string {
	for _, d := range dirs {
		text, err := os.ReadFile(filepath.Join(d, "plasma/look-and-feel", theme, "contents/defaults"))
		if err != nil {
			continue
		}
		name, inGroup := "Next", false
		for _, l := range sys.Lines(string(text)) {
			l = strings.TrimSpace(l)
			if strings.HasPrefix(l, "[") {
				inGroup = l == "[Wallpaper]"
				continue
			}
			if v, ok := strings.CutPrefix(l, "Image="); ok && inGroup && v != "" {
				name = v
			}
		}
		return name
	}
	return "Next"
}
