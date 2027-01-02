// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Barra de desplazamiento de WLEstilo: fina y discreta; se ensancha al pasar el ratón.
import QtQuick
import QtQuick.Templates as T

T.ScrollBar {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, implicitContentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, implicitContentHeight + topPadding + bottomPadding)
    padding: 3
    visible: policy !== T.ScrollBar.AlwaysOff
    minimumSize: orientation === Qt.Horizontal ? height / width : width / height

    contentItem: Rectangle {
        implicitWidth: control.interactive ? 10 : 4
        implicitHeight: control.interactive ? 10 : 4
        radius: Math.min(width, height) / 2
        color: Qt.rgba(control.palette.text.r, control.palette.text.g, control.palette.text.b,
                       control.pressed ? 0.55 : control.hovered ? 0.42 : 0.26)
        opacity: control.policy === T.ScrollBar.AlwaysOn || control.size < 1.0 ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: 150 } }
    }
}
