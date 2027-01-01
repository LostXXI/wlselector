// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"encoding/json"
	"testing"
)

// Como «Pixels» (3122339805) y uno de sus presets: el preset pone sus valores, su título y su vista previa.
const presetBase = "\ufeff" + `{"type": "scene", "file": "scene.json", "title": "Pixels", "preview": "preview.gif",
 "workshopid": "3122339805", "contentrating": "Everyone",
 "general": {"properties": {
  "city1": {"type": "textinput", "text": "City 1", "value": "TYO", "order": 3},
  "rate": {"type": "slider", "value": 50, "min": 0, "max": 100},
  "_24hourtime": {"type": "bool", "value": true},
  "customimageleft": {"type": "scenetexture", "value": ""}}}}`

const presetJSON = `{"title": "Sayori Pixels", "preview": "preview.gif", "dependency": "3122339805", "contentrating": "Everyone",
 "preset": {"city1": "New Jersey", "rate": 100, "_24hourtime": false, "customimageleft": "files/hello-kitty-ddlc.gif",
  "_d0": null, "noexiste": "x"}}`

func TestPresetProject(t *testing.T) {
	out, err := PresetProject([]byte(presetBase), []byte(presetJSON), "3545088944")
	if err != nil {
		t.Fatal(err)
	}
	var p struct {
		Title, Preview, Workshopid, Dependency, Type string
		General                                      struct {
			Properties map[string]map[string]any
		}
	}
	if err := json.Unmarshal(out, &p); err != nil {
		t.Fatal(err)
	}
	props := p.General.Properties
	if p.Title != "Sayori Pixels" || p.Workshopid != "3545088944" || p.Dependency != "3122339805" || p.Type != "scene" {
		t.Fatal(p.Title, p.Workshopid, p.Dependency, p.Type)
	}
	if props["city1"]["value"] != "New Jersey" || props["rate"]["value"] != 100.0 || props["_24hourtime"]["value"] != false ||
		props["customimageleft"]["value"] != "files/hello-kitty-ddlc.gif" {
		t.Fatal(props)
	}
	if props["city1"]["order"] != 3.0 || props["city1"]["text"] != "City 1" {
		t.Fatal("se perdió lo demás de la propiedad:", props["city1"])
	}
	if _, ok := props["noexiste"]; ok {
		t.Fatal("una opción que el fondo base no tiene no se añade")
	}
}

func TestPresetProjectChecks(t *testing.T) {
	if _, err := PresetProject([]byte(`{"type": "web", "general": {}}`), []byte(presetJSON), "1"); err == nil {
		t.Fatal("un preset de un fondo web no se usa")
	}
	adult := `{"title": "x", "contentrating": "Mature", "preview": "../fuera.gif", "preset": {}}`
	out, err := PresetProject([]byte(presetBase), []byte(adult), "1")
	if err != nil {
		t.Fatal(err)
	}
	var p map[string]any
	json.Unmarshal(out, &p)
	if p["contentrating"] != "Mature" {
		t.Fatal("vale la clasificación más estricta de las dos:", p["contentrating"])
	}
	if p["preview"] != "preview.gif" {
		t.Fatal("una vista previa fuera de la carpeta no se usa:", p["preview"])
	}
}

func TestPresetTags(t *testing.T) {
	var it Item
	if it.readTags([]string{"Scene", "Audio responsive", "1920 x 1080", "Preset", "Everyone"}) || it.Type != "scene" || !it.Preset {
		t.Fatal("el preset de una escena es una escena:", it.Type, it.Preset)
	}
	it = Item{}
	if !it.readTags([]string{"Web", "Preset"}) || it.Type != "web" {
		t.Fatal("el preset de un fondo web no es un fondo que se pueda usar")
	}
}
