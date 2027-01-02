// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/LostXXI/wlselector/internal/sys"
)

// Presets del Workshop: no son un fondo, sino los valores de las opciones de otro (el «dependency» de su project.json)
// y, a veces, archivos propios (en «files/», p. ej. los GIF de las ventanas de «Pixels»). Para usarlos se baja también
// el fondo base y se juntan en una carpeta: la del base, con los archivos del preset y un project.json con el título y
// la vista previa del preset, donde los valores del preset son los de partida de cada opción (el usuario puede
// cambiarlos después, como en cualquier escena).

// PresetProject junta el project.json del fondo base con el del preset (id: el número del preset).
func PresetProject(base, preset []byte, id string) ([]byte, error) {
	var b map[string]any
	if err := decodeJSON(base, &b); err != nil {
		return nil, fmt.Errorf("el project.json del fondo base no es válido: %w", err)
	}
	var p struct {
		Title       string         `json:"title"`
		Description string         `json:"description"`
		Preview     string         `json:"preview"`
		Rating      string         `json:"contentrating"`
		Values      map[string]any `json:"preset"`
	}
	if err := decodeJSON(preset, &p); err != nil {
		return nil, fmt.Errorf("el project.json del preset no es válido: %w", err)
	}
	if strings.ToLower(fmt.Sprint(b["type"])) != "scene" {
		return nil, errors.New("el fondo base no es una escena")
	}
	if baseID, _ := b["workshopid"].(string); baseID != "" {
		b["dependency"] = baseID
	}
	b["workshopid"] = id
	if t := strings.TrimSpace(p.Title); t != "" {
		b["title"] = t
	}
	if p.Description != "" {
		b["description"] = p.Description
	}
	if _, ok := safeName(p.Preview); ok {
		b["preview"] = p.Preview
	}
	if adultRating(p.Rating) { // la clasificación más estricta de las dos
		b["contentrating"] = p.Rating
	}
	general, _ := b["general"].(map[string]any)
	props, _ := general["properties"].(map[string]any)
	for name, v := range p.Values {
		if prop, ok := props[name].(map[string]any); ok && v != nil {
			prop["value"] = v
		}
	}
	out, err := json.MarshalIndent(b, "", "\t")
	if err != nil {
		return nil, err
	}
	return append(out, '\n'), nil
}

// decodeJSON lee un project.json (con o sin BOM) conservando los números tal cual.
func decodeJSON(data []byte, v any) error {
	d := json.NewDecoder(bytes.NewReader(bytes.TrimPrefix(data, []byte("\ufeff"))))
	d.UseNumber()
	return d.Decode(v)
}

// safeName dice si un nombre de archivo del preset es una ruta relativa que no sale de la carpeta.
func safeName(name string) (string, bool) {
	name = strings.ReplaceAll(strings.TrimSpace(name), "\\", "/")
	if name == "" || strings.HasPrefix(name, "/") {
		return "", false
	}
	for _, part := range strings.Split(name, "/") {
		if part == ".." {
			return "", false
		}
	}
	return name, true
}

func adultRating(r string) bool { return r == "Questionable" || r == "Mature" }

// ── Plantillas en una carpeta local ─────────────────────────────────────────
//
// En «myprojects» de Wallpaper Engine (y en las suscripciones del cliente de Steam) la plantilla y su fondo base son
// carpetas vecinas, cada una con su número. Se dibujan como las descargadas: PresetScene deja en la caché una carpeta
// con el fondo base (con enlaces: sin copiarlo) y los archivos y las opciones de la plantilla. Los de la plantilla (sus
// imágenes de «files/», pocos MB) se copian: el motor solo usa una imagen propia si está dentro de la carpeta de la
// escena, también tras seguir los enlaces (ver scene.userFile). En la biblioteca queda la plantilla, en la carpeta del
// usuario.

