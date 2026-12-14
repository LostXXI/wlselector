// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Número de WLEstilo: caja redondeada con «−» y «+» a los lados.
import QtQuick
import QtQuick.Templates as T

T.SpinBox {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset,
                            contentItem.implicitWidth + 2 * padding + up.implicitIndicatorWidth + down.implicitIndicatorWidth)
    implicitHeight: Math.max(implicitContentHeight + topPadding + bottomPadding, implicitBackgroundHeight,
                             up.implicitIndicatorHeight, down.implicitIndicatorHeight)
    padding: 6
    leftPadding: padding + (control.mirrored ? (up.indicator ? up.indicator.width : 0) : (down.indicator ? down.indicator.width : 0))
    rightPadding: padding + (control.mirrored ? (down.indicator ? down.indicator.width : 0) : (up.indicator ? up.indicator.width : 0))
    readonly property color base: palette.text

    validator: IntValidator {
        locale: control.locale.name
        bottom: Math.min(control.from, control.to)
        top: Math.max(control.from, control.to)
    }

    contentItem: TextInput {
        z: 2
        text: control.displayText
        font: control.font
        color: control.palette.text
        selectionColor: control.palette.highlight
        selectedTextColor: control.palette.highlightedText
        horizontalAlignment: Qt.AlignHCenter
        verticalAlignment: Qt.AlignVCenter
        readOnly: !control.editable
        validator: control.validator
        inputMethodHints: control.inputMethodHints
        clip: width < implicitWidth
        opacity: control.enabled ? 1 : 0.5
    }

    up.indicator: Rectangle {
        x: control.mirrored ? 3 : control.width - width - 3
        y: 3
        implicitWidth: 30
        implicitHeight: 30
        height: control.height - 6
        radius: 8
        color: Qt.rgba(control.base.r, control.base.g, control.base.b, control.up.pressed ? 0.2 : control.up.hovered ? 0.12 : 0)
        Text {
            anchors.centerIn: parent
            text: "+"
            font.pixelSize: 17
            color: control.palette.text
            opacity: control.up.indicator.enabled ? 0.9 : 0.3
        }
    }

    down.indicator: Rectangle {
        x: control.mirrored ? control.width - width - 3 : 3
        y: 3
        implicitWidth: 30
        implicitHeight: 30
        height: control.height - 6
        radius: 8
        color: Qt.rgba(control.base.r, control.base.g, control.base.b, control.down.pressed ? 0.2 : control.down.hovered ? 0.12 : 0)
        Text {
            anchors.centerIn: parent
            text: "−"
            font.pixelSize: 17
            color: control.palette.text
            opacity: control.down.indicator.enabled ? 0.9 : 0.3
        }
    }

    background: Rectangle {
        implicitWidth: 120
        implicitHeight: 36
        radius: 10
        color: Qt.rgba(control.base.r, control.base.g, control.base.b, 0.05)
        border.width: control.activeFocus ? 2 : 1
        border.color: control.activeFocus ? control.palette.highlight : Qt.rgba(control.base.r, control.base.g, control.base.b, 0.14)
        opacity: control.enabled ? 1 : 0.5
    }
}
