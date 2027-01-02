// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Barra de progreso de WLEstilo: redondeada, del color de acento; sin saber cuánto falta, un tramo que va y viene.
import QtQuick
import QtQuick.Templates as T
import ".." as App

T.ProgressBar {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)

    contentItem: Item {
        implicitWidth: 160
        implicitHeight: 8
        clip: true
        App.SkeuoSurface {
            id: bar
            height: parent.height
            radius: 1
            body: control.palette.highlight
            glossy: true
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

    background: App.SkeuoSurface {
        implicitWidth: 160
        implicitHeight: 8
        y: (control.height - height) / 2
        height: 8
        radius: 1
        body: control.palette.base
        recessed: true
    }
}
