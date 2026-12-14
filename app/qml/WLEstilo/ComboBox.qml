// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Lista desplegable de WLEstilo: caja redondeada con una flecha; la lista se abre en una tarjeta con sombra.
pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls

T.ComboBox {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding,
                             implicitIndicatorHeight + topPadding + bottomPadding)
    leftPadding: 12
    rightPadding: 34
    implicitContentWidthPolicy: T.ComboBox.WidestTextWhenCompleted   // que se lea la opción más larga

    delegate: ItemDelegate {
        required property var model
        required property int index
        width: ListView.view.width
        text: model[control.textRole]
        font.weight: control.currentIndex === index ? Font.DemiBold : Font.Normal
        highlighted: control.highlightedIndex === index
        hoverEnabled: control.hoverEnabled
    }

    indicator: Canvas {
        x: control.width - width - 12
        y: control.topPadding + (control.availableHeight - height) / 2
        width: 10
        height: 6
        property color ink: control.palette.buttonText
        onInkChanged: requestPaint()
        opacity: control.enabled ? 0.8 : 0.35
        onPaint: {
            const g = getContext("2d")
            g.reset()
            g.strokeStyle = ink
            g.lineWidth = 1.8
            g.lineCap = "round"
            g.lineJoin = "round"
            g.beginPath()
            g.moveTo(1, 1); g.lineTo(width / 2, height - 1); g.lineTo(width - 1, 1)
            g.stroke()
        }
    }

    contentItem: T.TextField {
        leftPadding: 0
        rightPadding: 0
        text: control.editable ? control.editText : control.displayText
        enabled: control.editable
        autoScroll: control.editable
        readOnly: control.down
        inputMethodHints: control.inputMethodHints
        validator: control.validator
        selectByMouse: control.selectTextByMouse
        font: control.font
        color: control.palette.buttonText
        selectionColor: control.palette.highlight
        selectedTextColor: control.palette.highlightedText
        verticalAlignment: Text.AlignVCenter
        opacity: control.enabled ? 1 : 0.5
    }

    background: Rectangle {
        implicitWidth: 140
        implicitHeight: 36
        radius: 10
        readonly property color base: control.palette.buttonText
        color: Qt.rgba(base.r, base.g, base.b, control.down || control.popup.visible ? 0.16 : control.hovered ? 0.13 : 0.08)
        border.width: control.visualFocus || control.activeFocus && control.editable ? 2 : 1
        border.color: control.visualFocus || control.activeFocus && control.editable ? control.palette.highlight
                                                                                     : Qt.rgba(base.r, base.g, base.b, 0.08)
        opacity: control.enabled ? 1 : 0.5
    }

    popup: T.Popup {
        y: control.height + 4
        width: control.width
        height: Math.min(contentItem.implicitHeight + 12, control.Window.height - topMargin - bottomMargin)
        topMargin: 6
        bottomMargin: 6
        padding: 6

        contentItem: ListView {
            clip: true
            implicitHeight: contentHeight
            model: control.delegateModel
            currentIndex: control.highlightedIndex
            highlightMoveDuration: 0
            ScrollIndicator.vertical: ScrollIndicator { }
        }

        background: Rectangle {
            radius: 12
            color: control.palette.window
            border.width: 1
            border.color: Qt.rgba(control.palette.text.r, control.palette.text.g, control.palette.text.b, 0.14)
        }
    }
}
