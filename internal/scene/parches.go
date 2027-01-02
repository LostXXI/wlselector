// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"strings"
	"time"

	"github.com/LostXXI/wlselector/internal/sysload"
	"github.com/dop251/goja"
)

// Ajustes de WLSelector para escenas concretas: cuando una escena trae un diseño que en Wallpaper Engine no puede
// funcionar y el autor lo apagó en su script, pero WLSelector sí puede darle lo que le faltaba. Cada ajuste cambia
// trozos exactos del script; si el autor lo actualiza y alguno ya no está, el ajuste no se aplica (la escena queda
// como la hizo el autor).
//
// Además del código, un ajuste puede dar a los scripts opciones que la escena no trae: el uso del equipo (hud_cpu,
// hud_gpu, hud_ram, en %, cada 2 s; ver sysload) y atajos ya «puestos» (engine.openUserShortcut) que mandan órdenes al
// reproductor que suena (ver media.Watcher.Control).

type scenePatch struct {
	name      string
	match     string      // un trozo que solo tiene el script que se cambia
	edits     [][2]string // cambios en su código: cada uno tiene que estar una vez
	system    bool
	shortcuts map[string]string // atajo del script → orden para el reproductor (Previous, Next, PlayPause)
}

var scenePatches = []*scenePatch{{
	// «初音.午雨»: un panel de cristal con reloj, fecha, día/noche, uso del equipo, espectro y botones de música. En
	// Wallpaper Engine los scripts no saben cuánto trabaja el equipo ni pueden mandar nada a un reproductor, así que
	// la versión nueva de su script los quita: esconde los botones y los separadores, tapa el icono del tiempo y
	// cambia CPU/GPU/RAM por tres bandas del sonido. Con esto vuelve el diseño del panel, con datos de verdad.
	name:  "初音.午雨: uso del equipo y botones de música",
	match: "const rainFFT='thlminilmyzz",
	edits: [][2]string{
		// botones, separadores y el título en su sitio del diseño (no fuera de la pantalla ni estirados encima)
		{" place(381,2833,musicY(2833),.55,.44,0);opacity(381,.60);\n type(125,2845,musicY(2845)+5,12,.84,.97,rainDegrees,650);\n type(124,2845,musicY(2845)+5,12,.84,.97,rainDegrees,650);opacity(124,.72);\n place(382,3320,musicY(3320),.75,.55,0);\n place(126,-1000,-1000,.65,.70,0);\n place(127,-1000,-1000,.65,.70,0);\n [128,129].forEach(id=>place(id,-1000,-1000,.70,.76,0));\n", ""},
		// los medidores: el uso del equipo, no el sonido
		{"let target=active?Math.min(1,Math.sqrt(Math.max(0,sum/n-.003))*(ambientOn&&!media?1.15:1.6)):0;", "let target=Math.max(0,Math.min(1,(Number(props['hud_'+['cpu','gpu','ram'][i]])||0)/100));"},
		{"paintMeter(i,active?Math.round(count):0);", "paintMeter(i,Math.round(count));"},
		{"ticks[i][j].visible=active&&a>.02;", "ticks[i][j].visible=a>.02;"},
		{"vis([196,199,202][i],false);", "vis([196,199,202][i],true);"},
		// y su %, a la altura de su fila (el script movió las filas)
		{"for(let i=0;i<3;i++){type([195,198,201][i],3146,rows[i]+5,11,.82,.97,0);", "for(let i=0;i<3;i++){type([195,198,201][i],3146,rows[i]+5,11,.82,.97,0);type([196,199,202][i],3418,rows[i]+5,11,.82,.97,0);opacity([196,199,202][i],.8);"},
		{"label([195,198,201][i],['LOW','MID','HIGH'][i]);", "label([195,198,201][i],['CPU','GPU','RAM'][i]);"},
		// cada medidor tiene 14 estados (0 a 13 marcas, encendidas o apagadas): se arman una vez. Rehacerlos en cada
		// cambio (13 cápsulas en JavaScript) costaba más de un núcleo con el uso del equipo, que cambia a menudo.
		{"function meterVertices(count,on){let all=[];", "const meterMemo={};function meterVertices(count,on){const mk=count+(on?'+':'-');if(meterMemo[mk])return meterMemo[mk];let all=[];"},
		{"for(let v of q)all.push(v);}return new Float32Array(all);}", "for(let v of q)all.push(v);}return meterMemo[mk]=new Float32Array(all);}"},
		// el icono del tiempo, los botones y los separadores se ven; «Now Playing» no (como en el diseño)
		{"[113,114,115,116,302].forEach(id=>opacity(id,0));opacity(126,0);opacity(127,0);opacity(128,0);opacity(129,0);", ""},
		{"vis(381,false);vis(382,false);", ""},
		{"vis(124,!hasTrack&&!!rain);if(!hasTrack)label(124,ambientOn?'Rain ambience':'Rain muted');", "vis(124,false);"},
	},
	system:    true,
	shortcuts: map[string]string{"hud_prev": "Previous", "hud_next": "Next", "hud_toggle": "PlayPause"},
}}

