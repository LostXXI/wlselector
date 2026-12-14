// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Ventana de diálogo de WLEstilo: tarjeta redondeada, título grande y botones abajo a la derecha.
import QtQuick
import QtQuick.Templates as T
import QtQuick.Controls

T.Dialog {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, contentWidth + leftPadding + rightPadding,
                            implicitHeaderWidth, implicitFooterWidth)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset,
                             contentHeight + topPadding + bottomPadding
                             + (implicitHeaderHeight > 0 ? implicitHeaderHeight + spacing : 0)
                             + (implicitFooterHeight > 0 ? implicitFooterHeight + spacing : 0))
    padding: 20
    topPadding: 8

    background: Rectangle {
        radius: 16
        color: control.palette.window
        border.width: 1
        border.color: Qt.rgba(control.palette.text.r, control.palette.text.g, control.palette.text.b, 0.12)
    }

    header: Label {
        text: control.title
        visible: control.title
        elide: Label.ElideRight
        font.bold: true
        font.pointSize: (Qt.application.font.pointSize > 0 ? Qt.application.font.pointSize : 10) * 1.3
        padding: 20
        bottomPadding: 8
        background: Item { }
    }

    footer: DialogButtonBox {
        visible: count > 0
    }

    T.Overlay.modal: Rectangle { color: Qt.rgba(0, 0, 0, 0.5) }
    T.Overlay.modeless: Rectangle { color: Qt.rgba(0, 0, 0, 0.18) }
}
