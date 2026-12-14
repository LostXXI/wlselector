// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Filtro de una lista, como los de la barra de Skwd-wall: el nombre arriba («Orden») y lo elegido debajo («Populares»);
// al pulsarlo se abre la lista. Hace lo de un ComboBox: model (textos), currentIndex y la señal activated.
// Con el teclado: ↑/↓ cambian de opción; Enter o Espacio abren la lista.
pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

AbstractButton {
    id: opt
    property string label: ""
    property var model: []
    property int currentIndex: 0
    signal activated(int index)
    readonly property string currentText: opt.model[opt.currentIndex] !== undefined ? opt.model[opt.currentIndex] : ""

    function choose(i) {
        if (i < 0 || i >= opt.model.length || i === opt.currentIndex) return
        opt.currentIndex = i
        opt.activated(i)
    }

    focusPolicy: Qt.StrongFocus
    padding: 6
    leftPadding: 12
    rightPadding: 12
    implicitWidth: Math.max(texts.implicitWidth, win.em * 4) + leftPadding + rightPadding
    implicitHeight: texts.implicitHeight + topPadding + bottomPadding
    Accessible.role: Accessible.ComboBox
    Accessible.name: opt.label + ": " + opt.currentText
    Keys.onUpPressed: opt.choose(opt.currentIndex - 1)
    Keys.onDownPressed: opt.choose(opt.currentIndex + 1)
    onClicked: menu.popup(opt, 0, opt.height + 4)

    background: Rectangle {
        radius: 2
        readonly property color ink: opt.palette.text
        color: Qt.rgba(ink.r, ink.g, ink.b, opt.down || menu.visible ? 0.1 : opt.hovered ? 0.06 : 0)
        border.width: opt.visualFocus ? 2 : 0
        border.color: opt.palette.highlight
    }
    contentItem: ColumnLayout {
        id: texts
        spacing: 1
        RowLayout {
            spacing: 6
            Label { text: opt.label; font.weight: Font.DemiBold; color: opt.palette.text }
            Label { text: "▾"; color: opt.palette.text; opacity: 0.55 }
        }
        Label {
            text: opt.currentText
            color: opt.palette.text
            opacity: 0.68
            elide: Text.ElideRight
            Layout.maximumWidth: win.em * 12
        }
    }

    Menu {
        id: menu
        Instantiator {
            model: opt.model
            delegate: MenuItem {
                required property var modelData
                required property int index
                text: modelData
                checkable: true
                checked: index === opt.currentIndex
                onTriggered: opt.choose(index)
            }
            onObjectAdded: (i, item) => menu.insertItem(i, item)
            onObjectRemoved: (i, item) => menu.removeItem(item)
        }
    }
}
