// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Botón de herramienta de WLEstilo: sin fondo hasta pasar el ratón; redondo si solo tiene icono o un símbolo.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls.impl

T.ToolButton {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)
    padding: 6
    spacing: 6
    icon.width: 18
    icon.height: 18
    icon.color: checked || highlighted ? palette.highlight : palette.buttonText

    contentItem: IconLabel {
        spacing: control.spacing
        mirrored: control.mirrored
        display: control.display
        icon: control.icon
        text: control.text
        font: control.font
        color: control.checked || control.highlighted ? control.palette.highlight : control.palette.buttonText
        opacity: control.enabled ? 1 : 0.45
    }

    background: Rectangle {
        implicitWidth: 32
        implicitHeight: 32
        radius: Math.min(height / 2, 10)
        readonly property color base: control.palette.buttonText
        color: Qt.rgba(base.r, base.g, base.b, control.down ? 0.2 : control.hovered ? 0.12 : control.checked ? 0.1 : 0)
        border.width: control.visualFocus ? 2 : 0
        border.color: control.palette.highlight
        Behavior on color { ColorAnimation { duration: 120 } }
    }
}
