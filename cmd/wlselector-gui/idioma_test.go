// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	ui "github.com/LostXXI/wlselector/app/qml"
)

// Cada texto de las ventanas (Tr.t("…")) tiene su traducción en cada idioma, y cada traducción conserva los huecos
// de fmt (%s, %d…) del original, en el mismo orden.
func TestTranslations(t *testing.T) {
	var used []string
	call := regexp.MustCompile(`Tr\.t\(("(?:[^"\\]|\\.)*")\)`)
	err := fs.WalkDir(ui.Files, ".", func(p string, d fs.DirEntry, err error) error {
		if err != nil || !strings.HasSuffix(p, ".qml") {
			return err
		}
		data, _ := ui.Files.ReadFile(p)
		for _, m := range call.FindAllStringSubmatch(string(data), -1) {
			s, err := strconv.Unquote(m[1])
			if err != nil {
				t.Errorf("%s: %s: %v", p, m[1], err)
			}
			used = append(used, s)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	// Los que pone Go: tr/trf y los avisos (notice, problem, report, steamStep), que pasan por trf/tr.
	goCall := regexp.MustCompile(`\b(?:tr|trf|b\.notice|b\.problem|b\.report|b\.steamStep\("\w+",)\s*\(?\s*("(?:[^"\\]|\\.)*")`)
	word := regexp.MustCompile(`\pL{3,}`) // «%s» o «%s: %v» no son textos
	files, _ := filepath.Glob("*.go")
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, _ := os.ReadFile(f)
		for _, m := range goCall.FindAllStringSubmatch(string(data), -1) {
			if s, err := strconv.Unquote(m[1]); err == nil && word.MatchString(s) {
				used = append(used, s)
			}
		}
	}
	holes := regexp.MustCompile(`%(\.\d+)?[sdvf]`)
	for _, l := range languages[1:] {
		data, err := ui.Files.ReadFile("idiomas/" + l + ".json")
		if err != nil {
			t.Fatal(err)
		}
		d := map[string]string{}
		if err := json.Unmarshal(data, &d); err != nil {
			t.Fatalf("%s: %v", l, err)
		}
		for _, s := range used {
			if _, ok := d[s]; !ok {
				t.Errorf("%s: falta %q", l, s)
			}
		}
		for s, v := range d {
			if !slices.Equal(holes.FindAllString(s, -1), holes.FindAllString(v, -1)) {
				t.Errorf("%s: %q → %q no tiene los mismos huecos", l, s, v)
			}
		}
	}
}

func TestLanguageLoad(t *testing.T) {
	t.Setenv("WLSELECTOR_LANG", "")
	loadLanguage("en")
	if tr("Ajustes") != "Settings" || trf("Pantalla %d · %s", 2, "HDMI-1") != "Screen 2 · HDMI-1" {
		t.Errorf("inglés: %q / %q", tr("Ajustes"), trf("Pantalla %d · %s", 2, "HDMI-1"))
	}
	loadLanguage("klingon") // desconocido: español
	if lang != "es" || tr("Ajustes") != "Ajustes" {
		t.Errorf("desconocido: %q %q", lang, tr("Ajustes"))
	}
}
