// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// La ranura de un material ligada a una opción («usertextures»: ["customimageleft"]) guarda la imagen del autor.
func TestWithUserTexturesProperty(t *testing.T) {
	author := "Nightlife Vid"
	got := withUserTextures([]*string{&author}, []json.RawMessage{json.RawMessage(`"customimageleft"`)})
	if len(got) != 1 || *got[0] != userPrefix+"customimageleft\nNightlife Vid" || authorTexture(*got[0]) != author {
		t.Fatal(*got[0])
	}
	got = withUserTextures([]*string{&author}, []json.RawMessage{json.RawMessage(`null`)})
	if *got[0] != author {
		t.Fatal("null deja la del autor:", *got[0])
	}
}

// Solo vale un archivo de dentro de la carpeta de la escena (un preset no puede hacer leer otros archivos del equipo).
func TestUserFileStaysInside(t *testing.T) {
	root := t.TempDir()
	dir := filepath.Join(root, "escena")
	os.MkdirAll(filepath.Join(dir, "files"), 0o755)
	os.WriteFile(filepath.Join(dir, "files", "gato.png"), []byte("png"), 0o644)
	os.WriteFile(filepath.Join(root, "secreto.txt"), []byte("no"), 0o644)
	os.Symlink(filepath.Join(root, "secreto.txt"), filepath.Join(dir, "files", "enlace.png"))
	os.WriteFile(filepath.Join(dir, "files", "vacio.png"), nil, 0o644)
	s := &Scene{assets: &assets{dir: dir}}
	for value, ok := range map[string]bool{
		"files/gato.png": true, "files/../files/gato.png": true,
		"": false, "../secreto.txt": false, filepath.Join(root, "secreto.txt"): false, "files/enlace.png": false,
		"files/vacio.png": false, "files/no-existe.png": false, "files": false, ".": false,
	} {
		s.Values = Values{"img": value}
		if got := s.userFile("img"); (got != "") != ok {
			t.Errorf("%q: %q", value, got)
		}
	}
	s.Values = Values{"img": 3}
	if s.userFile("img") != "" {
		t.Error("un valor que no es texto no es un archivo")
	}
}

// Las opciones «scenetexture» tienen valor (el del autor, o el archivo que se elija), aunque no se editen en la ventana.
func TestSceneTextureProperty(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "project.json"), []byte(`{"general": {"properties": {
		"customimageleft": {"type": "scenetexture", "text": "Left Custom Image", "value": ""},
		"city": {"type": "textinput", "value": "TYO"}}}}`), 0o644)
	props, err := ReadProperties(dir)
	if err != nil {
		t.Fatal(err)
	}
	v := Merge(props, Values{"customimageleft": "files/a.gif"})
	if v["customimageleft"] != "files/a.gif" || v["city"] != "TYO" {
		t.Fatal(v)
	}
	if v := Merge(props, Values{"customimageleft": "../fuera.gif"}); v["customimageleft"] != "" {
		t.Fatal("un archivo fuera de la carpeta no se acepta:", v["customimageleft"])
	}
	for _, p := range props {
		if p.Name == "customimageleft" && (p.Editable() || !p.HasValue()) {
			t.Fatal("tiene valor, pero la ventana aún no sabe editarla")
		}
	}
}

// En «Pixels» cada ventana se arrastra por su barra de título, una capa de color sólido: también recibe el ratón.
func TestHitTestSolidLayer(t *testing.T) {
	bar := &object{name: "Eyes Window", kind: "solid", size: [2]float64{343, 30}, origin: constProp(600, 700, 0),
		scale: constProp(1, 1, 1), angles: constProp(0, 0, 0)}
	deco := &object{name: "Marco", kind: "solid", size: [2]float64{2000, 2000}, origin: constProp(600, 700, 0),
		scale: constProp(1, 1, 1), angles: constProp(0, 0, 0)}
	s := &Scene{objects: []*object{bar, deco}, byID: map[int]*object{}}
	sc := &scripting{r: &renderer{s: s}}
	run := &scriptRun{}
	handlers := map[*object][]*scriptRun{bar: {run}}
	if o, at := sc.hitTest(600, 700, handlers); o != bar || at != [2]float64{171.5, 15} {
		t.Fatal("la barra no recibe el ratón:", o, at)
	}
	if o, _ := sc.hitTest(600, 760, handlers); o != nil {
		t.Fatal("fuera de la barra no es la barra (y la capa sin script de encima no cuenta):", o.name)
	}
}
