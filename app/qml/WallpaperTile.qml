// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Tarjeta de la rejilla: miniatura 16:9, nombre, tipo/tamaño, «Aplicar» y favorito.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Item {
    id: tile

    required property var modelData
    required property int index
    property bool selected: false
    property bool isCurrentWallpaper: false
    property bool selecting: false   // modo «Seleccionar»: clic = marcar/desmarcar
    property bool picked: false

    signal applyRequested()
    signal favoriteToggled()
    signal clicked()
    signal contextMenuRequested(real x, real y)

    readonly property string thumbUrl: modelData.thumb
        ? "file://" + modelData.thumb + "?v=" + Bridge.thumbVersion : ""

    SkeuoSurface {                           // Dark Aero: la tarjeta de plástico, con un halo azul que crece con el ratón
        visible: wlAero
        anchors.fill: parent
        anchors.margins: 5
        radius: 6
        body: hover.hovered || tile.selected ? Qt.lighter(palette.alternateBase, 1.18) : palette.alternateBase
        focusColor: tile.selected || tile.picked ? palette.highlight : "transparent"
        glow: hover.hovered || tile.selected ? 0.42 : 0.2
        glowBlur: hover.hovered || tile.selected ? 16 : 12
        glowSpread: 0
    }
    Rectangle {                              // la tarjeta: recta y con borde fino; se ilumina al pasar el ratón y al elegirla
        visible: !wlAero
        anchors.fill: parent
        anchors.margins: 5
        radius: 2
        color: tile.picked ? Qt.rgba(palette.highlight.r, palette.highlight.g, palette.highlight.b, 0.22)
             : tile.selected ? Qt.rgba(palette.highlight.r, palette.highlight.g, palette.highlight.b, 0.1)
             : Qt.rgba(palette.text.r, palette.text.g, palette.text.b, hover.hovered ? 0.07 : 0.03)
        border.width: tile.selected || tile.picked ? 2 : 1
        border.color: tile.selected || tile.picked ? palette.highlight
                    : Qt.rgba(palette.text.r, palette.text.g, palette.text.b, hover.hovered ? 0.3 : 0.12)
    }

    HoverHandler { id: hover }

    MouseArea {
        anchors.fill: parent
        acceptedButtons: Qt.LeftButton | Qt.RightButton
        onClicked: (m) => {
            tile.clicked()
            if (m.button === Qt.RightButton) tile.contextMenuRequested(m.x, m.y)
        }
        onDoubleClicked: (m) => { if (m.button === Qt.LeftButton && !tile.selecting) tile.applyRequested() }
    }

    ColumnLayout {
        anchors.fill: parent
        anchors.margins: 15
        spacing: 6

        Item {                               // miniatura
            Layout.fillWidth: true
            Layout.preferredHeight: width * 9 / 16

            Rectangle {
                anchors.fill: parent
                color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.08)
                visible: img.status !== Image.Ready
                Texto {
                    anchors.centerIn: parent
                    width: parent.width - 16
                    horizontalAlignment: Text.AlignHCenter
                    text: tile.modelData.missing ? Tr.t("Archivo no encontrado")
                        : tile.thumbUrl === "" ? Tr.t("Generando miniatura…") : ""
                    opacity: 0.7
                }
            }
            Miniatura {
                id: img
                anchors.fill: parent
                radius: 0
                source: tile.thumbUrl
                sourceSize.width: 480
                opacity: tile.modelData.missing ? 0.4 : 1
            }
            Rectangle {                      // Dark Aero: filo oscuro alrededor de la miniatura
                visible: wlAero
                anchors.fill: parent
                color: "transparent"
                border.width: 1
                border.color: "#a6000000"
            }
            Row {                            // etiquetas sobre la miniatura
                anchors { left: parent.left; top: parent.top; margins: 8 }
                spacing: 6
                Rectangle {
                    visible: tile.modelData.kind === "video" || tile.modelData.kind === "scene"
                    height: vlabel.implicitHeight + 6; width: vlabel.implicitWidth + 14
                    color: Qt.rgba(0, 0, 0, 0.72)
                    border.width: 1
                    border.color: Qt.rgba(1, 1, 1, 0.35)
                    Texto { id: vlabel; anchors.centerIn: parent; text: tile.modelData.kind === "scene" ? Tr.t("✦ Escena") : Tr.t("▶ Vídeo"); color: "white"; size: 0.9 }
                }
                Rectangle {
                    visible: tile.isCurrentWallpaper
                    height: alabel.implicitHeight + 6; width: alabel.implicitWidth + 14
                    color: wlAero ? "transparent" : palette.highlight
                    SkeuoSurface { visible: wlAero; anchors.fill: parent; body: palette.highlight; glossy: true; glow: 0 }
                    Texto { id: alabel; anchors.centerIn: parent; text: wlAero ? Tr.t("✓ Actual") : Tr.t("◆ Actual"); color: palette.highlightedText; size: 0.9; font.weight: Font.DemiBold }
                }
            }
            Rectangle {                      // casilla del modo «Seleccionar»
                visible: tile.selecting
                anchors { right: parent.right; top: parent.top; margins: 8 }
                width: 28; height: 28; radius: 2
                color: tile.picked ? palette.highlight : Qt.rgba(0, 0, 0, 0.55)
                border.width: 2
                border.color: tile.picked ? palette.highlight : "white"
                Label { anchors.centerIn: parent; text: "✓"; color: "white"; font.pixelSize: 17; font.bold: true; visible: tile.picked }
            }
        }

        Texto {
            text: tile.modelData.name
            wrapMode: Text.NoWrap         // una sola línea: todas las tarjetas miden lo mismo
            elide: Text.ElideRight
            size: wlAero ? 1.04 : 1.05
            font.weight: wlAero ? Font.DemiBold : Font.Normal
            ToolTip.visible: nameHover.hovered && truncated
            ToolTip.text: tile.modelData.name
            HoverHandler { id: nameHover }
        }
        Texto {
            text: ({ video: Tr.t("Vídeo"), scene: Tr.t("Escena de Wallpaper Engine") }[tile.modelData.kind] || Tr.t("Imagen"))
                  + (tile.modelData.size ? " · " + Bridge.formatSize(tile.modelData.size) : "")
            opacity: 0.7
            size: 0.9
            wrapMode: Text.NoWrap
            elide: Text.ElideRight
        }
        // Acciones: «Aplicar» a la izquierda; «Ajustar» y favorito a la derecha, todos del mismo alto.
        RowLayout {
            Layout.fillWidth: true
            Layout.topMargin: 2
            spacing: 4
            Button {
                Layout.preferredWidth: Math.max(implicitWidth, 96)
                text: tile.isCurrentWallpaper ? Tr.t("Aplicado") : Tr.t("Aplicar")
                highlighted: !tile.isCurrentWallpaper && hover.hovered && enabled
                enabled: !tile.isCurrentWallpaper && !tile.modelData.missing && !Bridge.busy
                focusPolicy: Qt.NoFocus      // el teclado lo maneja la rejilla
                onClicked: tile.applyRequested()
            }
            Item { Layout.fillWidth: true }
            ToolButton {
                // Escenas: sus opciones (colores, capas…) con vista previa.
                visible: tile.modelData.kind === "scene" && !tile.modelData.missing
                text: Tr.t("Opciones")
                Layout.preferredHeight: Math.max(34, implicitHeight)
                focusPolicy: Qt.NoFocus
                ToolTip.visible: hovered
                ToolTip.text: Tr.t("Las opciones que deja cambiar el autor de la escena, con vista previa")
                Accessible.name: Tr.t("Ajustar escena")
                onClicked: Bridge.openScene(tile.modelData.id, tile.modelData.path, tile.modelData.name)
            }
            ToolButton {
                // Abre la ventana «Ajustar» (vista previa, mover, escala, relleno).
                visible: (tile.modelData.kind === "static" || tile.modelData.kind === "video") && !tile.modelData.missing
                text: Tr.t("Ajustar")
                Layout.preferredHeight: Math.max(34, implicitHeight)
                enabled: !Bridge.taskActive
                focusPolicy: Qt.NoFocus
                ToolTip.visible: hovered
                ToolTip.text: Tr.t("Encuadrar en tu pantalla (") + Bridge.fitSizeText() + Tr.t(") con vista previa: mover, escala y relleno")
                Accessible.name: Tr.t("Ajustar a mi pantalla")
                onClicked: Bridge.openAdjust(tile.modelData.path, tile.modelData.name)
            }
            ToolButton {
                text: tile.modelData.favorite ? "★" : "☆"
                font.pointSize: (Qt.application.font.pointSize > 0 ? Qt.application.font.pointSize : 10) * 1.35
                Layout.preferredHeight: Math.max(34, implicitHeight)
                Layout.preferredWidth: Math.max(34, win.em * 1.6)
                focusPolicy: Qt.NoFocus
                ToolTip.visible: hovered
                ToolTip.text: tile.modelData.favorite ? Tr.t("Quitar de favoritos (F)") : Tr.t("Marcar como favorito (F)")
                Accessible.name: ToolTip.text
                onClicked: tile.favoriteToggled()
            }
        }
        Item { Layout.fillHeight: true }
    }
}
