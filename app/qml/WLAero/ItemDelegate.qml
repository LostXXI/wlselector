// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Fila elegible de WLEstilo (barra lateral, listas): plana; la elegida, con el texto del color de acento.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl
import ".." as App

T.ItemDelegate {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding,
                             implicitIndicatorHeight + topPadding + bottomPadding)
    padding: 9
    leftPadding: 12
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

    background: App.SkeuoSurface {
        implicitWidth: 100
        implicitHeight: 40
        visible: control.highlighted || control.hovered || control.down || control.visualFocus
        body: control.palette.button
        recessed: control.highlighted || control.down
        glossy: true
        focusColor: control.visualFocus ? control.palette.highlight : "transparent"
    }
}
