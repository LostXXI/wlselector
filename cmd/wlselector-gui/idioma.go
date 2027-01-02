// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"time"

	ui "github.com/LostXXI/wlselector/app/qml"
	"github.com/LostXXI/wlselector/internal/qml"
)

// El idioma de las ventanas: español (el de los textos del código), inglés o japonés. Las traducciones están en
// app/qml/idiomas/<idioma>.json: cada texto en español con el suyo. Lo que no está traducido sale en español. Se elige en
// Ajustes → Biblioteca → Idioma y se guarda en los ajustes de la ventana, que leen también el selector rápido y los iconos del escritorio.

const langKey = "ui/language"

var (
	languages = []string{"es", "en", "ja"}
	lang      = "es"
	dict      = map[string]string{}
	langObj   *qml.Object
)

// loadLanguage carga las traducciones de l (es si no es uno de los de languages). La CLI lo recibe en WLSELECTOR_LANG
// (los nombres de las opciones de las escenas).
func loadLanguage(l string) {
	if !slices.Contains(languages, l) {
		l = "es"
	}
	d := map[string]string{}
	if l != "es" {
		if data, err := ui.Files.ReadFile("idiomas/" + l + ".json"); err == nil {
			if err := json.Unmarshal(data, &d); err != nil {
				fmt.Fprintln(os.Stderr, "aviso: traducciones de", l, "con errores:", err)
			}
		}
	}
	lang, dict = l, d
	os.Setenv("WLSELECTOR_LANG", l)
}

// tr es la traducción de un texto en español; trf, la de un formato de fmt.
func tr(s string) string {
	if v, ok := dict[s]; ok {
		return v
	}
	return s
}

func trf(format string, a ...any) string { return fmt.Sprintf(tr(format), a...) }

// connectLanguage crea «Tr» para todas las ventanas. Después de startUI y antes de abrir ninguna.
func connectLanguage() bool {
	loadLanguage(qml.Setting(langKey, "es"))
	if langObj = qml.NewObject("Idioma.qml"); langObj == nil {
		return false
	}
	langObj.Set(map[string]any{"lang": lang, "dict": dict})
	langObj.Do("choose", func(a qml.Args) {
		qml.SetSetting(langKey, a.Str(0))
		setLanguage(a.Str(0))
	})
	langObj.Expose("Tr")
	return true
}

func setLanguage(l string) {
	if l == lang {
		return
	}
	loadLanguage(l)
	langObj.Set(map[string]any{"lang": lang, "dict": dict})
	for _, f := range onLanguage {
		f()
	}
}

// onLanguage son lo que hay que rehacer al cambiar de idioma (textos que pone Go).
var onLanguage []func()

// refreshLanguage lee el idioma guardado: otra ventana (Ajustes) pudo cambiarlo. Para el selector preparado y los iconos.
func refreshLanguage() { setLanguage(qml.Setting(langKey, "es")) }

// followLanguage mira cada pocos segundos si ha cambiado el idioma guardado (procesos que siguen abiertos, como los iconos del
// escritorio).
func followLanguage() {
	go func() {
		for range time.Tick(3 * time.Second) {
			qml.Post(refreshLanguage)
		}
	}()
}
