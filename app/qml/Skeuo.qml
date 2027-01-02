// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Placa «esqueumórfica» (inspirada en el tema SkeuoCord de Marda33): pieza de plástico brillante
// con degradado de dos tonos, bisel y sombra. Se usa para teclas, indicadores y etiquetas del HUD.
//   lit: true  → encendida (color de acento, p. ej. carrusel activo o «Actual»)
// En el diseño Dark Aero (wlAero) es una SkeuoSurface con brillo.
import QtQuick

Item {
    id: plate

    property bool lit: false
    property color base: wlAero ? "#272b30" : "#3a3a3a"  // cuerpo apagado (≈ toolbar oscuro de SkeuoCord: 88 → 29)
    property color litColor: wlAero ? "#7ed8c1" : "#39C5BB"  // cuerpo encendido
    property real radius: wlAero ? 5 : 6
    default property alias content: inner.data

    readonly property color body: lit ? litColor : base
    // Color de texto y sombra adecuados al cuerpo (texto claro sobre gris, oscuro sobre turquesa).
    readonly property color textColor: wlAero ? (lit ? "#0b211d" : "#f0f2f4") : (lit ? "#04201d" : "#f2f4f6")
    readonly property color textShadow: wlAero ? "transparent" : lit ? Qt.rgba(1, 1, 1, 0.45) : Qt.rgba(0, 0, 0, 0.7)

    SkeuoSurface {
        visible: wlAero
        anchors.fill: parent
        radius: plate.radius
        body: plate.body
        glossy: true
    }
    Sombra {                                 // sombra exterior: la pieza «flota» 1 px
        visible: !wlAero
        anchors.fill: shell
        radius: plate.radius
        offsetY: 1
        blur: 3
        color: Qt.rgba(0, 0, 0, 0.65)
    }
    Rectangle {
        id: shell
        visible: !wlAero
        anchors.fill: parent
        radius: plate.radius
        border.width: 1
        border.color: plate.lit ? Qt.darker(plate.litColor, 2.2) : "#727272"
        gradient: Gradient {                 // brillo de dos tonos: mitad superior clara, inferior oscura
            GradientStop { position: 0.0; color: Qt.lighter(plate.body, plate.lit ? 1.35 : 1.55) }
            GradientStop { position: 0.49; color: plate.body }
            GradientStop { position: 0.5; color: Qt.darker(plate.body, 1.3) }
            GradientStop { position: 1.0; color: Qt.darker(plate.body, plate.lit ? 1.7 : 2.6) }
        }
        Behavior on border.color { ColorAnimation { duration: 150 } }
    }
    Rectangle {                              // bisel interior (inset 1px negro al 60 %)
        visible: !wlAero
        anchors.fill: shell
        anchors.margins: 1
        radius: Math.max(0, plate.radius - 1)
        color: "transparent"
        border.width: 1
        border.color: Qt.rgba(0, 0, 0, 0.6)
    }
    Rectangle {                              // filo de luz en el borde superior
        visible: !wlAero
        anchors { left: shell.left; right: shell.right; top: shell.top
                  leftMargin: Math.max(3, plate.radius * 0.6); rightMargin: Math.max(3, plate.radius * 0.6); topMargin: 2 }
        height: 1
        color: Qt.rgba(1, 1, 1, plate.lit ? 0.6 : 0.3)
    }
    Item { id: inner; anchors.fill: parent }
}
