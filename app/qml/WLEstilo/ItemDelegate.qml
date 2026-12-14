// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Fila elegible de WLEstilo (barra lateral, listas): redondeada; la elegida, con el color de acento suave y una marca.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl

T.ItemDelegate {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding,
                             implicitIndicatorHeight + topPadding + bottomPadding)
    padding: 9
    leftPadding: 14
    rightPadding: 12
    spacing: 12
    icon.width: 20
    icon.height: 20
    icon.color: highlighted ? palette.highlight : palette.windowText

    contentItem: IconLabel {
        spacing: control.spacing
        mirrored: control.mirrored
        display: control.display
        alignment: control.display === IconLabel.IconOnly || control.display === IconLabel.TextUnderIcon ? Qt.AlignCenter : Qt.AlignLeft
        icon: control.icon
        text: control.text
        font.pointSize: control.font.pointSize
        font.family: control.font.family
        font.weight: control.highlighted ? Font.DemiBold : Font.Normal
        color: control.highlighted ? control.palette.highlight : control.palette.windowText
        opacity: control.enabled ? 1 : 0.45
    }

    background: Rectangle {
        implicitWidth: 100
        implicitHeight: 40
        radius: 10
        readonly property color base: control.highlighted ? control.palette.highlight : control.palette.windowText
        color: Qt.rgba(base.r, base.g, base.b, control.highlighted ? (control.hovered ? 0.2 : 0.15)
                                                                   : control.down ? 0.14 : control.hovered ? 0.08 : 0)
        border.width: control.visualFocus ? 2 : 0
        border.color: control.palette.highlight
        Rectangle {                                // marca a la izquierda de la elegida
            visible: control.highlighted
            width: 3
            height: parent.height * 0.5
            radius: 1.5
            anchors.verticalCenter: parent.verticalCenter
            x: 3
            color: control.palette.highlight
        }
    }
}
