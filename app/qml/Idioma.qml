// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// «Tr»: el idioma de las ventanas. Los textos se escriben en español en los QML y pasan por Tr.t(): en otro idioma salen de
// app/qml/idiomas/<idioma>.json, que Go carga en dict (cmd/wlselector-gui/idioma.go). Lo que no está traducido sale en
// español. Al cambiar de idioma cambian dict y lang, y los textos se actualizan solos.
import QtQuick

Conexion {
    property string lang: "es"            // es | en | ja
    property var dict: ({})
    function t(s) { const v = dict[s]; return v === undefined ? s : v }
    function choose(l) { call("choose", l) }
}
