// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"os"
	"path/filepath"
	"testing"
)

func TestToSpanish(t *testing.T) {
	for in, want := range map[string]string{
		"动画速率 / Motion Speed":        "Velocidad de movimiento",
		"显示时钟 / Show Clock":          "Mostrar reloj",
		"显示音乐小窗 / Show Media Widget": "Mostrar widget de música",
		"音频灵敏度 / Audio Sensitivity":  "Sensibilidad de audio",
		"24小时制 / 24h Clock":          "Reloj de 24 h",
		"Audio Reactive Lights":      "Luces que reaccionan al audio",
		"Layer 2 Opacity":            "Opacidad de capa 2",
		"Show Date and Time":         "Mostrar fecha y hora",
		"Rain Volume (%)":            "Volumen de lluvia (%)",
		"文字颜色":                       "Color de texto",
		"鼠标轨迹总开关":                    "Activar estela del ratón (general)",
		"时间组件另一个开关":                  "Activar widget de hora (otro)",
		"雨声音量":                       "Volumen de sonido de lluvia",
	} {
		if got, ok := toSpanish(in); !ok || got != want {
			t.Errorf("toSpanish(%q) = %q, %v; quiero %q", in, got, ok, want)
		}
	}
	// lo que no se entiende entero se deja como está
	for _, in := range []string{"Sakura Kimono Miku", "Volumen de la música", "某个奇怪的开关"} {
		if got, ok := toSpanish(in); ok {
			t.Errorf("toSpanish(%q) = %q: no debería traducirlo", in, got)
		}
	}
}

func TestLocalizedLabels(t *testing.T) {
	t.Setenv("WLSELECTOR_LANG", "")
	dir := t.TempDir()
	project := `{"general": {"localization": {"en-us": {"user_rain": "Rain"}, "es-419": {"user_rain": "Lluvia (%)",
		"user_track_opt_0": "Desactivado"}}, "properties": {
		"rain": {"type": "slider", "text": "user_rain", "value": 50, "min": 0, "max": 100},
		"track": {"type": "combo", "text": "Track", "value": "0", "options": [{"label": "user_track_opt_0", "value": "0"}]},
		"clock": {"type": "bool", "text": "显示时钟 / Show Clock", "value": true}}}}`
	if err := os.WriteFile(filepath.Join(dir, "project.json"), []byte(project), 0o644); err != nil {
		t.Fatal(err)
	}
	props, err := ReadProperties(dir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]Property{}
	for _, p := range props {
		got[p.Name] = p
	}
	if got["rain"].Label != "Lluvia (%)" || got["rain"].Original != "" {
		t.Errorf("rain: %q / %q", got["rain"].Label, got["rain"].Original)
	}
	if got["track"].Label != "Pista" || got["track"].Options[0].Label != "Desactivado" {
		t.Errorf("track: %q, %+v", got["track"].Label, got["track"].Options)
	}
	if got["clock"].Label != "Mostrar reloj" || got["clock"].Original != "显示时钟 / Show Clock" {
		t.Errorf("clock: %q / %q", got["clock"].Label, got["clock"].Original)
	}

	// En inglés: la tabla en-us de la escena y, del texto bilingüe, la parte en inglés. En japonés, sin tabla ja-jp, la
	// en-us y lo del autor tal cual.
	for lang, want := range map[string][3]string{"en": {"Rain", "Track", "Show Clock"}, "ja": {"Rain", "Track", "显示时钟 / Show Clock"}} {
		t.Setenv("WLSELECTOR_LANG", lang)
		props, err := ReadProperties(dir)
		if err != nil {
			t.Fatal(err)
		}
		for i, name := range []string{"rain", "track", "clock"} {
			for _, p := range props {
				if p.Name == name && p.Label != want[i] {
					t.Errorf("%s %s: %q, quiero %q", lang, name, p.Label, want[i])
				}
			}
		}
	}
}
