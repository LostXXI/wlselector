// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Opción de WLEstilo: círculo con un punto del color de acento.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl

T.RadioButton {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding,
                             implicitIndicatorHeight + topPadding + bottomPadding)
    padding: 6
    spacing: 10

    indicator: Rectangle {
        implicitWidth: 20
        implicitHeight: 20
        x: control.text ? (control.mirrored ? control.width - width - control.rightPadding : control.leftPadding)
                        : control.leftPadding + (control.availableWidth - width) / 2
        y: control.topPadding + (control.availableHeight - height) / 2
        radius: width / 2
        readonly property color base: control.palette.text
        color: Qt.rgba(base.r, base.g, base.b, control.hovered ? 0.12 : 0.06)
        border.width: control.checked ? 2 : (control.visualFocus ? 2 : 1.5)
        border.color: control.checked || control.visualFocus ? control.palette.highlight : Qt.rgba(base.r, base.g, base.b, 0.45)
        opacity: control.enabled ? 1 : 0.45
        Rectangle {
            anchors.centerIn: parent
            width: 10
            height: 10
            radius: 5
            color: control.palette.highlight
            visible: control.checked
        }
    }

    contentItem: CheckLabel {
        leftPadding: control.indicator && !control.mirrored ? control.indicator.width + control.spacing : 0
        rightPadding: control.indicator && control.mirrored ? control.indicator.width + control.spacing : 0
        text: control.text
        font: control.font
        color: control.palette.windowText
        opacity: control.enabled ? 1 : 0.5
    }
}
