// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"slices"
	"strings"
	"time"

	"github.com/LostXXI/wlselector/internal/pause"
	"github.com/LostXXI/wlselector/internal/qml"
)

// pauseEvery es cada cuánto se mira si el fondo está parado y por qué.
const pauseEvery = 2 * time.Second

// connectPauses publica «pauseNote»: por qué está parado el fondo, si lo está (una ventana que lo tapa, la batería o
// el modo juego de las escenas; ver pause.Reasons), para la barra de abajo. Un fondo que se para sin decir nada
// parece roto.
func (b *bridge) connectPauses() {
	b.Set(map[string]any{"pauseNote": ""})
	go func() {
		last := ""
		for {
			if note := pauseNote(pause.Reasons()); note != last {
				last = note
				qml.Post(func() { b.Set(map[string]any{"pauseNote": note}) })
			}
			time.Sleep(pauseEvery)
		}
	}()
}

// pauseNote es el texto de los motivos, uno por línea (sin repetir).
func pauseNote(reasons map[string]pause.Reason) string {
	var lines []string
	for _, key := range pause.ReasonKeys(reasons) {
		r := reasons[key]
		var text string
		switch r.Kind {
		case pause.ByGame:
			who := r.Who
			if who == "" {
				who = tr("un juego")
			}
			text = trf("Escena parada por el modo juego: %s está abierto", who)
		case pause.ByBattery, pause.ByBig, pause.ByActive, pause.ByVisible:
			why := map[string]string{
				pause.ByBattery: tr("la batería está baja"),
				pause.ByBig:     tr("hay una ventana maximizada o a pantalla completa"),
				pause.ByActive:  tr("una ventana tiene el foco"),
				pause.ByVisible: tr("hay una ventana a la vista"),
			}[r.Kind]
			if r.Who != "" {
				why += " (" + r.Who + ")"
			}
			text = trf("En pausa en %s: %s", strings.TrimPrefix(key, "pantalla-"), why)
		default:
			continue
		}
		if !slices.Contains(lines, text) {
			lines = append(lines, text)
		}
	}
	return strings.Join(lines, "\n")
}