// PresetBase es la carpeta del fondo base de la plantilla de dir: la vecina con su número o la del Workshop, si es
// una escena. "" si dir no es una plantilla o no se encuentra su base.
func PresetBase(dir string) string {
	data, err := os.ReadFile(filepath.Join(dir, "project.json"))
	if err != nil {
		return ""
	}
	var p struct {
		Type       string         `json:"type"`
		Dependency any            `json:"dependency"`
		Values     map[string]any `json:"preset"`
	}
	if decodeJSON(data, &p) != nil || p.Values == nil || p.Type != "" && !strings.EqualFold(p.Type, "preset") {
		return ""
	}
	dep := fmt.Sprint(p.Dependency)
	if p.Dependency == nil || dep == "" || strings.Trim(dep, "0123456789") != "" {
		return ""
	}
	cands := []string{filepath.Join(filepath.Dir(dir), dep), filepath.Join(ContentDir(), dep)}
	for _, w := range SystemWorkshops() {
		cands = append(cands, filepath.Join(w, dep))
	}
	for _, c := range cands {
		if c != dir && sceneFolder(c) {
			return c
		}
	}
	return ""
}

// sceneFolder dice si la carpeta es una escena: project.json de tipo «scene» con su scene.pkg o su scene.json.
func sceneFolder(dir string) bool {
	data, err := os.ReadFile(filepath.Join(dir, "project.json"))
	if err != nil {
		return false
	}
	var p struct {
		Type string `json:"type"`
	}
	return decodeJSON(data, &p) == nil && strings.EqualFold(p.Type, "scene") &&
		(sys.IsFile(filepath.Join(dir, "scene.pkg")) || sys.IsFile(filepath.Join(dir, "scene.json")))
}

// PresetScene es la carpeta con la que se dibuja la plantilla de dir (en ~/.cache/wlselector/plantillas): el fondo
// base con los archivos de la plantilla encima y un project.json con sus opciones (PresetProject). Se rehace solo si
// cambió la plantilla o su base. ok = false si dir no es una plantilla con su base.
func PresetScene(dir string) (merged string, ok bool, err error) {
	base := PresetBase(dir)
	if base == "" {
		return "", false, nil
	}
	sum := fnv.New32a()
	sum.Write([]byte(dir))
	merged = filepath.Join(sys.CacheDir(), "plantillas", fmt.Sprintf("%s-%08x", filepath.Base(dir), sum.Sum32()))
	stamp := dir + "\n" + base + "\n"
	for _, f := range []string{filepath.Join(dir, "project.json"), filepath.Join(base, "project.json"),
		filepath.Join(base, "scene.pkg"), filepath.Join(base, "scene.json")} {
		if st, err := os.Stat(f); err == nil {
			stamp += fmt.Sprintf("%s %d %d\n", f, st.Size(), st.ModTime().UnixNano())
		}
	}
	if b, err := os.ReadFile(filepath.Join(merged, ".plantilla")); err == nil && string(b) == stamp {
		return merged, true, nil
	}
	if err := buildPresetScene(dir, base, merged, stamp); err != nil {
		return "", true, fmt.Errorf("no se pudo preparar la plantilla: %w", err)
	}
	return merged, true, nil
}

