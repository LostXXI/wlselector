// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Forma de los botones y filtros: un rectángulo con las puntas izquierda y derecha en pico (hexágono alargado), con
// relleno y borde fino. Se dibuja con Canvas: no necesita módulos de Qt aparte.
import QtQuick

Canvas {
    id: hex
    property color fill: "transparent"
    property color stroke: "transparent"
    property real strokeWidth: 1
    property real cut: height * 0.32                 // cuánto entra cada pico

    onFillChanged: requestPaint()
    onStrokeChanged: requestPaint()
    onStrokeWidthChanged: requestPaint()
    onCutChanged: requestPaint()
    onWidthChanged: requestPaint()
    onHeightChanged: requestPaint()

    onPaint: {
        const c = getContext("2d")
        c.reset()
        const s = strokeWidth / 2, w = width, h = height, k = Math.min(cut, w / 2)
        c.beginPath()
        c.moveTo(k, s)
        c.lineTo(w - k, s)
        c.lineTo(w - s, h / 2)
        c.lineTo(w - k, h - s)
        c.lineTo(k, h - s)
        c.lineTo(s, h / 2)
        c.closePath()
        if (fill.a > 0) {
            c.fillStyle = fill
            c.fill()
        }
        if (stroke.a > 0 && strokeWidth > 0) {
            c.lineWidth = strokeWidth
            c.strokeStyle = stroke
            c.stroke()
        }
    }
}
