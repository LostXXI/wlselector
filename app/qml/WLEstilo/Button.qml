// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Botón de WLEstilo: píldora suave; «highlighted» = acción principal (color de acento); «flat» = sin fondo hasta pasar
// el ratón por encima.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl

T.Button {
    id: control
    readonly property color ink: highlighted ? palette.highlightedText : palette.buttonText
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)
    padding: 7
    leftPadding: text !== "" ? 16 : 9
    rightPadding: text !== "" ? 16 : 9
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

    background: Rectangle {
        implicitWidth: 64
        implicitHeight: 34
        radius: height / 2
        readonly property color base: control.palette.buttonText
        color: control.highlighted
               ? (control.down ? Qt.darker(control.palette.highlight, 1.18)
                  : control.hovered ? Qt.lighter(control.palette.highlight, 1.1) : control.palette.highlight)
               : Qt.rgba(base.r, base.g, base.b, control.down ? 0.22 : control.hovered ? 0.15
                         : (control.flat && !control.checked) ? 0 : control.checked ? 0.2 : 0.09)
        opacity: control.enabled ? 1 : 0.5
        border.width: control.visualFocus ? 2 : (control.highlighted || control.flat ? 0 : 1)
        border.color: control.visualFocus ? control.palette.highlight : Qt.rgba(base.r, base.g, base.b, 0.08)
        Behavior on color { ColorAnimation { duration: 120 } }
    }
}
