// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Acción principal en color de acento.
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
    leftPadding: text !== "" ? 14 : 10
    rightPadding: text !== "" ? 14 : 10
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

    background: App.SkeuoSurface {
        implicitWidth: 64
        implicitHeight: 36
        visible: control.highlighted || !control.flat || control.checked || control.hovered || control.visualFocus
        glossy: true
        recessed: control.down || control.checked
        body: {
            const base = control.highlighted ? control.palette.highlight : control.palette.button
            return control.hovered && !control.down ? Qt.lighter(base, 1.14) : base
        }
        focusColor: !control.visualFocus ? "transparent"
                  : control.highlighted ? control.palette.highlightedText : control.palette.highlight
        opacity: control.enabled ? 1 : 0.55
    }
}
