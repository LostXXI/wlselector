// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Ayuda emergente de WLEstilo: tarjeta oscura redondeada.
import QtQuick
import QtQuick.Templates as T

T.ToolTip {
    id: control
    x: parent ? (parent.width - implicitWidth) / 2 : 0
    y: -implicitHeight - 6
    implicitWidth: Math.min(440, Math.max(implicitBackgroundWidth + leftInset + rightInset, contentWidth + leftPadding + rightPadding))
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, contentHeight + topPadding + bottomPadding)
    margins: 8
    padding: 8
    leftPadding: 12
    rightPadding: 12
    closePolicy: T.Popup.CloseOnEscape | T.Popup.CloseOnPressOutsideParent | T.Popup.CloseOnReleaseOutsideParent
    delay: 500

    contentItem: Text {
        text: control.text
        font: control.font
        wrapMode: Text.Wrap
        color: "#f2f4f6"
    }

    background: Rectangle {
        radius: 8
        color: "#e6111418"
        border.width: 1
        border.color: Qt.rgba(1, 1, 1, 0.08)
    }
}
