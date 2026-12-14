// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Ventana emergente de WLEstilo: tarjeta redondeada; detrás de las modales, la ventana se oscurece.
import QtQuick
import QtQuick.Templates as T

T.Popup {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, contentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, contentHeight + topPadding + bottomPadding)
    padding: 12

    background: Rectangle {
        radius: 12
        color: control.palette.window
        border.width: 1
        border.color: Qt.rgba(control.palette.text.r, control.palette.text.g, control.palette.text.b, 0.14)
    }

    T.Overlay.modal: Rectangle { color: Qt.rgba(0, 0, 0, 0.5) }
    T.Overlay.modeless: Rectangle { color: Qt.rgba(0, 0, 0, 0.18) }
}
