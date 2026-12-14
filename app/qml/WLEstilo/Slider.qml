// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Deslizador de WLEstilo: pista fina con la parte recorrida del color de acento y una bolita.
import QtQuick
import QtQuick.Templates as T

T.Slider {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitHandleWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitHandleHeight + topPadding + bottomPadding)
    padding: 6
    readonly property bool flat: orientation === Qt.Horizontal  // «horizontal» ya existe en Slider

    handle: Rectangle {
        x: control.leftPadding + (control.flat ? control.visualPosition * (control.availableWidth - width) : (control.availableWidth - width) / 2)
        y: control.topPadding + (control.flat ? (control.availableHeight - height) / 2 : control.visualPosition * (control.availableHeight - height))
        implicitWidth: 18
        implicitHeight: 18
        radius: 9
        color: control.pressed ? Qt.lighter(control.palette.highlight, 1.2) : control.palette.highlight
        border.width: control.visualFocus ? 3 : 2
        border.color: control.visualFocus ? control.palette.text : control.palette.window
        opacity: control.enabled ? 1 : 0.5
        scale: control.pressed || control.hovered ? 1.12 : 1
        Behavior on scale { NumberAnimation { duration: 100 } }
    }

    background: Item {
        x: control.leftPadding + (control.flat ? 0 : (control.availableWidth - width) / 2)
        y: control.topPadding + (control.flat ? (control.availableHeight - height) / 2 : 0)
        implicitWidth: control.flat ? 160 : 4
        implicitHeight: control.flat ? 4 : 160
        width: control.flat ? control.availableWidth : implicitWidth
        height: control.flat ? implicitHeight : control.availableHeight
        opacity: control.enabled ? 1 : 0.5
        Rectangle {
            anchors.fill: parent
            radius: 2
            color: Qt.rgba(control.palette.text.r, control.palette.text.g, control.palette.text.b, 0.18)
        }
        Rectangle {
            radius: 2
            color: control.palette.highlight
            y: control.flat ? 0 : control.visualPosition * parent.height
            width: control.flat ? control.position * parent.width : parent.width
            height: control.flat ? parent.height : control.position * parent.height
        }
    }
}
