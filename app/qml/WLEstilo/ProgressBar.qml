// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Barra de progreso de WLEstilo: redondeada, del color de acento; sin saber cuánto falta, un tramo que va y viene.
import QtQuick
import QtQuick.Templates as T

T.ProgressBar {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)

    contentItem: Item {
        implicitWidth: 160
        implicitHeight: 8
        clip: true
        Rectangle {
            id: bar
            height: parent.height
            radius: height / 2
            color: control.palette.highlight
            width: control.indeterminate ? parent.width * 0.3 : control.position * parent.width
            x: 0
            Behavior on width { enabled: !control.indeterminate; NumberAnimation { duration: 250; easing.type: Easing.OutCubic } }
            SequentialAnimation on x {
                running: control.indeterminate && control.visible
                loops: Animation.Infinite
                NumberAnimation { from: -bar.width; to: control.availableWidth; duration: 1300; easing.type: Easing.InOutQuad }
            }
        }
    }

    background: Rectangle {
        implicitWidth: 160
        implicitHeight: 8
        y: (control.height - height) / 2
        height: 8
        radius: 4
        color: Qt.rgba(control.palette.text.r, control.palette.text.g, control.palette.text.b, 0.14)
    }
}
