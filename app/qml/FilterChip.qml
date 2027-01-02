// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Filtro en forma de hexágono alargado: «Animados (14)». Marcado = relleno del color de acento.
import QtQuick
import QtQuick.Controls

AbstractButton {
    id: chip
    property int count: -1
    checkable: true
    autoExclusive: true
    focusPolicy: Qt.StrongFocus
    implicitHeight: Math.max(32, label.implicitHeight + 12)
    implicitWidth: label.implicitWidth + (wlAero ? 24 : 34)

    Accessible.name: text + (count >= 0 ? ", " + count : "")

    // En Dark Aero: plástico hundido al marcarlo; sin marcar, solo el texto.
    background: wlAero ? aeroBack : classicBack
    SkeuoSurface {
        id: aeroBack
        visible: wlAero && (chip.checked || chip.hovered || chip.visualFocus)
        body: chip.palette.button
        glossy: true
        recessed: chip.checked || chip.down
        focusColor: chip.visualFocus ? chip.palette.highlight : "transparent"
    }
    Hexagono {
        id: classicBack
        visible: !wlAero
        readonly property color ink: chip.palette.text
        fill: chip.checked ? chip.palette.highlight
            : Qt.rgba(ink.r, ink.g, ink.b, chip.hovered ? 0.1 : 0.03)
        stroke: chip.visualFocus ? chip.palette.highlight
              : chip.checked ? "transparent" : Qt.rgba(ink.r, ink.g, ink.b, chip.hovered ? 0.6 : 0.35)
        strokeWidth: chip.visualFocus ? 2 : 1
    }
    contentItem: Text {
        id: label
        text: chip.text + (chip.count >= 0 ? "  (" + chip.count + ")" : "")
        color: chip.checked ? (wlAero ? chip.palette.link : chip.palette.highlightedText) : chip.palette.text
        font.weight: wlAero && chip.checked ? Font.DemiBold : Font.Normal
        font.pointSize: (Qt.application.font.pointSize > 0 ? Qt.application.font.pointSize : 10) * 1.05
        elide: Text.ElideRight
        horizontalAlignment: Text.AlignHCenter
        verticalAlignment: Text.AlignVCenter
    }
}