// findPatch es el ajuste que le toca a la escena (nil si ninguno, o si el script del autor cambió).
func findPatch(defs []*scriptDef) (*scenePatch, *scriptDef) {
	for _, p := range scenePatches {
		for _, d := range defs {
			if !strings.Contains(d.src, p.match) {
				continue
			}
			for _, e := range p.edits {
				if strings.Count(d.src, e[0]) != 1 {
					return nil, nil
				}
			}
			return p, d
		}
	}
	return nil, nil
}

// patched es el código con el que corre el script: el del autor, con los cambios del ajuste si es el suyo.
// (Y el LOG de las escenas Pixels, con los programas de este equipo: ver linuxLog.)
func (sc *scripting) patched(d *scriptDef) string {
	src := d.src
	if sc.patch != nil && d == sc.patchedDef {
		for _, e := range sc.patch.edits {
			src = strings.Replace(src, e[0], e[1], 1)
		}
	}
	return linuxLog(src)
}

// patchProperties añade a las opciones que ven los scripts lo que da el ajuste.
func (sc *scripting) patchProperties(o *goja.Object) {
	p := sc.patch
	if p == nil {
		return
	}
	for name := range p.shortcuts {
		s := sc.vm.NewObject()
		s.Set("isbound", true)
		s.Set("commandtype", "wlselector")
		s.Set("file", "")
		o.Set(name, s)
	}
	if p.system {
		cpu, gpu, ram := sc.load.Values()
		for name, v := range map[string]int{"hud_cpu": cpu, "hud_gpu": gpu, "hud_ram": ram} {
			if v < 0 {
				o.Set(name, "--")
			} else {
				o.Set(name, v)
			}
		}
	}
}

// patchFrame avisa a los scripts del uso del equipo cuando cambia (como si el usuario cambiara sus opciones).
func (sc *scripting) patchFrame() {
	if sc.patch == nil || !sc.patch.system || sc.load == nil || time.Since(sc.loadAt) < sysload.Every {
		return
	}
	sc.loadAt = time.Now()
	cpu, gpu, ram := sc.load.Values()
	if v := [3]int{cpu, gpu, ram}; v != sc.loadSent {
		sc.loadSent = v
		sc.applyUserProperties()
	}
}

// shortcut hace lo que pide engine.openUserShortcut, si el ajuste lo da.
func (sc *scripting) shortcut(name string) {
	if sc.patch == nil {
		return
	}
	order := sc.patch.shortcuts[name]
	if c, ok := sc.r.s.Media.(interface{ Control(string) }); ok && order != "" {
		c.Control(order)
	}
}

// closePatch deja de medir el equipo.
func (sc *scripting) closePatch() {
	if sc != nil {
		sc.load.Stop()
	}
}
