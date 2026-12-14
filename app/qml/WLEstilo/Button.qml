// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Botón de WLEstilo: hexágono alargado con borde fino; «highlighted» = acción principal (relleno del color de acento);
// «flat» = sin borde hasta pasar el ratón por encima.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl
import ".." as App

T.Button {
    id: control
    readonly property color ink: highlighted ? palette.highlightedText : palette.buttonText
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)
    padding: 7
    leftPadding: text !== "" ? 20 : 12
    rightPadding: text !== "" ? 20 : 12
    spacing: 7
    icon.width: 18
    icon.height: 18
    icon.color: ink
    font.weight: highlighted ? Font.DemiBold : Font.Normal

    contentItem: IconLabel {
        spacing: control.spacing
        mirrored: control.mirrored
        display: control.display
        icon: control.icon
        text: control.text
        font: control.font
        color: control.ink
        opacity: control.enabled ? 1 : 0.45
    }

    background: App.Hexagono {
        implicitWidth: 64
        implicitHeight: 34
        readonly property color base: control.palette.buttonText
        readonly property color accent: control.palette.highlight
        opacity: control.enabled ? 1 : 0.5
        fill: control.highlighted
              ? (control.down ? Qt.darker(accent, 1.18) : control.hovered ? Qt.lighter(accent, 1.08) : accent)
              : Qt.rgba(base.r, base.g, base.b, control.down ? 0.2 : control.hovered ? 0.12 : control.checked ? 0.16 : 0.04)
        stroke: control.visualFocus ? accent
                : control.highlighted ? "transparent"
                : (control.flat && !control.hovered) ? "transparent"
                : Qt.rgba(base.r, base.g, base.b, control.hovered ? 0.7 : 0.45)
        strokeWidth: control.visualFocus ? 2 : 1
    }
}
