// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	_ "embed"
	"encoding/json"
	"strings"

	"github.com/LostXXI/wlselector"
	"github.com/LostXXI/wlselector/internal/qml"
	"github.com/LostXXI/wlselector/internal/sys"
)

// Novedades: al abrir la ventana por primera vez con una versión nueva (tras actualizar), una ventana cuenta qué trae,
// en el idioma elegido. Van dentro del programa (novedades.json, la más nueva primero): se ven también sin conexión. La
// primera vez que se usa WLSelector no sale (no hay nada «nuevo» para quien lo acaba de instalar).

//go:embed novedades.json
var changelogJSON []byte

const changelogSeenKey = "changelog/seen" // la última versión cuyas novedades se vieron

// changelogEntry son las novedades de una versión, en cada idioma.
type changelogEntry struct {
	Version string   `json:"version"`
	Es      []string `json:"es"`
	En      []string `json:"en"`
	Ja      []string `json:"ja"`
}

func changelog() []changelogEntry {
	var list []changelogEntry
	json.Unmarshal(changelogJSON, &list)
	return list
}

// releaseNumber es la versión sin lo que añade una compilación de desarrollo («0.3.13+abc1234» → «0.3.13»).
func releaseNumber() string {
	v, _, _ := strings.Cut(wlselector.Version(), "+")
	return v
}

// showChangelogAtStart dice si hay que enseñar las novedades al abrir: la versión es otra que la última vista, trae
// novedades y WLSelector ya se usaba antes (usedBefore: ya había biblioteca al arrancar).
func showChangelogAtStart(seen, current string, usedBefore bool, list []changelogEntry) bool {
	if seen == current || seen == "" && !usedBefore || len(list) == 0 || list[0].Version != current {
		return false
	}
	return true
}

// usedBefore: ya había biblioteca antes de abrir esta ventana (se mira al arrancar, antes de crearla).
var usedBefore = sys.IsFile(dbFile())

func (b *bridge) connectChangelog() {
	list := changelog()
	rows := make([]any, 0, len(list))
	for _, e := range list {
		rows = append(rows, map[string]any{"version": e.Version, "es": e.Es, "en": e.En, "ja": e.Ja})
	}
	current := releaseNumber()
	b.Set(map[string]any{"changelog": rows,
		"changelogAtStart": showChangelogAtStart(qml.Setting(changelogSeenKey, ""), current, usedBefore, list)})
	if qml.Setting(changelogSeenKey, "") == "" && !usedBefore {
		qml.SetSetting(changelogSeenKey, current) // recién instalado: la próxima versión sí se enseña
	}
	b.Do("changelogSeen", func(qml.Args) {
		qml.SetSetting(changelogSeenKey, current)
		b.Set(map[string]any{"changelogAtStart": false})
	})
}
