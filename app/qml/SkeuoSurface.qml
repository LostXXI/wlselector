// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Plástico oscuro inspirado en SkeuoCord. El bisel se invierte en los controles hundidos.
import QtQuick

Rectangle {
    id: surface

    property color body: "#2c3036"
    property bool recessed: false
    property bool glossy: false
    property color focusColor: "transparent"
    readonly property bool focused: focusColor.a > 0
    readonly property bool bright: Math.max(body.r, body.g, body.b) > 0.65
    // Resplandor azul alrededor de las piezas en relieve (las hundidas no lo llevan).
    property real glow: recessed ? 0 : glossy ? 0.85 : 0.6
    property real glowBlur: glossy ? 12 : 16
    property color glowColor: "#3b8cff"
    property real glowSpread: glossy ? 1 : 2

    radius: 5
    border.width: focused ? 2 : 1
    border.color: focused ? focusColor : Qt.darker(body, 2.1)

    gradient: Gradient {
        GradientStop {
            position: 0
            color: surface.recessed ? Qt.darker(surface.body, 1.38)
                                   : Qt.tint(surface.body, Qt.rgba(1, 1, 1, surface.glossy ? 0.30 : 0.13))
        }
        GradientStop {
            position: surface.glossy ? 0.48 : 0.25
            color: surface.glossy && !surface.recessed
                   ? Qt.tint(surface.body, Qt.rgba(1, 1, 1, 0.10)) : surface.body
        }
        GradientStop {
            position: surface.glossy ? 0.50 : 0.75
            color: surface.glossy && !surface.recessed ? Qt.darker(surface.body, 1.12) : surface.body
        }
        GradientStop {
            position: 1
            color: surface.recessed ? Qt.tint(surface.body, Qt.rgba(1, 1, 1, 0.055))
                                   : Qt.darker(surface.body, surface.glossy && !surface.bright ? 1.62 : 1.28)
        }
    }

    Sombra {
        z: -1                                  // detrás de la pieza
        anchors.fill: parent
        visible: surface.glow > 0 && surface.width > 0
        radius: surface.radius
        blur: surface.glowBlur
        spread: surface.glowSpread
        color: Qt.rgba(surface.glowColor.r, surface.glowColor.g, surface.glowColor.b, surface.glow)
        Behavior on color { ColorAnimation { duration: 150 } }
    }

    Rectangle {
        anchors { left: parent.left; right: parent.right; top: parent.top }
        anchors.leftMargin: Math.max(2, surface.radius)
        anchors.rightMargin: anchors.leftMargin
        anchors.topMargin: surface.border.width
        height: 1
        color: surface.recessed ? "#50000000" : surface.glossy ? "#60ffffff" : "#2affffff"
        visible: height < surface.height && width > 0
    }

    Rectangle {
        anchors { left: parent.left; right: parent.right; bottom: parent.bottom }
        anchors.leftMargin: Math.max(2, surface.radius)
        anchors.rightMargin: anchors.leftMargin
        anchors.bottomMargin: surface.border.width
        height: 1
        color: surface.recessed ? "#30ffffff" : "#50000000"
        visible: height < surface.height && width > 0
    }
}
