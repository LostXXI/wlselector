// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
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
