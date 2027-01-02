// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Barra de herramientas de WLEstilo: del color de la ventana, sin bordes; el contenido decide sus separaciones.
import QtQuick
import QtQuick.Templates as T
import ".." as App

T.ToolBar {
    id: control
    implicitWidth: Math.max(implicitBackgroundWidth + leftInset + rightInset, contentWidth + leftPadding + rightPadding)
    implicitHeight: Math.max(implicitBackgroundHeight + topInset + bottomInset, contentHeight + topPadding + bottomPadding)
    padding: 8

    background: App.SkeuoSurface {
        implicitHeight: 48
        radius: 0
        body: control.palette.alternateBase
    }
}
