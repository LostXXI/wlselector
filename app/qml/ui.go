// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package ui lleva dentro del programa los archivos QML de las ventanas.
package ui

import "embed"

// WLEstilo es el estilo propio de los controles (botones, campos, menús…): un módulo de QML con su qmldir; WLAero, el
// del diseño Dark Aero (Ajustes → UI). iconos: los
// iconos propios (SVG de un color; los controles los pintan del color del texto). idiomas: las traducciones (Idioma.qml).
// imagenes: las capturas de los tutoriales.
//
//go:embed *.qml WLEstilo WLAero iconos idiomas imagenes
var Files embed.FS
