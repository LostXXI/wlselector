// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl

T.TabButton {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)
    padding: 7
    leftPadding: 14
    rightPadding: 14
    spacing: 6
    icon.width: 18
    icon.height: 18
    icon.color: checked ? palette.highlightedText : palette.windowText

    contentItem: IconLabel {
        spacing: control.spacing
        mirrored: control.mirrored
        display: control.display
        icon: control.icon
        text: control.text
        font: control.font
        color: control.checked ? control.palette.highlightedText : control.palette.windowText
        opacity: control.enabled ? 1 : 0.45
    }

    background: Rectangle {
        implicitHeight: 32
        radius: 9
        readonly property color base: control.palette.windowText
        color: control.checked ? control.palette.highlight : Qt.rgba(base.r, base.g, base.b, control.hovered ? 0.1 : 0)
        border.width: control.visualFocus ? 2 : 0
        border.color: control.palette.highlight
    }
}
