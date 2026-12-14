// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Casilla de WLEstilo: cuadrado redondeado que se llena del color de acento al marcarla.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl

T.CheckBox {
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
        radius: 6
        readonly property bool on: control.checkState !== Qt.Unchecked
        readonly property color base: control.palette.text
        color: on ? control.palette.highlight : Qt.rgba(base.r, base.g, base.b, control.hovered ? 0.12 : 0.06)
        border.width: on ? 0 : (control.visualFocus ? 2 : 1.5)
        border.color: control.visualFocus ? control.palette.highlight : Qt.rgba(base.r, base.g, base.b, 0.45)
        opacity: control.enabled ? 1 : 0.45
        Canvas {                                   // la marca ✓ (o la raya si está a medias)
            id: mark
            anchors.fill: parent
            visible: parent.on
            property color ink: control.palette.highlightedText
            property int drawn: control.checkState     // el estado que hay dibujado
            onInkChanged: requestPaint()
            onDrawnChanged: requestPaint()
            onPaint: {
                const g = getContext("2d")
                g.reset()
                g.strokeStyle = ink
                g.lineWidth = 2.2
                g.lineCap = "round"
                g.lineJoin = "round"
                g.beginPath()
                if (drawn === Qt.PartiallyChecked) {
                    g.moveTo(width * 0.28, height / 2); g.lineTo(width * 0.72, height / 2)
                } else {
                    g.moveTo(width * 0.27, height * 0.52); g.lineTo(width * 0.44, height * 0.69); g.lineTo(width * 0.74, height * 0.33)
                }
                g.stroke()
            }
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