// buildPresetScene arma la carpeta de la plantilla aparte y la pone en su sitio de una vez (otra escena que la abra a
// la vez no ve nunca una a medias).
func buildPresetScene(dir, base, merged, stamp string) error {
	tmp := merged + ".tmp-" + strconv.Itoa(os.Getpid())
	os.RemoveAll(tmp)
	defer os.RemoveAll(tmp)
	if err := os.MkdirAll(tmp, 0o755); err != nil {
		return err
	}
	skip := func(name string) bool {
		return strings.HasPrefix(name, ".") || name == "project.json" || strings.HasPrefix(name, "preview.")
	}
	if err := linkEntries(base, tmp, skip); err != nil {
		return err
	}
	// Los de la plantilla, encima (en una carpeta que tienen los dos, como files/, se juntan las dos).
	budget := int64(maxPresetFiles)
	if err := copyEntries(dir, tmp, &budget, func(name string) bool {
		return strings.HasPrefix(name, ".") || name == "project.json" || name == "shaders"
	}); err != nil {
		return err
	}
	baseJSON, err := os.ReadFile(filepath.Join(base, "project.json"))
	if err != nil {
		return err
	}
	presetJSON, err := os.ReadFile(filepath.Join(dir, "project.json"))
	if err != nil {
		return err
	}
	var p struct {
		ID any `json:"workshopid"`
	}
	decodeJSON(presetJSON, &p)
	id := filepath.Base(dir)
	if p.ID != nil && fmt.Sprint(p.ID) != "" {
		id = fmt.Sprint(p.ID)
	}
	project, err := PresetProject(baseJSON, presetJSON, id)
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, "project.json"), project, 0o644); err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(tmp, ".plantilla"), []byte(stamp), 0o644); err != nil {
		return err
	}
	os.RemoveAll(merged)
	return os.Rename(tmp, merged)
}

// maxPresetFiles es lo más que se copia de una plantilla (sus imágenes): más sería un fondo entero, no una plantilla.
const maxPresetFiles = 512 << 20

// copyEntries copia en dst lo de src (menos lo que salta skip), por encima de lo que haya: los archivos normales y
// las carpetas, sin seguir enlaces (una plantilla no puede colar así un archivo de fuera de su carpeta). budget: los
// bytes que aún se pueden copiar.
func copyEntries(src, dst string, budget *int64, skip func(string) bool) error {
	ents, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if skip(e.Name()) {
			continue
		}
		from, to := filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())
		switch {
		case e.IsDir():
			if st, err := os.Lstat(to); err == nil && st.Mode()&os.ModeSymlink != 0 { // la del fondo base: se abre
				prev, _ := os.Readlink(to)
				os.Remove(to)
				if err := os.Mkdir(to, 0o755); err != nil {
					return err
				}
				if err := linkEntries(prev, to, func(string) bool { return false }); err != nil {
					return err
				}
			} else if err := os.MkdirAll(to, 0o755); err != nil {
				return err
			}
			if err := copyEntries(from, to, budget, func(n string) bool { return strings.HasPrefix(n, ".") }); err != nil {
				return err
			}
		case e.Type().IsRegular():
			info, err := e.Info()
			if err != nil {
				return err
			}
			if *budget -= info.Size(); *budget < 0 {
				return errors.New("la plantilla trae demasiados archivos")
			}
			os.Remove(to)
			if err := copyRegular(from, to); err != nil {
				return err
			}
		}
	}
	return nil
}

func copyRegular(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(to, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

// linkEntries pone en dst un enlace a cada cosa de src (menos las que salta skip). Si en dst ya hay una carpeta con
// ese nombre y en src también, se juntan dentro (gana src).
func linkEntries(src, dst string, skip func(string) bool) error {
	ents, err := os.ReadDir(src)
	if err != nil {
		return err
	}
	for _, e := range ents {
		if skip(e.Name()) {
			continue
		}
		from, to := filepath.Join(src, e.Name()), filepath.Join(dst, e.Name())
		if st, err := os.Lstat(to); err == nil {
			if !e.IsDir() || !(st.IsDir() || st.Mode()&os.ModeSymlink != 0 && sys.IsDir(to)) {
				os.Remove(to) // un archivo: gana el de src
			} else {
				if st.Mode()&os.ModeSymlink != 0 { // la carpeta de antes era un enlace: se vuelve carpeta con lo suyo
					prev, _ := os.Readlink(to)
					os.Remove(to)
					if err := os.Mkdir(to, 0o755); err != nil {
						return err
					}
					if err := linkEntries(prev, to, func(string) bool { return false }); err != nil {
						return err
					}
				}
				if err := linkEntries(from, to, func(string) bool { return false }); err != nil {
					return err
				}
				continue
			}
		}
		if err := os.Symlink(from, to); err != nil {
			return err
		}
	}
	return nil
}
