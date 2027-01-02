// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Ajustes: solo opciones que funcionan hoy.
// Distribución como la de Skwd-wall: a la izquierda las secciones (rombo en la elegida, unidas por una línea fina); a la
// derecha, en un panel con borde fino, solo la sección elegida. Con poco sitio, las secciones van arriba como filtros.
// Las secciones de un grupo («Wallpapers»: Escenas y Vídeo) salen debajo de su nombre al abrirlo.
pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Dialogs

GridLayout {
    id: page
    columns: win.narrow ? 1 : 2
    columnSpacing: 18
    rowSpacing: 10
    property var sections: []                   // las secciones (Seccion), en orden
    property real chosen: -1                    // el orden de la elegida (-1 = la primera); no el título, que cambia con el idioma
    readonly property var shown: sections.filter(s => s.available)
    readonly property var current: shown.find(s => s.order === chosen) || shown[0] || null
    property string openGroup: ""               // el grupo abierto en la lista (también lo está el de la elegida)
    // Lo que sale en la lista: las secciones sueltas y, por cada grupo, su nombre y, si está abierto, sus secciones.
    readonly property var entries: {
        const out = []
        const seen = {}
        for (const s of shown) {
            if (s.group === "") {
                out.push({ section: s, group: "", child: false })
            } else if (!seen[s.group]) {
                seen[s.group] = true
                out.push({ section: s, group: s.group, child: false })
                const open = openGroup === s.group || (current !== null && current.group === s.group)
                if (open)
                    for (const c of shown.filter(x => x.group === s.group))
                        out.push({ section: c, group: "", child: true })
            }
        }
        return out
    }
    // Un clic en la lista: una sección se elige; un grupo se abre con su primera sección (o se cierra).
    function pick(entry) {
        if (entry.group === "") {
            chosen = entry.section.order
            if (!entry.child)
                openGroup = ""
        } else if (current !== null && current.group === entry.group) {
            openGroup = ""
            chosen = shown.find(s => s.group === "").order
        } else {
            openGroup = entry.group
            chosen = entry.section.order
        }
    }
    onCurrentChanged: scroll.contentItem.contentY = 0
    readonly property bool videoDesktop: Bridge.backend === "plasma" || Bridge.backend === "mate"
                                         || Bridge.backend === "niri" || Bridge.backend === "wlroots" || Bridge.otherX11 || Bridge.gnomeLike
    readonly property bool ownIcons: Bridge.backend === "wlroots" || Bridge.backend === "mate" || Bridge.otherX11
    // Escritorios cuyos iconos quedan debajo del vídeo
    readonly property bool iconsCovered: Bridge.backend === "mate" || Bridge.backend === "xfce" || Bridge.backend === "lxqt"

    // Una sección: solo se ve la elegida. corto: el nombre en la lista (si el título es largo).
    component Seccion: ColumnLayout {
        id: seccion
        property string title
        property string corto: ""
        property real order
        property bool available: true
        property string group: ""               // el grupo en que sale en la lista («Wallpapers»)
        visible: available && page.current === seccion
        Layout.fillWidth: true
        spacing: 8
        Component.onCompleted: page.sections = page.sections.concat([seccion]).sort((x, y) => x.order - y.order)
    }
    component Hint: Texto {
        opacity: 0.75
    }
    // Un apartado dentro de una sección (en Biblioteca: Miniaturas, Colores, Idioma).
    component Sub: ColumnLayout {
        id: sub
        property string text
        Layout.fillWidth: true
        Layout.topMargin: 18
        spacing: 8
        Rectangle { Layout.fillWidth: true; height: 1; color: win.hairline }
        Texto { text: sub.text; size: 1.15; font.weight: Font.Bold }
    }
    component KeyCap: Rectangle {
        property alias text: keyText.text
        radius: 2
        implicitWidth: keyText.implicitWidth + 16
        implicitHeight: keyText.implicitHeight + 8
        color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.1)
        border.color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.25)
        Label { id: keyText; anchors.centerIn: parent; font.weight: Font.DemiBold }
    }
    // Controles en fila, que pasan a la línea siguiente si no caben.
    component Line: Flow {
        Layout.fillWidth: true
        spacing: 10
    }
    component InLine: Label {                // texto centrado con los botones de su fila
        property Item beside
        width: Math.min(implicitWidth, parent.width)
        height: Math.max(implicitHeight, beside ? beside.height : 0)
        verticalAlignment: Text.AlignVCenter
        wrapMode: Text.Wrap
    }
    component PathLabel: TextField {
        Layout.fillWidth: true
        readOnly: true
        selectByMouse: true
    }

    Flow {                                      // con poco sitio: las secciones arriba
        visible: win.narrow
        Layout.fillWidth: true
        spacing: 6
        Repeater {
            model: page.entries
            FilterChip {
                id: sectionChip
                required property var modelData
                readonly property var s: modelData.section
                text: modelData.group !== "" ? modelData.group + (page.current && page.current.group === modelData.group ? " ▾" : " ▸")
                                             : (modelData.child ? "· " : "") + (s.corto || s.title)
                checked: modelData.group !== "" ? page.current !== null && page.current.group === modelData.group : page.current === s
                onClicked: page.pick(modelData)
            }
        }
    }

    Item {                                      // la lista de secciones, unidas por una línea fina
        visible: !win.narrow
        Layout.alignment: Qt.AlignTop
        Layout.preferredWidth: win.em * 12
        Layout.topMargin: 6
        implicitHeight: sectionList.implicitHeight
        Rectangle {
            visible: !wlAero                    // Dark Aero va sin la línea
            x: 5
            width: 1
            anchors { top: parent.top; bottom: parent.bottom; topMargin: 14; bottomMargin: 14 }
            color: win.hairline
        }
        ColumnLayout {
            id: sectionList
            anchors { left: parent.left; right: parent.right }
            spacing: 0
            Repeater {
                model: page.entries
                ItemDelegate {
                    id: sectionItem
                    required property var modelData
                    readonly property var s: modelData.section
                    readonly property bool isGroup: modelData.group !== ""
                    readonly property bool groupOpen: isGroup && (page.openGroup === modelData.group
                                                                  || (page.current !== null && page.current.group === modelData.group))
                    Layout.fillWidth: true
                    leftPadding: modelData.child ? win.em * 2.2 : undefined
                    text: isGroup ? modelData.group + (groupOpen ? "  ▾" : "  ▸") : (s.corto || s.title)
                    highlighted: !isGroup && page.current === s
                    onClicked: page.pick(modelData)
                    Accessible.name: isGroup ? modelData.group + (groupOpen ? Tr.t(" (abierto)") : Tr.t(" (cerrado)")) : text
                }
            }
        }
    }

    Rectangle {                                 // el panel de la sección elegida
        Layout.fillWidth: true
        Layout.fillHeight: true
        radius: 2
        color: wlAero ? "transparent" : Qt.rgba(0, 0, 0, 0.18)   // Dark Aero: sin panel
        border.width: wlAero ? 0 : 1
        border.color: win.hairline

        ScrollView {
            id: scroll
            anchors.fill: parent
            anchors.margins: 1
            contentWidth: availableWidth
            clip: true

            ColumnLayout {
                x: win.narrow ? 12 : 24
                width: Math.min(scroll.availableWidth - 2 * x, 860)
                spacing: 8

                RowLayout {                    // el título de la sección, con su rombo
                    Layout.topMargin: 16
                    spacing: 12
                    Rectangle { visible: !wlAero; width: 8; height: 8; rotation: 45; color: palette.highlight }
                    Texto { text: page.current ? page.current.title : ""; size: 1.45; font.weight: Font.Bold }
                }
                Rectangle {
                    Layout.fillWidth: true
                    Layout.bottomMargin: 6
                    height: 1
                    color: win.hairline
                }

                Seccion {
                    title: Tr.t("Steam y Wallpaper Engine"); corto: Tr.t("Steam"); order: 0
                    Hint {
                        text: Tr.t("Para los fondos del Workshop de Wallpaper Engine. Hace falta una cuenta de Steam que tenga Wallpaper Engine, ")
                              + Tr.t("pero no hay que abrirlo: WLSelector usa SteamCMD, el descargador oficial de Valve.")
                    }
                    TarjetaSteam { always: true }
                    Casilla {
                        text: Tr.t("Mostrar los pasos de Steam arriba de la ventana hasta terminarlos")
                        checked: !Bridge.steamHidden
                        onToggled: Bridge.setSteamHidden(!checked)
                    }
                    RowLayout {
                        spacing: 8
                        Button {
                            visible: Bridge.steam.loggedIn === true
                            text: Tr.t("Cambiar de cuenta")
                            onClicked: steamLoginDialog.begin()
                        }
                        Button {
                            visible: Bridge.steam.engineSource === "own" && Bridge.engineJob.running !== true
                            text: Tr.t("Borrar Wallpaper Engine (") + Bridge.steam.engineMB + Tr.t(" MB)")
                            onClicked: removeEngineDialog.open()
                        }
                    }

                    // Wallpaper Engine que ya está en el equipo: el del cliente de Steam o una carpeta elegida.
                    Texto { text: Tr.t("Wallpaper Engine en tu equipo"); font.weight: Font.DemiBold; Layout.topMargin: 10 }
                    Hint {
                        text: Bridge.steam.engineSource === "steam"
                              ? Tr.t("Encontrado en tu Steam: ") + Bridge.steam.engineDir + Tr.t(". Las escenas usan sus archivos; WLSelector no los copia ni los cambia.")
                              : Bridge.steam.engineSource === "custom"
                              ? Tr.t("Las escenas usan el de esta carpeta: ") + Bridge.steam.engineDir + Tr.t(". WLSelector no copia ni cambia sus archivos.")
                              : Bridge.steam.engineSource === "own"
                              ? Tr.t("Las escenas usan el que instaló WLSelector. Si ya lo tienes instalado en otro sitio, puedes elegir su carpeta.")
                              : Tr.t("No se encontró: ni en tu Steam ni instalado por WLSelector. Si lo tienes en otra carpeta (otro disco, por ejemplo), elígela.")
                    }
                    RowLayout {
                        spacing: 8
                        Button {
                            text: Tr.t("Elegir la carpeta de Wallpaper Engine…")
                            icon.name: "folder-open"
                            onClicked: engineFolderDialog.open()
                            FolderDialog {
                                id: engineFolderDialog
                                title: Tr.t("La carpeta de Wallpaper Engine (la que tiene assets dentro)")
                                onAccepted: Bridge.setEngineFolder(String(selectedFolder))
                            }
                        }
                        Button {
                            visible: Bridge.steam.engineSource === "custom"
                            text: Tr.t("Buscarlo solo")
                            onClicked: Bridge.setEngineFolder("")
                        }
                    }
                    Repeater {
                        // Carpetas de fondos que ya hay en el equipo y no están en la biblioteca.
                        model: (Bridge.steam.engineFolders || []).filter(f => !Bridge.libraryFolders.some(l => l.path === f.path))
                        delegate: RowLayout {
                            required property var modelData
                            Layout.fillWidth: true
                            spacing: 8
                            Hint {
                                Layout.fillWidth: true
                                text: (modelData.kind === "projects" ? Tr.t("Tus proyectos de Wallpaper Engine: ")
                                                                     : Tr.t("Tus fondos del Workshop en Steam: ")) + modelData.path
                            }
                            Button {
                                text: Tr.t("Añadir a la biblioteca")
                                icon.name: "list-add"
                                onClicked: Bridge.importPaths([modelData.path])
                            }
                        }
                    }
                    Dialogo {
                        id: removeEngineDialog
                        wanted: 460
                        title: Tr.t("¿Borrar Wallpaper Engine?")
                        Texto {
                            text: Tr.t("Las escenas dejarán de poder dibujarse hasta que lo vuelvas a instalar (otra descarga de unos 780 MB). ")
                                  + Tr.t("Los vídeos y las escenas que ya grabaste como vídeo siguen funcionando.")
                        }
                        footer: DialogButtonBox {
                            Button { text: Tr.t("Cancelar"); DialogButtonBox.buttonRole: DialogButtonBox.RejectRole }
                            Button { text: Tr.t("Borrar"); DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole }
                        }
                        onAccepted: Bridge.removeEngine()
                    }
                    Casilla {
                        text: Tr.t("Permitir contenido para adultos (Questionable y Mature)")
                        checked: Bridge.steam.adult === true
                        onToggled: {
                            if (checked) {
                                checked = Qt.binding(() => Bridge.steam.adult === true)   // se marca solo si se confirma la edad
                                adultDialog.ask(null)
                            } else Bridge.setSteamAdult(false)
                        }
                    }
                    Hint {
                        text: Tr.t("Desactivado al principio, como en Steam. Mientras esté desactivado, esos fondos no se descargan y su ")
                              + Tr.t("vista previa no se muestra. Solo afecta al Workshop de Steam: Wallhaven y yande.re siguen mostrando solo contenido apto para todos.")
                    }

                    // Clave de la API de Steam de cada usuario (opcional): WLSelector no trae ninguna.
                    Texto { text: Tr.t("Tu clave de la API de Steam (opcional)"); font.weight: Font.DemiBold; Layout.topMargin: 10 }
                    Hint {
                        text: Bridge.steam.apiKey
                              ? Tr.t("Guardada (") + Bridge.steam.apiKey + Tr.t("): el Workshop se busca con la API oficial de Steam. Si algún día falla, se busca en la página pública y te avisa.")
                              : Tr.t("Sin clave, WLSelector busca en la página pública del Workshop, como siempre. Con tu propia clave busca en la API ")
                                + Tr.t("oficial de Steam, que no depende de cómo dibuje Valve su página. Es gratis y solo sirve para buscar: para descargar ")
                                + Tr.t("sigue haciendo falta tu sesión de Steam.")
                    }
                    ColumnLayout {
                        visible: !Bridge.steam.apiKey
                        Layout.fillWidth: true
                        spacing: 8
                        Texto {
                            textFormat: Text.StyledText
                            onLinkActivated: link => Qt.openUrlExternally(link)
                            text: Tr.t("<b>Cómo conseguirla</b> (un minuto):<br>")
                                  + Tr.t("1. Abre <a href=\"https://steamcommunity.com/dev/apikey\">steamcommunity.com/dev/apikey</a> e inicia sesión con tu cuenta de Steam.<br>")
                                  + Tr.t("2. En «Domain Name» escribe cualquier nombre (por ejemplo, wlselector), marca la casilla de las condiciones y pulsa «Register».")
                        }
                        Image {
                            source: "imagenes/clave-steam-1.png"
                            Layout.preferredWidth: Math.min(implicitWidth, parent.width)
                            Layout.preferredHeight: implicitHeight * Layout.preferredWidth / Math.max(1, implicitWidth)
                            fillMode: Image.PreserveAspectFit
                            smooth: true
                        }
                        Texto {
                            text: Tr.t("3. Copia la clave que aparece junto a «Key» (32 letras y números) y pégala abajo. No la compartas con nadie: ")
                                  + Tr.t("va unida a tu cuenta. Si un día quieres anularla, «Revoke My Steam Web API Key» en esa misma página.")
                        }
                        Image {
                            source: "imagenes/clave-steam-2.png"
                            Layout.preferredWidth: Math.min(implicitWidth, parent.width)
                            Layout.preferredHeight: implicitHeight * Layout.preferredWidth / Math.max(1, implicitWidth)
                            fillMode: Image.PreserveAspectFit
                            smooth: true
                        }
                        RowLayout {
                            Layout.fillWidth: true
                            spacing: 8
                            TextField {
                                id: apiKeyField
                                Layout.fillWidth: true
                                placeholderText: Tr.t("Ingrese aquí su API key")
                                echoMode: TextInput.Password
                                inputMethodHints: Qt.ImhSensitiveData | Qt.ImhNoPredictiveText | Qt.ImhNoAutoUppercase
                                enabled: !Bridge.steamKeyBusy
                                onAccepted: if (text.trim() !== "") Bridge.setSteamApiKey(text)
                            }
                            Button {
                                text: Bridge.steamKeyBusy ? Tr.t("Probando…") : Tr.t("Probar y guardar")
                                highlighted: true
                                enabled: !Bridge.steamKeyBusy && apiKeyField.text.trim() !== ""
                                onClicked: Bridge.setSteamApiKey(apiKeyField.text)
                            }
                        }
                        Texto {
                            visible: Bridge.steamKeyError !== ""
                            color: "#e0575e"
                            text: "⚠ " + Bridge.steamKeyError
                        }
                    }
                    Button {
                        visible: !!Bridge.steam.apiKey
                        text: Tr.t("Quitar la clave")
                        icon.name: "edit-delete"
                        onClicked: { apiKeyField.text = ""; Bridge.removeSteamApiKey() }
                    }
                }

                Seccion {
                    title: Tr.t("Biblioteca"); order: 0.3
                    Hint { text: Tr.t("WLSelector indexa los archivos en su ubicación original: no los copia ni los modifica. Quitar un fondo o una carpeta de la biblioteca no borra los archivos.") }
                    Sub { text: Tr.t("Colores del sistema") }
                    Casilla {
                        id: colorsBox
                        text: Tr.t("Colores del sistema según el fondo")
                        checked: Bridge.colors.on === true
                        enabled: checked || !(Bridge.colors.needed || Bridge.colors.busy)
                        onToggled: Bridge.setColors(checked, Bridge.colors.folders !== false, Bridge.colors.tone || "auto")
                        Component.onCompleted: Bridge.loadColors()
                    }
                    Hint {
                        text: Bridge.backend === "plasma"
                              ? Tr.t("Al cambiar de fondo, WLSelector pone como color de énfasis de Plasma el color principal de la imagen (en un vídeo, de un ")
                                + Tr.t("fotograma). Al desactivarlo vuelve el que tenías.")
                              : Tr.t("Al cambiar de fondo, los programas GTK toman los colores de la imagen (en un vídeo, de un fotograma). ")
                                + Tr.t("Al desactivarlo vuelven tu tema y tus iconos. ")
                                + (Bridge.backend === "x11" ? Tr.t("Los programas abiertos lo muestran al volver a abrirlos.") : Tr.t("Los de GTK 4 lo muestran al volver a abrirlos."))
                    }
                    Hint { visible: !!Bridge.colors.busy; text: Tr.t(Bridge.colors.busy || "") + "." }
                    Hint {
                        visible: !!Bridge.colors.needed
                        text: Tr.t("Para usarlo instala estos paquetes:  ") + (Bridge.colors.needed || "")
                    }
                    Casilla {
                        visible: Bridge.backend !== "plasma"
                        text: Tr.t("También las carpetas (iconos Papirus)")
                        checked: Bridge.colors.folders !== false && !Bridge.colors.optional
                        enabled: colorsBox.checked && !Bridge.colors.optional
                        onToggled: Bridge.setColors(true, checked, Bridge.colors.tone || "auto")
                    }
                    Hint {
                        visible: Bridge.backend !== "plasma" && !!Bridge.colors.optional
                        text: Tr.t("Para el color de las carpetas instala:  ") + (Bridge.colors.optional || "")
                    }
                    Line {
                        visible: Bridge.backend !== "plasma"
                        enabled: colorsBox.checked
                        InLine { text: Tr.t("Tono:"); beside: toneBox }
                        ComboBox {
                            id: toneBox
                            readonly property var values: ["auto", "dark", "light"]
                            model: [Tr.t("Como tu tema"), Tr.t("Oscuro"), Tr.t("Claro")]
                            currentIndex: Math.max(0, values.indexOf(Bridge.colors.tone))
                            onActivated: (i) => Bridge.setColors(true, Bridge.colors.folders !== false, values[i])
                            Accessible.name: Tr.t("Tono de los colores")
                        }
                    }
                    // El nombre de cada idioma, en ese idioma: así lo encuentra quien no entiende el que está puesto.
                    Sub { text: Tr.t("Idioma") + (Tr.lang === "en" ? "" : " · Language") }
                    Hint { text: Tr.t("El idioma de las ventanas de WLSelector. Cambia al momento, también en el selector rápido.") }
                    Repeater {
                        model: [{ id: "es", name: "Español" }, { id: "en", name: "English" }, { id: "ja", name: "日本語" }]
                        delegate: RadioButton {
                            required property var modelData
                            text: modelData.name
                            checked: Tr.lang === modelData.id
                            onClicked: Tr.choose(modelData.id)
                        }
                    }
                    Hint {
                        text: Tr.t("Las opciones de las escenas salen con los textos que trae cada escena en ese idioma; si no trae, con los del autor.")
                    }
                    Sub { text: Tr.t("Gestor de archivos") }
                    Hint { text: Tr.t("Con él se abren las carpetas desde WLSelector: «Abrir», «Mostrar en la carpeta» y las carpetas de los iconos del escritorio.") }
                    ComboBox {
                        id: fileManagerBox
                        Layout.preferredWidth: 360
                        textRole: "name"
                        valueRole: "id"
                        model: [{ id: "", name: Tr.t("Automático (") + (Bridge.autoFileManager || Tr.t("el del sistema")) + ")" }].concat(Bridge.fileManagers)
                        currentIndex: Math.max(0, indexOfValue(Bridge.fileManager))
                        onActivated: Bridge.setFileManager(currentValue)
                        Accessible.name: Tr.t("Gestor de archivos")
                        Component.onCompleted: Bridge.loadFileManagers()
                    }
                    Sub { text: Tr.t("Miniaturas") }
                    Hint { text: Tr.t("Se guardan en caché para que la biblioteca y el HUD abran rápido. Regenéralas si alguna se ve mal o desactualizada.") }
                    PathLabel { text: Bridge.thumbsDir }
                    Button {
                        text: Tr.t("Regenerar todas las miniaturas")
                        icon.name: "view-refresh"
                        enabled: !Bridge.busy
                        onClicked: Bridge.regenerateThumbs()
                    }
                    Sub { text: Tr.t("Carpetas de la biblioteca") }
                    RowLayout {
                        Layout.fillWidth: true
                        spacing: 12
                        Hint {
                            Layout.fillWidth: true
                            text: Tr.t("WLSelector revisa estas carpetas y añade solo lo que copies en ellas.")
                            Component.onCompleted: Bridge.loadFolders()
                        }
                        Button {
                            Layout.alignment: Qt.AlignRight | Qt.AlignVCenter
                            text: Tr.t("Añadir carpeta…")
                            icon.name: "folder-new"
                            onClicked: addFolderDialog.open()
                            FolderDialog {
                                id: addFolderDialog
                                title: Tr.t("Añadir una carpeta de fondos")
                                onAccepted: Bridge.importPaths([selectedFolder])
                            }
                        }
                    }
                    Repeater {
                        model: Bridge.libraryFolders
                        delegate: Rectangle {
                            id: folderRow
                            required property var modelData
                            property bool asking: false        // «¿Quitar?» con sus botones, en la misma fila
                            Layout.fillWidth: true
                            implicitHeight: folderLine.implicitHeight + 16
                            radius: 8
                            color: wlAero ? "transparent" : Qt.rgba(palette.text.r, palette.text.g, palette.text.b, folderRow.asking ? 0.09 : 0.05)
                            border.color: wlAero ? "transparent" : Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.12)
                            SkeuoSurface {               // Dark Aero: cada carpeta, una placa de plástico
                                visible: wlAero
                                anchors.fill: parent
                                radius: 6
                                body: folderRow.asking ? Qt.lighter(palette.alternateBase, 1.12) : palette.alternateBase
                                glow: 0
                            }
                            RowLayout {
                                id: folderLine
                                anchors { fill: parent; margins: 8 }
                                spacing: 10
                                ToolButton {                    // el icono de la carpeta: también la abre
                                    icon.name: folderRow.modelData.own ? "folder-pictures" : "folder"
                                    icon.width: 32
                                    icon.height: 32
                                    display: AbstractButton.IconOnly
                                    enabled: folderRow.modelData.exists
                                    focusPolicy: Qt.NoFocus
                                    onClicked: Bridge.openFolder(folderRow.modelData.path)
                                    Accessible.name: Tr.t("Abrir ") + folderRow.modelData.path
                                }
                                ColumnLayout {
                                    spacing: 2
                                    Layout.fillWidth: true
                                    Texto {
                                        text: folderRow.asking
                                              ? Tr.t("¿Quitar esta carpeta de la biblioteca? Sus ") + folderRow.modelData.count + Tr.t(" fondos dejan de aparecer; los archivos no se borran.")
                                              : folderRow.modelData.path
                                        elide: folderRow.asking ? Text.ElideNone : Text.ElideMiddle
                                        wrapMode: folderRow.asking ? Text.Wrap : Text.NoWrap
                                    }
                                    Hint {
                                        visible: !folderRow.asking
                                        text: (folderRow.modelData.count === 1 ? Tr.t("1 fondo") : folderRow.modelData.count + Tr.t(" fondos"))
                                              + (folderRow.modelData.own ? Tr.t(" · la carpeta de WLSelector: lo que descargas va aquí") : "")
                                              + (folderRow.modelData.exists ? "" : Tr.t(" · no está (¿disco sin montar?)"))
                                    }
                                }
                                Button {
                                    visible: !folderRow.asking
                                    enabled: folderRow.modelData.exists
                                    text: Tr.t("Abrir")
                                    icon.name: "document-open-folder"
                                    onClicked: Bridge.openFolder(folderRow.modelData.path)
                                    ToolTip.visible: hovered
                                    ToolTip.text: Tr.t("Abrir en ") + (fileManagerBox.currentIndex > 0 ? fileManagerBox.currentText
                                                                 : (Bridge.autoFileManager || Tr.t("el gestor de archivos")))
                                }
                                Button {
                                    visible: !folderRow.asking
                                    text: Tr.t("Quitar…")
                                    icon.name: "list-remove"
                                    onClicked: folderRow.asking = true
                                }
                                Button {
                                    visible: folderRow.asking
                                    text: Tr.t("Quitar")
                                    icon.name: "list-remove"
                                    onClicked: { folderRow.asking = false; Bridge.removeFolder(folderRow.modelData.path) }
                                }
                                Button {
                                    visible: folderRow.asking
                                    text: Tr.t("Cancelar")
                                    onClicked: folderRow.asking = false
                                }
                            }
                        }
                    }
                    Hint {
                        visible: Bridge.libraryFolders.length === 0
                        text: Tr.t("Aún no hay carpetas.")
                    }

                    Texto { text: Tr.t("Archivo de la biblioteca"); opacity: 0.75; Layout.topMargin: 6 }
                    PathLabel { text: Bridge.dbPath }
                }

                Seccion {
                    title: Tr.t("Actualizaciones"); corto: Tr.t("Actualizaciones"); order: 0.7
                    Hint {
                        visible: !Bridge.updateSupported
                        text: Tr.t("WLSelector se actualiza solo cuando está integrado como AppImage. Si lo instalaste desde el código, ")
                              + Tr.t("actualízalo con «git pull» y «./install.sh».")
                    }
                    Hint {
                        visible: Bridge.updateSupported
                        text: Tr.t("Tienes la versión ") + Bridge.updateCurrent + Tr.t(". Al abrir esta ventana, WLSelector mira en GitHub si hay una ")
                              + Tr.t("nueva (solo lee la lista de versiones: no envía nada tuyo). Actualizar descarga la nueva, comprueba que llegó ")
                              + Tr.t("entera y la pone en lugar de la que tienes, sin tocar tus fondos ni tus ajustes.")
                    }
                    Casilla {
                        visible: Bridge.updateSupported
                        text: Tr.t("Buscar actualizaciones al abrir WLSelector")
                        checked: Bridge.updateCheck
                        onToggled: Bridge.setUpdateOptions(checked, Bridge.updatePrerelease)
                    }
                    Casilla {
                        visible: Bridge.updateSupported
                        text: Tr.t("Incluir las versiones de prueba")
                        checked: Bridge.updatePrerelease
                        onToggled: Bridge.setUpdateOptions(Bridge.updateCheck, checked)
                    }
                    Hint {
                        visible: Bridge.updateSupported
                        text: Tr.t("Hasta la 1.0, todas las versiones son de prueba: sin esta casilla no te llegaría ninguna.")
                    }
                    Button {
                        text: Tr.t("Ver novedades")
                        icon.name: "help-about"
                        visible: Bridge.changelog.length > 0
                        onClicked: win.showChangelog()
                    }
                    RowLayout {
                        visible: Bridge.updateSupported
                        spacing: 10
                        readonly property bool working: ["checking", "downloading", "installing"].indexOf(Bridge.updateState) >= 0
                        Button {
                            text: Tr.t("Buscar ahora")
                            icon.name: "view-refresh"
                            enabled: !parent.working
                            onClicked: Bridge.checkUpdate()
                        }
                        Button {
                            text: Tr.t("Actualizar a la ") + Bridge.updateVersion
                            highlighted: true
                            visible: Bridge.updateState === "available"
                            onClicked: Bridge.installUpdate()
                        }
                        BusyIndicator {
                            running: parent.working
                            visible: running
                            Layout.preferredHeight: 24
                            Layout.preferredWidth: 24
                        }
                        Texto {
                            Layout.fillWidth: true
                            color: Bridge.updateState === "error" || Bridge.updateState === "terminal" ? "#e0575e" : palette.windowText
                            text: ({
                                checking: Tr.t("Buscando…"),
                                uptodate: Tr.t("Tienes la última versión."),
                                available: Tr.t("Hay una versión nueva: ") + Bridge.updateVersion + (Bridge.updateTest ? Tr.t(" (de prueba)") : ""),
                                downloading: Tr.t("Descargando… ") + Bridge.updateProgress + " %",
                                installing: Tr.t("Instalando…"),
                                done: Tr.t("Instalada la ") + Bridge.updateVersion + Tr.t(". Reinicia WLSelector para usarla."),
                                error: "⚠ " + Bridge.updateError,
                                terminal: "⚠ " + Bridge.updateError
                            })[Bridge.updateState] || ""
                        }
                    }
                }

                Seccion {
                    title: Tr.t("Versión portable"); corto: Tr.t("Portable"); order: 1; available: Bridge.portable
                    Hint {
                        visible: Bridge.portable
                        text: Tr.t("Estás usando WLSelector desde su carpeta (por ejemplo, un pendrive): la biblioteca, los ajustes y las descargas se guardan allí.")
                    }
                    Switch {
                        visible: Bridge.portable
                        text: Tr.t("Mantener el fondo al iniciar sesión")
                        checked: Bridge.trialKeep
                        onToggled: {
                            Bridge.trialKeep = checked
                            checked = Qt.binding(() => Bridge.trialKeep)
                            Bridge.setTrialKeep(Bridge.trialKeep)
                        }
                    }
                    Hint {
                        visible: Bridge.portable
                        text: Bridge.trialKeep
                              ? Tr.t("Los fondos se quedan como con WLSelector instalado: el arranque y el atajo ") + Bridge.shortcut
                                + Tr.t(" apuntan a esta carpeta. Si al iniciar sesión el pendrive no está, no habrá fondo de WLSelector.")
                              : Tr.t("<b>Modo prueba:</b> los fondos son solo para esta sesión. No se añade nada al arranque del escritorio y, ")
                                + Tr.t("al iniciar la próxima sesión (o al cerrar WLSelector eligiendo «Quitar el fondo»), el escritorio queda ")
                                + Tr.t("como estaba, aunque el pendrive ya no esté. Otros programas de fondos no se desactivan.")
                    }
                    Line {
                        visible: Bridge.portable && Bridge.trialMode && Bridge.trialActive
                        Button {
                            text: Tr.t("Quitar ahora el fondo de prueba")
                            icon.name: "edit-undo"
                            enabled: !Bridge.busy
                            onClicked: Bridge.endTrial(false)
                        }
                    }
                }

                Seccion {
                    title: Tr.t("Selector rápido (HUD)"); corto: Tr.t("Selector rápido"); order: 2
                    Hint { text: Tr.t("Carrusel a pantalla completa para cambiar de fondo al instante. ←/→ para moverte, Enter para aplicar, Esc para cerrar.") }
                    Line {
                        InLine { text: Tr.t("Atajo de teclado:"); beside: openNow }
                        KeyCap { text: Bridge.shortcut; height: openNow.height }
                        Button {
                            text: Tr.t("Registrar atajo")
                            icon.name: "input-keyboard"
                            visible: Bridge.backend !== "plasma" && Bridge.backend !== ""
                            onClicked: Bridge.backend === "niri" ? Bridge.registerNiriShortcut()
                                     : Bridge.backend === "wlroots" ? Bridge.registerWlrShortcut()
                                     : Bridge.gnomeLike ? Bridge.registerGnomeShortcut()
                                     : Bridge.otherX11 ? Bridge.registerX11Shortcut() : Bridge.registerMateShortcut()
                        }
                        Button {
                            // Donde los atajos se escriben en un archivo no hay ventana que abrir.
                            visible: Bridge.backend !== "niri" && Bridge.backend !== "wlroots" && Bridge.backend !== "x11"
                            text: Bridge.backend === "xfce" || Bridge.gnomeLike ? Tr.t("Cambiar en Teclado…") : Bridge.backend === "lxqt" ? Tr.t("Cambiar en Atajos de LXQt…") : Bridge.backend === "mate" ? Tr.t("Cambiar en Atajos de teclado…") : Tr.t("Cambiar en Ajustes del sistema…")
                            icon.name: "configure-shortcuts"
                            onClicked: Bridge.openShortcutSettings()
                        }
                        Button {
                            // niri no tiene ventana de atajos: la combinación se elige aquí y va a su configuración.
                            visible: Bridge.backend === "niri"
                            text: Tr.t("Cambiar atajo…")
                            icon.name: "configure-shortcuts"
                            onClicked: niriKeyDialog.begin()
                        }
                        Button { id: openNow; text: Tr.t("Abrir ahora"); icon.name: "view-preview"; onClicked: Bridge.openHud() }
                    }
                    Casilla {
                        text: Tr.t("Tenerlo preparado para que se abra al instante")
                        checked: Bridge.hudResidentSetting
                        onToggled: Bridge.setHudResident(checked)
                    }
                    Hint { text: Tr.t("Queda oculto esperando el atajo desde que inicias sesión (usa unos 60 MB de memoria). Sin esto, cada vez tarda medio segundo o más en abrirse.") }
                    Dialogo {
                        id: niriKeyDialog
                        wanted: 480
                        title: Tr.t("Cambiar el atajo del selector rápido")
                        property string key: ""         // con la sintaxis de niri (Mod+Shift+S)
                        property string shown: ""       // como se ve (Meta+Shift+S)
                        property string problem: ""
                        property bool busy: false
                        // Teclas con su nombre de XKB, que es el que entiende niri. Los signos, solo sin Mayús: con ella Qt
                        // da otro signo, que depende de la distribución del teclado.
                        readonly property var names: ({
                            [Qt.Key_Space]: "space", [Qt.Key_Return]: "Return", [Qt.Key_Enter]: "KP_Enter", [Qt.Key_Tab]: "Tab",
                            [Qt.Key_Backtab]: "Tab", [Qt.Key_Backspace]: "BackSpace", [Qt.Key_Delete]: "Delete", [Qt.Key_Insert]: "Insert",
                            [Qt.Key_Home]: "Home", [Qt.Key_End]: "End", [Qt.Key_PageUp]: "Page_Up", [Qt.Key_PageDown]: "Page_Down",
                            [Qt.Key_Left]: "Left", [Qt.Key_Right]: "Right", [Qt.Key_Up]: "Up", [Qt.Key_Down]: "Down", [Qt.Key_Print]: "Print",
                            [Qt.Key_Comma]: "comma", [Qt.Key_Period]: "period", [Qt.Key_Slash]: "slash", [Qt.Key_Semicolon]: "semicolon",
                            [Qt.Key_Apostrophe]: "apostrophe", [Qt.Key_BracketLeft]: "bracketleft", [Qt.Key_BracketRight]: "bracketright",
                            [Qt.Key_Backslash]: "backslash", [Qt.Key_Minus]: "minus", [Qt.Key_Equal]: "equal", [Qt.Key_QuoteLeft]: "grave"
                        })
                        readonly property var modifierKeys: [Qt.Key_Meta, Qt.Key_Super_L, Qt.Key_Super_R, Qt.Key_Control, Qt.Key_Alt,
                                                             Qt.Key_AltGr, Qt.Key_Shift, Qt.Key_CapsLock, Qt.Key_NumLock]

                        function begin() { key = ""; shown = ""; problem = ""; busy = false; open() }
                        function human(k) {
                            return k.split("+").map(p => p === "Mod" ? "Meta" : p.length === 1 ? p.toUpperCase() : p).join("+")
                        }
                        function capture(event) {
                            const mods = []
                            if (event.modifiers & Qt.MetaModifier) mods.push("Mod")
                            if (event.modifiers & Qt.ControlModifier) mods.push("Ctrl")
                            if (event.modifiers & Qt.AltModifier) mods.push("Alt")
                            if (event.modifiers & Qt.ShiftModifier) mods.push("Shift")
                            const k = event.key
                            if (modifierKeys.includes(k)) {     // solo modificadores, de momento: se ven mientras se pulsan
                                if (!key) shown = mods.length ? human(mods.join("+")) + "+…" : ""
                                return
                            }
                            let t = ""
                            if (k >= Qt.Key_A && k <= Qt.Key_Z) t = String.fromCharCode(k)
                            else if (k >= Qt.Key_F1 && k <= Qt.Key_F35) t = "F" + (k - Qt.Key_F1 + 1)
                            else if (event.nativeScanCode >= 10 && event.nativeScanCode <= 19)
                                t = String((event.nativeScanCode - 9) % 10)    // la fila de números, también con Mayús
                            else if (names[k] && !(mods.includes("Shift") && k >= Qt.Key_Comma && k <= Qt.Key_QuoteLeft)) t = names[k]
                            if (!t) {
                                key = ""; shown = ""
                                problem = Tr.t("Esa tecla no se puede usar. Prueba con una letra, un número o una tecla F.")
                                return
                            }
                            const full = mods.concat([t]).join("+")
                            if (!/^(F\d+|Print)$/.test(t) && !mods.some(m => m === "Mod" || m === "Ctrl" || m === "Alt")) {
                                key = ""; shown = human(full)
                                problem = Tr.t("Tiene que llevar Meta, Ctrl o Alt: si no, esa tecla dejaría de escribir.")
                                return
                            }
                            key = full; shown = human(full); problem = ""
                        }

                        Texto {
                            text: Tr.t("Pulsa la combinación nueva, por ejemplo Meta+Shift+S. Tiene que llevar Meta, Ctrl o Alt ")
                                  + Tr.t("(las teclas F e Imprimir pantalla valen solas). Ahora: ") + Bridge.shortcut + "."
                        }
                        Rectangle {
                            id: catcher
                            Layout.fillWidth: true
                            implicitHeight: catchText.implicitHeight + 28
                            radius: 2
                            focus: true
                            activeFocusOnTab: false
                            color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.06)
                            border.color: activeFocus ? win.accent : Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.25)
                            Label {
                                id: catchText
                                anchors.centerIn: parent
                                text: niriKeyDialog.shown || Tr.t("Pulsa las teclas…")
                                opacity: niriKeyDialog.shown ? 1 : 0.6
                                font.weight: Font.DemiBold
                                font.pixelSize: win.em * 1.3
                            }
                            MouseArea { anchors.fill: parent; onClicked: catcher.forceActiveFocus() }
                            Keys.onPressed: (event) => {
                                if (event.key === Qt.Key_Escape && event.modifiers === Qt.NoModifier) return   // cierra el diálogo
                                event.accepted = true
                                if (!niriKeyDialog.busy) niriKeyDialog.capture(event)
                            }
                        }
                        Texto {
                            visible: niriKeyDialog.problem !== ""
                            text: niriKeyDialog.problem
                            color: "#e0575e"
                        }
                        Hint {
                            text: Tr.t("Si niri ya usa esa combinación, no llega a esta ventana: niri hace lo suyo. Elige otra.")
                        }
                        onOpened: catcher.forceActiveFocus()
                        footer: DialogButtonBox {
                            Button { text: Tr.t("Cancelar"); DialogButtonBox.buttonRole: DialogButtonBox.RejectRole }
                            Button {
                                // No cierra al pulsarlo: espera a saber si niri aceptó la combinación.
                                text: niriKeyDialog.busy ? Tr.t("Guardando…") : Tr.t("Guardar")
                                enabled: niriKeyDialog.key !== "" && !niriKeyDialog.busy
                                DialogButtonBox.buttonRole: DialogButtonBox.ActionRole
                                onClicked: { niriKeyDialog.busy = true; niriKeyDialog.problem = ""; Bridge.changeNiriShortcut(niriKeyDialog.key) }
                            }
                        }
                        Connections {
                            target: Bridge
                            function onNiriShortcutChanged(ok, message) {
                                niriKeyDialog.busy = false
                                if (ok) niriKeyDialog.close()
                                else { niriKeyDialog.problem = message; catcher.forceActiveFocus() }
                            }
                        }
                    }
                    Line {
                        visible: page.iconsCovered
                        InLine { text: Tr.t("Mostrar los iconos del escritorio (con vídeo de fondo):"); beside: peekKey }
                        KeyCap { id: peekKey; text: "Meta+Alt+D" }
                        InLine { text: Tr.t("(se registra con «Registrar atajo»)"); opacity: 0.7; beside: peekKey }
                    }

                    Line {
                        CheckBox {
                            text: Tr.t("Mostrar ilustración en el selector")
                            checked: Bridge.showMascot
                            onToggled: Bridge.showMascot = checked
                        }
                        Button { text: Tr.t("Elegir imagen…"); icon.name: "insert-image"; onClicked: mascotDialog.open() }
                    }
                    Hint { text: Tr.t("Se muestra a la derecha del selector, fundida con el fondo. Se guarda una copia en ") + (Bridge.dbPath ? Bridge.dbPath.replace(/\/[^\/]*$/, "/") : "~/.local/share/wlselector/") + Tr.t(" (no forma parte del programa): úsala solo para uso personal si es arte de otra persona.") }
                    FileDialog {
                        id: mascotDialog
                        title: Tr.t("Elegir ilustración para el selector")
                        nameFilters: [Tr.t("Imágenes (*.png *.jpg *.jpeg *.webp)")]
                        onAccepted: Bridge.setMascotImage(selectedFile)
                    }
                }

                Seccion {
                    title: Tr.t("Escenas de Wallpaper Engine"); corto: Tr.t("Escenas"); order: 3; group: Tr.t("Wallpapers")
                    Hint {
                        text: Bridge.sceneSettings.desktopLive
                              ? Tr.t("En vivo, la escena se dibuja en cada momento: el reloj da la hora real y lo que reacciona al ratón o a la ")
                                + Tr.t("música se mueve. Se para con las mismas reglas que los vídeos.")
                              : Tr.t("En este escritorio las escenas se ven, por ahora, como un bucle grabado de 30 s con sus opciones.")
                    }
                    Casilla {
                        text: Tr.t("Escenas en vivo")
                        enabled: Bridge.sceneSettings.desktopLive === true && !Bridge.sceneSettings.oldGpu
                        checked: Bridge.sceneSettings.live === true && enabled
                        onToggled: Bridge.setSceneSettings(checked, Bridge.sceneSettings.fps, Bridge.sceneSettings.quality,
                                                           Bridge.sceneSettings.sound !== false)
                    }
                    Hint {
                        visible: Bridge.sceneSettings.oldGpu === true
                        text: Tr.t("Tu gráfica es antigua: las escenas se ven como bucle grabado (en vivo la ahogarían).")
                    }
                    Casilla {
                        visible: Bridge.sceneSettings.hasDedicated === true
                        text: Tr.t("Dibujar las escenas con la gráfica dedicada")
                        checked: Bridge.sceneSettings.gpu !== "integrada"
                        onToggled: Bridge.setSceneGPU(checked ? "auto" : "integrada")
                    }
                    Hint {
                        visible: (Bridge.sceneSettings.gpuUsed || "") !== ""
                        text: Tr.t("Las escenas se dibujan con: ") + Bridge.sceneSettings.gpuUsed + "."
                              + (Bridge.sceneSettings.hasDedicated === true
                                 ? Tr.t(" Con la dedicada van más fluidas y casi no gastan procesador; con la integrada, el portátil gasta ")
                                   + Tr.t("menos batería. Se nota al volver a poner la escena.")
                                 : "")
                    }
                    RowLayout {
                        spacing: 8
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        Texto { text: Tr.t("Fotogramas por segundo"); Layout.fillWidth: false }
                        ComboBox {
                            readonly property var values: [0, 15, 30, 60, 120, 144]   // 0: automático
                            model: [Tr.t("Automático") + " (" + (Bridge.sceneSettings.fpsUsed || 30) + ")", "15", "30", "60", "120", "144"]
                            currentIndex: Math.max(0, values.indexOf(Bridge.sceneSettings.fps || 0))
                            onActivated: (i) => Bridge.setSceneSettings(Bridge.sceneSettings.live, values[i], Bridge.sceneSettings.quality,
                                                                        Bridge.sceneSettings.sound !== false)
                        }
                        Texto { text: Tr.t("Calidad"); Layout.fillWidth: false; Layout.leftMargin: 12 }
                        ComboBox {
                            readonly property var values: [0.5, 0.75, 1]
                            model: ["50 %", "75 %", "100 %"]
                            currentIndex: Math.max(0, values.indexOf(Bridge.sceneSettings.quality || 1))
                            onActivated: (i) => Bridge.setSceneSettings(Bridge.sceneSettings.live, Bridge.sceneSettings.fps, values[i],
                                                                        Bridge.sceneSettings.sound !== false)
                        }
                    }
                    Hint {
                        text: Tr.t("«Automático» son 60 fotogramas con gráfica dedicada y 30 con la integrada. Mientras mueves el ratón ")
                              + Tr.t("sobre el escritorio, las escenas que lo siguen van a 60 aunque elijas menos, para que se vea fluido.")
                    }
                    RowLayout {
                        spacing: 8
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        Texto { text: Tr.t("Límite de gráfica"); Layout.fillWidth: false }
                        ComboBox {
                            readonly property var values: [0, 25, 35, 50, -1]   // 0: automático; -1: sin límite
                            implicitContentWidthPolicy: ComboBox.WidestText
                            model: [Tr.t("Automático") + " (" + ((Bridge.sceneSettings.gpuLimitAuto || 0) > 0
                                                                  ? Bridge.sceneSettings.gpuLimitAuto + " %" : Tr.t("sin límite")) + ")",
                                    "25 %", "35 %", "50 %", Tr.t("Sin límite")]
                            currentIndex: Math.max(0, values.indexOf(Bridge.sceneSettings.gpuLimit || 0))
                            onActivated: (i) => Bridge.setSceneGPULimit(values[i])
                        }
                    }
                    Hint {
                        text: Tr.t("Lo más que puede usar una escena de la gráfica: si gasta más, se dibuja a menos fotogramas por segundo ")
                              + Tr.t("(nunca menos de 10), para que el escritorio y tus programas vayan bien. «Automático» es un 35 % con la ")
                              + Tr.t("gráfica integrada y sin límite con la dedicada. Se nota al volver a poner la escena.")
                    }
                    Casilla {
                        id: gameBox
                        text: Tr.t("Modo juego: parar la escena mientras juegas")
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        checked: Bridge.sceneSettings.gamePause !== false && enabled
                        onToggled: Bridge.setSceneGames(checked, gamesField.text, notGamesField.text)
                    }
                    Hint {
                        text: Tr.t("Con un juego o un emulador abierto, aunque vaya en ventana, la escena se para del todo y deja la gráfica ")
                              + Tr.t("entera para él; al cerrarlo, vuelve sola. Cuentan los emuladores (RetroArch, PCSX2, Dolphin, DuckStation, ")
                              + Tr.t("RPCS3, Ryujinx… y también los poco conocidos: los hechos con SDL o libretro), los juegos de Steam, Wine y ")
                              + Tr.t("Proton, GameMode y cualquier programa que use mucho la gráfica.")
                    }
                    GridLayout {
                        columns: 2
                        columnSpacing: 8
                        rowSpacing: 6
                        Layout.fillWidth: true
                        enabled: gameBox.checked
                        Texto { text: Tr.t("También cuentan como juego"); Layout.fillWidth: false }
                        TextField {
                            id: gamesField
                            Layout.fillWidth: true
                            text: (Bridge.sceneSettings.games || []).join(", ")
                            placeholderText: Tr.t("p. ej. minecraft-launcher, mi-emulador")
                            onEditingFinished: Bridge.setSceneGames(gameBox.checked, text, notGamesField.text)
                            Accessible.name: Tr.t("Programas que también cuentan como juego")
                        }
                        Texto { text: Tr.t("No cuentan"); Layout.fillWidth: false }
                        TextField {
                            id: notGamesField
                            Layout.fillWidth: true
                            text: (Bridge.sceneSettings.notGames || []).join(", ")
                            placeholderText: Tr.t("p. ej. blender, obs")
                            onEditingFinished: Bridge.setSceneGames(gameBox.checked, gamesField.text, text)
                            Accessible.name: Tr.t("Programas que no cuentan como juego")
                        }
                    }
                    Hint {
                        visible: gameBox.checked
                        text: Tr.t("Escribe el nombre del programa, separado por comas. Si la escena se para sin que juegues, el registro de la ")
                              + Tr.t("escena dice qué programa fue: añádelo a «No cuentan».")
                    }
                    Casilla {
                        text: Tr.t("Reaccionar al sonido")
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        checked: Bridge.sceneSettings.sound !== false && enabled
                        onToggled: Bridge.setSceneSettings(Bridge.sceneSettings.live, Bridge.sceneSettings.fps, Bridge.sceneSettings.quality, checked)
                    }
                    Casilla {
                        text: Tr.t("Mostrar lo que suena en los reproductores")
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        checked: Bridge.sceneSettings.media !== false && enabled
                        onToggled: Bridge.setSceneSettings(Bridge.sceneSettings.live, Bridge.sceneSettings.fps, Bridge.sceneSettings.quality,
                                                           Bridge.sceneSettings.sound !== false, checked)
                    }
                    RowLayout {
                        spacing: 12
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        Switch {
                            id: scenePlaySwitch
                            text: Tr.t("Reproducir la música y los sonidos de las escenas")
                            checked: Bridge.sceneSettings.play === true && parent.enabled
                            onToggled: Bridge.setScenePlay(checked, Math.round(scenePlaySlider.value))
                        }
                        Label {
                            text: Tr.t("Volumen")
                            opacity: scenePlaySwitch.checked ? 0.8 : 0.4
                        }
                        Slider {
                            id: scenePlaySlider
                            from: 0; to: 100; stepSize: 5
                            value: Bridge.sceneSettings.playVolume !== undefined ? Bridge.sceneSettings.playVolume : 50
                            enabled: scenePlaySwitch.checked
                            Layout.preferredWidth: win.em * 10
                            onMoved: scenePlayTimer.restart()
                            Accessible.name: Tr.t("Volumen de la música de las escenas")
                        }
                        Label {
                            text: Math.round(scenePlaySlider.value) + " %"
                            opacity: scenePlaySwitch.checked ? 0.8 : 0.4
                        }
                    }
                    Timer {                                  // el volumen se guarda al dejar de mover el control
                        id: scenePlayTimer
                        interval: 400
                        onTriggered: Bridge.setScenePlay(scenePlaySwitch.checked, Math.round(scenePlaySlider.value))
                    }
                    Casilla {
                        id: cameraBox
                        text: Tr.t("La cámara sigue al ratón")
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        checked: Bridge.sceneSettings.camera === true && enabled
                        onToggled: Bridge.setSceneSettings(Bridge.sceneSettings.live, Bridge.sceneSettings.fps, Bridge.sceneSettings.quality,
                                                           Bridge.sceneSettings.sound !== false, undefined, checked)
                    }
                    RowLayout {
                        spacing: 8
                        enabled: cameraBox.checked
                        Label {
                            text: Tr.t("Fuerza")
                            opacity: cameraBox.checked ? 0.8 : 0.4
                        }
                        Slider {
                            id: cameraSlider
                            from: 105; to: 130; stepSize: 1
                            value: Bridge.sceneSettings.cameraZoom || 110
                            Layout.preferredWidth: win.em * 10
                            onMoved: cameraTimer.restart()
                            Accessible.name: Tr.t("Fuerza de la cámara que sigue al ratón")
                        }
                        Label {
                            text: Math.round(cameraSlider.value) + " %"
                            opacity: cameraBox.checked ? 0.8 : 0.4
                        }
                    }
                    Timer {                                  // la fuerza se guarda al dejar de mover el control
                        id: cameraTimer
                        interval: 400
                        onTriggered: Bridge.setSceneSettings(Bridge.sceneSettings.live, Bridge.sceneSettings.fps, Bridge.sceneSettings.quality,
                                                             Bridge.sceneSettings.sound !== false, undefined, cameraBox.checked,
                                                             Math.round(cameraSlider.value))
                    }
                    Hint {
                        text: Tr.t("Con «La cámara sigue al ratón», la escena se ve un poco ampliada y la vista se desliza hacia donde va el ")
                              + Tr.t("ratón, como si una cámara lo siguiera; la fuerza es cuánto se amplía (más fuerza, más recorrido). Se nota ")
                              + Tr.t("al momento, y cada escena puede tener la suya en sus opciones.")
                    }
                    Hint {
                        text: Tr.t("Las escenas que se mueven con la música escuchan lo que suena en el equipo mientras se ven (no se graba ")
                              + Tr.t("nada). Las que muestran la canción (título, portada, barra de progreso) la leen de los reproductores ")
                              + Tr.t("(Spotify, el navegador, Elisa, VLC…). La música y los sonidos que traen algunas escenas suenan con «Reproducir la música y los ")
                              + Tr.t("sonidos de las escenas» (se callan cuando la escena no se ve). Menos fotogramas o menos calidad gastan menos batería y gráfica. Los cambios se ven al volver a ")
                              + Tr.t("poner la escena.")
                    }
                }

                Seccion {
                    title: Tr.t("Vídeo: pausa, ahorro y sonido"); corto: Tr.t("Vídeo"); order: 3.5; group: Tr.t("Wallpapers"); available: page.videoDesktop
                    Hint {
                        visible: !page.videoDesktop && Bridge.backend !== "" && Bridge.backend !== "niri"
                        text: Tr.t("Los fondos de vídeo todavía no están disponibles en este escritorio (") + Bridge.backend + Tr.t("): por ahora WLSelector aplica imágenes.")
                    }
                    Hint {
                        visible: Bridge.backend === "niri"
                        text: Bridge.videoSupported
                              ? Tr.t("En niri los vídeos de fondo los reproduce mpvpaper (uno por pantalla) y WLSelector los pausa según estas opciones (cada pantalla por separado). ")
                                + Tr.t("Debajo queda un fotograma del vídeo, así los colores del sistema (Noctalia) siguen al fondo.")
                              : Tr.t("Para fondos de vídeo en niri instala mpvpaper") + Bridge.installHint("mpvpaper")
                    }
                    Hint {
                        visible: Bridge.backend === "wlroots"
                        text: Bridge.videoSupported
                              ? Tr.t("Los vídeos de fondo los reproduce mpvpaper (uno por pantalla) y WLSelector los pausa según estas opciones. ")
                                + Tr.t("Si usas los iconos del escritorio de pcmanfm-qt, WLSelector vuelve transparente su fondo y pone el vídeo debajo: se ven sus iconos y el vídeo a la vez.")
                              : Tr.t("Para fondos de vídeo instala mpvpaper") + Bridge.installHint("mpvpaper") + Tr.t(" (en Arch/Artix está en AUR: yay -S mpvpaper).")
                    }
                    Hint {
                        visible: (Bridge.backend === "mate" || Bridge.otherX11) && !Bridge.videoPluginInstalled
                        text: Tr.t("Para fondos de vídeo en ") + Bridge.desktopName + Tr.t(" instala mpv y xwinwrap") + Bridge.installHint("mpv xwinwrap")
                    }
                    Aviso {
                        visible: Bridge.backend === "mate" && Bridge.videoPluginInstalled && !Bridge.desktopIcons
                        text: Tr.t("<b>Con el escritorio de Caja, los iconos y un fondo animado no pueden verse a la vez.</b> ")
                              + Tr.t("Caja no permite iconos con fondo transparente, así que el vídeo los tapa. ")
                              + Tr.t("Para verlos juntos, activa más abajo <b>los iconos del escritorio de WLSelector</b>. ")
                              + Tr.t("Sin ellos, el clic derecho del escritorio y el doble clic sobre un icono siguen respondiendo. ")
                              + Tr.t("Pulsa <b>Meta+Alt+D</b> para pausar el vídeo y ver los iconos; vuelve a pulsarlo para seguir. ")
                              + Tr.t("Con un fondo de imagen, los iconos se ven siempre.")
                    }
                    Aviso {
                        visible: (Bridge.backend === "xfce" || Bridge.backend === "lxqt") && Bridge.videoPluginInstalled && !Bridge.desktopIcons
                        text: Tr.t("<b>El vídeo de fondo tapa los iconos del escritorio de ") + Bridge.desktopName + Tr.t("</b>, que no pueden ser transparentes. ")
                              + Tr.t("Para verlos juntos, activa más abajo <b>los iconos del escritorio de WLSelector</b>. ")
                              + Tr.t("Sin ellos, pulsa <b>Meta+Alt+D</b> para pausar el vídeo y ver los iconos; vuelve a pulsarlo para seguir. ")
                              + Tr.t("Con un fondo de imagen, los iconos se ven siempre.")
                    }
                    Hint {
                        visible: Bridge.gnomeLike && !Bridge.videoSupported
                        text: Tr.t("Para fondos de vídeo en ") + Bridge.desktopName + Tr.t(" instala mpv y xwinwrap") + Bridge.installHint("mpv xwinwrap")
                              + (Bridge.sessionType === "wayland" ? Tr.t(". Con Wayland van por Xwayland, así que también hace falta que la sesión lo tenga.") : "")
                    }
                    Hint {
                        visible: Bridge.gnomeLike && Bridge.videoSupported
                        text: Tr.t("Con un vídeo de fondo, los iconos del escritorio (Nemo, la extensión de iconos de GNOME o los de Budgie) quedan debajo. ")
                              + Tr.t("Pulsa <b>Meta+Alt+D</b> para pausar el vídeo y verlos; vuelve a pulsarlo para seguir.")
                              + (Bridge.sessionType === "wayland" ? Tr.t(" Con Wayland, el vídeo no se pausa solo cuando hay ventanas encima.") : "")
                    }
                    Hint {
                        visible: Bridge.backend === "plasma" && !Bridge.videoPluginInstalled
                        text: Tr.t("El plugin de vídeo de Plasma (Smart Video Wallpaper Reborn) no está instalado: estas opciones no tendrán efecto.")
                    }
                    GridLayout {
                        Layout.fillWidth: true
                        columns: page.availableWidth < win.em * 32 ? 1 : 2
                        columnSpacing: 12
                        rowSpacing: 8
                        visible: page.videoDesktop
                        enabled: Bridge.videoPluginInstalled
                        Texto { text: Tr.t("Pausar el vídeo cuando haya:"); Layout.fillWidth: parent.columns === 1 }
                        ComboBox {
                            id: pauseBox
                            Layout.fillWidth: true
                            Layout.maximumWidth: win.em * 23
                            model: [Tr.t("Una ventana maximizada o a pantalla completa"), Tr.t("Una ventana activa"),
                                    Tr.t("Cualquier ventana visible (máximo ahorro)"), Tr.t("Nunca")]
                            currentIndex: Bridge.pauseMode
                            onActivated: (i) => Bridge.setVideoSettings(i, batteryBox.checked, levelBox.value)
                            Accessible.name: Tr.t("Cuándo pausar el vídeo")
                        }
                        CheckBox {
                            id: batteryBox
                            text: Tr.t("Pausar con batería por debajo del")
                            checked: Bridge.batteryPauses
                            onToggled: Bridge.setVideoSettings(pauseBox.currentIndex, checked, levelBox.value)
                        }
                        RowLayout {
                            SpinBox {
                                id: levelBox
                                from: 5; to: 100; stepSize: 5
                                value: Bridge.batteryLevel
                                enabled: batteryBox.checked
                                editable: true
                                onValueModified: levelTimer.restart()
                                Accessible.name: Tr.t("Nivel de batería")
                            }
                            Label { text: "%" }
                        }
                    }
                    Timer {                                  // no escribir en Plasma a cada clic del SpinBox
                        id: levelTimer
                        interval: 600
                        onTriggered: Bridge.setVideoSettings(pauseBox.currentIndex, batteryBox.checked, levelBox.value)
                    }
                    RowLayout {
                        visible: page.videoDesktop
                        enabled: Bridge.videoPluginInstalled
                        spacing: 12
                        Layout.topMargin: 4
                        Switch {
                            id: soundSwitch
                            text: Tr.t("Reproducir el sonido de los vídeos")
                            checked: Bridge.videoSound
                            onToggled: {
                                // Se muestra ya; si no se pudo guardar, vuelve a lo guardado (loadVideoSettings tras guardar).
                                Bridge.videoSound = checked
                                checked = Qt.binding(() => Bridge.videoSound)
                                Bridge.setVideoSettings(pauseBox.currentIndex, batteryBox.checked, levelBox.value, Bridge.videoSound, Math.round(volumeSlider.value))
                            }
                        }
                        Label {
                            text: Tr.t("Volumen")
                            opacity: soundSwitch.checked ? 0.8 : 0.4
                        }
                        Slider {
                            id: volumeSlider
                            from: 0; to: 100; stepSize: 5
                            value: Bridge.videoVolume
                            enabled: soundSwitch.checked
                            Layout.preferredWidth: win.em * 10
                            onMoved: volumeTimer.restart()
                            Accessible.name: Tr.t("Volumen de los vídeos de fondo")
                        }
                        Label {
                            text: Math.round(volumeSlider.value) + " %"
                            opacity: soundSwitch.checked ? 0.8 : 0.4
                        }
                    }
                    Timer {                                  // el volumen se guarda al dejar de mover el control
                        id: volumeTimer
                        interval: 400
                        onTriggered: {
                            Bridge.videoVolume = Math.round(volumeSlider.value)
                            volumeSlider.value = Qt.binding(() => Bridge.videoVolume)
                            Bridge.setVideoSettings(pauseBox.currentIndex, batteryBox.checked, levelBox.value, soundSwitch.checked, Bridge.videoVolume)
                        }
                    }
                    Hint {
                        visible: page.videoDesktop
                        text: Tr.t("Apagado por defecto. El sonido se para junto con el vídeo cuando se pausa. Los vídeos descargados sin audio siguen en silencio.")
                    }
                    Hint { visible: Bridge.backend === "plasma"; text: Tr.t("Medido en un portátil: con el vídeo en pausa, Plasma pasa de ~17 % a ~3,5 % de CPU.") }

                    Texto {
                        text: Tr.t("Al importar vídeos más grandes que tu pantalla (") + Bridge.screenWidth + "×" + Bridge.screenHeight
                              + Tr.t(") o en un formato que tu gráfica no decodifica:")
                        Layout.topMargin: 8
                    }
                    ComboBox {
                        Layout.fillWidth: true
                        Layout.maximumWidth: win.em * 26
                        readonly property var values: ["ask", "30", "60", "orig", "keep"]
                        model: [Tr.t("Preguntar cada vez"),
                                Tr.t("Convertir a ") + Math.min(Bridge.screenHeight, Bridge.screenWidth) + Tr.t("p · 30 fps"),
                                Tr.t("Convertir a ") + Math.min(Bridge.screenHeight, Bridge.screenWidth) + Tr.t("p · 60 fps (si el original los tiene)"),
                                Tr.t("Mantener el tamaño; solo cambiar el formato si tu gráfica no lo decodifica"),
                                Tr.t("Importar tal cual")]
                        currentIndex: Math.max(0, values.indexOf(Bridge.largeVideoPolicy))
                        onActivated: (i) => Bridge.largeVideoPolicy = values[i]
                        Accessible.name: Tr.t("Qué hacer con vídeos grandes al importar")
                    }
                    Hint { text: Tr.t("La conversión crea una copia junto al original («nombre (1080p30).mp4») y la biblioteca usa la copia. El original no se toca. También puedes optimizar un vídeo que ya está en la biblioteca: clic derecho → «Optimizar para mi pantalla…».") }
                    Sub { text: Tr.t("Tu equipo y los vídeos") }
                    Hint {
                        text: Tr.t("WLSelector le pregunta a cada gráfica qué formatos de vídeo decodifica ella misma (sin cargar al procesador). ")
                              + Tr.t("Al convertir un vídeo solo te ofrece esos formatos, con el más conveniente marcado.")
                    }
                    Repeater {
                        model: Bridge.hardware.cards
                        ColumnLayout {
                            id: gpuCard
                            required property var modelData
                            Layout.fillWidth: true
                            Layout.topMargin: 4
                            spacing: 2
                            Texto { text: "<b>" + gpuCard.modelData.label + "</b> — " + gpuCard.modelData.role }
                            Hint { text: Tr.t("Controlador: ") + gpuCard.modelData.driver + (gpuCard.modelData.vaDriver ? Tr.t(" · vídeo: ") + gpuCard.modelData.vaDriver : "") }
                            Texto { visible: gpuCard.modelData.decodes.length > 0; text: Tr.t("✓ Decodifica: ") + gpuCard.modelData.decodes.join(", ") }
                            Hint { visible: gpuCard.modelData.missing.length > 0; text: Tr.t("✗ No decodifica: ") + gpuCard.modelData.missing.join(", ") }
                            Hint { visible: gpuCard.modelData.decodes.length === 0 && gpuCard.modelData.error !== ""; text: Tr.t("No se sabe qué decodifica: ") + gpuCard.modelData.error }
                        }
                    }
                    Hint { visible: Bridge.hardware.cards.length === 0; text: Tr.t("Analizando las gráficas…") }
                    Hint {
                        visible: Bridge.hardware.old
                        text: Tr.t("Modo de gráfica antigua: los vídeos los decodifica el procesador, así que se ofrecen los formatos más ligeros para él.")
                    }
                    Aviso {
                        visible: Bridge.hardware.advice !== ""
                        text: Bridge.hardware.advice
                    }
                    TextEdit { id: copier; visible: false }
                    RowLayout {
                        spacing: 8
                        Button {
                            visible: Bridge.hardware.advice.indexOf(":  ") >= 0
                            text: Tr.t("Copiar la orden")
                            onClicked: {
                                copier.text = Bridge.hardware.advice.split(":  ").pop()
                                copier.selectAll(); copier.copy()
                                win.notify(Tr.t("Orden copiada: pégala en una terminal"), false)
                            }
                        }
                        Button { text: Tr.t("Volver a analizar"); onClicked: Bridge.refreshHardware() }
                    }
                    Texto { text: Tr.t("Formato de las conversiones:"); Layout.topMargin: 8 }
                    ComboBox {
                        id: codecBox
                        Layout.fillWidth: true
                        Layout.maximumWidth: win.em * 26
                        readonly property var formats: Bridge.hardware.formats || []
                        readonly property var recommended: formats.find(f => f.recommended)
                        readonly property var values: ["auto"].concat(formats.filter(f => !f.recommended).map(f => f.id))
                        model: [Tr.t("Automático") + (recommended ? ": " + recommended.name : "") + Tr.t(" (recomendado)")]
                               .concat(formats.filter(f => !f.recommended).map(f => f.name))
                        currentIndex: Math.max(0, values.indexOf(Bridge.codecPolicy))
                        onActivated: (i) => Bridge.setCodecPolicy(values[i])
                        Accessible.name: Tr.t("Formato de las conversiones")
                    }
                    Hint {
                        readonly property var f: (codecBox.formats || []).find(x => x.id === codecBox.values[codecBox.currentIndex])
                                                 || codecBox.recommended
                        visible: f !== undefined
                        text: f ? f.name + ": " + Tr.t(f.detail) + (f.hw ? Tr.t("; tu gráfica lo decodifica.") : ".") : ""
                    }
                }

                Seccion {
                    title: Tr.t("UI"); order: 6
                    Hint { text: Tr.t("El diseño de las ventanas de WLSelector y del selector rápido.") }
                    Repeater {
                        model: [{ id: "", name: Tr.t("WLSelector (el de siempre): hexágonos y tu fondo de pantalla detrás de la ventana") },
                                { id: "aero", name: Tr.t("Dark Aero: plástico oscuro con brillo y sombras azules") }]
                        delegate: RadioButton {
                            required property var modelData
                            text: modelData.name
                            checked: Bridge.theme === modelData.id
                            onClicked: if (Bridge.theme !== modelData.id) Bridge.setTheme(modelData.id)
                        }
                    }
                    Hint { text: Tr.t("Al cambiarlo, WLSelector se cierra y se vuelve a abrir con el diseño nuevo.") }

                    Sub { visible: page.ownIcons; text: Tr.t("Iconos del escritorio") }
                    Casilla {
                        visible: page.ownIcons
                        text: Tr.t("Usar los iconos del escritorio de WLSelector (se ven encima del fondo animado)")
                        checked: Bridge.desktopIcons
                        onToggled: Bridge.setDesktopIcons(checked)
                        Component.onCompleted: if (page.ownIcons) Bridge.loadDesktopIcons()
                    }
                    Hint {
                        visible: Bridge.backend === "mate"
                        text: Tr.t("El escritorio de Caja no puede ser transparente, así que el vídeo de fondo tapa sus iconos. Con esta ")
                              + Tr.t("opción WLSelector dibuja el escritorio por su cuenta, encima del vídeo, imitando a Caja: los mismos ")
                              + Tr.t("iconos, nombres, posiciones (las de Caja), ajustes, menús y teclado. Al desactivarla vuelve el ")
                              + Tr.t("escritorio de Caja tal como estaba.")
                    }
                    Hint {
                        visible: Bridge.backend === "wlroots"
                        text: Tr.t("Con el escritorio de pcmanfm-qt no hace falta: WLSelector vuelve transparente su fondo y pone el vídeo ")
                              + Tr.t("debajo, así se ven SUS iconos y el vídeo a la vez. Esta opción es una alternativa (o para sway, niri… ")
                              + Tr.t("que no traen iconos): WLSelector dibuja la carpeta Escritorio por su cuenta, imitando a pcmanfm-qt con ")
                              + Tr.t("sus mismos ajustes, perfil y posiciones, y lo reemplaza en el inicio (vuelve al desactivarla).")
                    }

                    Hint {
                        visible: Bridge.otherX11
                        text: Bridge.backend === "xfce"
                              ? Tr.t("WLSelector dibuja la carpeta Escritorio encima del vídeo y oculta los iconos de XFCE (vuelven al desactivarlo). Tienen su ")
                                + Tr.t("propia colocación: no siguen las posiciones de XFCE. Necesita el compositor de XFCE, que viene activado.")
                              : Bridge.backend === "lxqt"
                              ? Tr.t("WLSelector sustituye al escritorio de pcmanfm-qt (vuelve al desactivarlo) e imita sus iconos, ajustes y posiciones, encima ")
                                + Tr.t("del vídeo. Necesita un compositor, por ejemplo picom.")
                              : Tr.t("WLSelector dibuja la carpeta Escritorio encima del fondo. Necesita un compositor (por ejemplo picom) y no funciona en ")
                                + Tr.t("gestores de ventanas de mosaico, como i3 o bspwm.")
                    }
                }
                Item { Layout.preferredHeight: 20 }
            }
        }
    }
}
