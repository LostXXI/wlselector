// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Fondo de la ventana: el fondo de pantalla actual (su miniatura), desenfocado y oscurecido, para que la ventana lo
// acompañe. Sin fondo conocido, solo el color de la ventana.
import QtQuick
import QtQuick.Effects

Rectangle {
    id: back
    property string source: ""                       // la miniatura del fondo actual
    property real veil: 0.78                         // cuánto se oscurece (0 = nada, 1 = solo el color de la ventana)
    color: palette.window

    Image {
        id: wall
        anchors.fill: parent
        source: back.source
        sourceSize.width: 640                        // es para desenfocar: no hace falta más
        fillMode: Image.PreserveAspectCrop
        asynchronous: true
        visible: false
    }
    MultiEffect {
        anchors.fill: parent
        source: wall
        visible: wall.status === Image.Ready
        blurEnabled: true
        blurMax: 48
        blur: 1
        saturation: 0.15
        opacity: visible ? 1 : 0
        Behavior on opacity { NumberAnimation { duration: 300 } }
    }
    Rectangle {
        anchors.fill: parent
        visible: wall.status === Image.Ready
        color: Qt.rgba(back.palette.window.r, back.palette.window.g, back.palette.window.b, back.veil)
    }
}
