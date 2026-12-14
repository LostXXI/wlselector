// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Aviso destacado: icono, texto y, debajo, lo que se ponga dentro (p. ej. botones). Ámbar para limitaciones o problemas
// que el usuario debe conocer; «tint» y «icon» lo cambian (p. ej. el azul de Steam con el teléfono). El icono acompaña
// al color para que el aviso no dependa solo de él.
import QtQuick
import QtQuick.Controls.impl
import QtQuick.Layouts

Rectangle {
    id: aviso
    property alias text: avisoText.text
    property string icon: "aviso"                    // nombre de app/qml/iconos
    property color tint: "#f2a628"
    default property alias extra: column.data

    Layout.fillWidth: true
    implicitHeight: row.implicitHeight + 24
    radius: 12
    color: Qt.rgba(tint.r, tint.g, tint.b, 0.12)
    border.color: Qt.rgba(tint.r, tint.g, tint.b, 0.6)

    RowLayout {
        id: row
        anchors { fill: parent; margins: 12 }
        spacing: 12
        IconImage {
            Layout.alignment: Qt.AlignTop
            sourceSize: Qt.size(24, 24)
            source: Qt.resolvedUrl("iconos/" + aviso.icon + ".svg")
            color: aviso.tint
        }
        ColumnLayout {
            id: column
            Layout.fillWidth: true
            spacing: 8
            Texto { id: avisoText; visible: text !== "" }
        }
    }
}
