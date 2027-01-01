// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"encoding/json"
	"strings"
)

// Lo que enciende y apaga un interruptor de una escena. Los autores les ponen nombres propios (a menudo en chino, o
// «newproperty24»): WLSelector lo averigua mirando qué objetos de la escena dependen de él (ver Features).
const (
	FeatureMusic = "música" // un reproductor: la canción que suena, su portada, botones
	FeatureClock = "reloj"  // la hora o la fecha
	FeatureFPS   = "fps"    // un contador de fotogramas por segundo
	FeatureAudio = "audio"  // barras o efectos que reaccionan al sonido
	FeatureMouse = "ratón"  // una estela o efecto que sigue al ratón
)

// Features dice, para cada propiedad de la que depende que se vean objetos de la escena, qué son esos objetos (una de
// las Feature…). Las que no se reconocen no salen. Sin la escena, un mapa vacío.
func Features(dir string) map[string]string {
	a, err := openAssets(dir, "")
	if err != nil {
		return map[string]string{}
	}
	defer a.close()
	var sc struct {
		Objects []map[string]any `json:"objects"`
	}
	if readJSON(a, readProjectFile(dir), "", &sc) != nil {
		return map[string]string{}
	}
	return features(sc.Objects)
}

func features(objs []map[string]any) map[string]string {
	children := map[int][]map[string]any{}
	for _, o := range objs {
		if p := int(numOr(o["parent"], 0)); p != 0 {
			children[p] = append(children[p], o)
		}
	}
	// lo que hay bajo cada propiedad: los objetos que muestra u oculta y todo lo que cuelga de ellos
	under := map[string]*strings.Builder{}
	var add func(b *strings.Builder, o map[string]any, depth int)
	add = func(b *strings.Builder, o map[string]any, depth int) {
		j, _ := json.Marshal(o)
		b.Write(j)
		b.WriteString("\n«" + str(o["name"]) + "»\n")
		if depth < 12 {
			for _, c := range children[int(numOr(o["id"], 0))] {
				add(b, c, depth+1)
			}
		}
	}
	for _, o := range objs {
		name := visibilityProperty(o["visible"])
		if name == "" {
			continue
		}
		if under[name] == nil {
			under[name] = &strings.Builder{}
		}
		add(under[name], o, 0)
	}
	out := map[string]string{}
	for name, b := range under {
		if f := classify(b.String()); f != "" {
			out[name] = f
		}
	}
	return out
}

// FeatureOfName reconoce lo que enciende una opción por su nombre y su etiqueta («show_media», «显示时钟 / Show Clock»),
// para las que no dependen de un objeto (las leen los scripts de la escena).
func FeatureOfName(name, label string) string {
	return classify("«" + strings.ReplaceAll(name, "_", " ") + " " + label + "»")
}

// visibilityProperty es la propiedad de la que depende un «visible»: {"user": "nombre"} o {"user": {"name": …}}.
func visibilityProperty(v any) string {
	m, _ := v.(map[string]any)
	switch u := m["user"].(type) {
	case string:
		return u
	case map[string]any:
		return str(u["name"])
	}
	return ""
}

// classify reconoce lo que son unos objetos por lo que usan sus scripts y por sus nombres (los nombres van entre «»).
// El orden importa: un reproductor suele llevar también la hora, y un reloj no reacciona a la música.
func classify(s string) string {
	s = strings.ToLower(s)
	has := func(words ...string) bool {
		for _, w := range words {
			if strings.Contains(s, w) {
				return true
			}
		}
		return false
	}
	names := func(words ...string) bool { // solo en los nombres de los objetos
		for _, l := range strings.Split(s, "\n") {
			if strings.HasPrefix(l, "«") {
				for _, w := range words {
					if strings.Contains(l, w) {
						return true
					}
				}
			}
		}
		return false
	}
	switch {
	case has("mediaplayback", "mediaproperties", "mediathumbnail", "mediatimeline", "$media") ||
		names("music", "player", "音乐", "播放", "媒体", "歌"):
		return FeatureMusic
	case has("new date", "gethours", "getminutes", "tolocaletimestring") ||
		names("clock", "time", "date", "时钟", "时间", "日期", "钟表", "星期", "reloj", "hora"):
		return FeatureClock
	case names("fps", "帧率", "帧数"):
		return FeatureFPS
	case has("registeraudiobuffers", "audioprocessing") || names("audio", "visualizer", "spectrum", "音频", "频谱", "律动"):
		return FeatureAudio
	case has("cursorworldposition", "input.cursor") || names("cursor", "mouse", "trail", "鼠标", "光标", "轨迹"):
		return FeatureMouse
	}
	return ""
}
