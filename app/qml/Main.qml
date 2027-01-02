// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Ventana principal: cabecera con acciones, barra lateral, páginas y barra de estado.
pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Dialogs

ApplicationWindow {
    id: win
    width: 1280
    height: 820
    minimumWidth: Math.max(420, em * 22)
    minimumHeight: Math.max(360, em * 20)
    // Todo se mide en líneas de texto: con la letra del sistema más grande, la ventana se considera estrecha antes.
    FontMetrics { id: metrics; font: Qt.application.font }
    readonly property real em: Math.max(12, metrics.height)
    readonly property bool narrow: width < em * 50
    visible: true
    title: "WLSelector"
    // Modo oscuro fuera de KDE cuando el sistema no da una paleta oscura (p. ej. niri): ver main.cpp.
    // En el diseño Dark Aero (wlAero), los de aeroColors (main.go): grises más claros.
    palette.window: wlDark ? (wlAero ? "#1b1d21" : "#17171a") : undefined
    palette.windowText: wlDark ? (wlAero ? "#f0f2f4" : "#ece8e3") : undefined
    palette.base: wlDark ? (wlAero ? "#121316" : "#111113") : undefined
    palette.alternateBase: wlDark ? (wlAero ? "#26292f" : "#1c1c20") : undefined
    palette.text: wlDark ? (wlAero ? "#f0f2f4" : "#ece8e3") : undefined
    palette.placeholderText: wlDark ? (wlAero ? "#a5adb6" : "#8f8b86") : undefined
    palette.button: wlDark ? (wlAero ? "#3b4048" : "#26262b") : undefined
    palette.buttonText: wlDark ? (wlAero ? "#f0f2f4" : "#ece8e3") : undefined
    palette.toolTipBase: wlDark ? (wlAero ? "#3b4048" : "#26262b") : undefined
    palette.toolTipText: wlDark ? (wlAero ? "#f0f2f4" : "#ece8e3") : undefined
    palette.highlight: wlDark ? win.accent : undefined
    palette.highlightedText: wlDark ? (wlAero ? "#0b211d" : "#141210") : undefined
    palette.link: wlDark ? win.accent : undefined
    palette.light: wlDark ? "#343a44" : undefined
    palette.midlight: wlDark ? "#2c323b" : undefined
    palette.mid: wlDark ? "#22272e" : undefined
    palette.dark: wlDark ? "#101216" : undefined
    palette.shadow: wlDark ? "#000000" : undefined
    palette.disabled.windowText: wlDark ? (wlAero ? "#89929c" : "#6b727c") : undefined
    palette.disabled.text: wlDark ? (wlAero ? "#89929c" : "#6b727c") : undefined
    palette.disabled.buttonText: wlDark ? (wlAero ? "#89929c" : "#6b727c") : undefined
    // El fondo de pantalla actual va detrás de la ventana (desenfocado y oscurecido) y de él sale el color de acento. En
    // Dark Aero, un degradado gris y el acento fijo, verde agua.
    readonly property string currentThumb: {
        for (const w of Bridge.wallpapers)
            if (w.id === Bridge.currentId) return w.thumb || ""
        return ""
    }
    readonly property color accent: {
        if (wlAero)
            return "#7ed8c1"
        const c = wlDark && currentThumb !== "" ? Bridge.accentOf(currentThumb) : ""
        return c !== "" ? c : "#39c5bb"
    }
    readonly property color hairline: Qt.rgba(palette.windowText.r, palette.windowText.g, palette.windowText.b, wlAero ? 0.13 : 0.14)
    background: wlAero ? aeroBackground : wallpaperBackground
    FondoVentana {
        id: wallpaperBackground
        visible: !wlAero
        source: !wlAero && win.currentThumb !== "" ? "file://" + win.currentThumb + "?v=" + Bridge.thumbVersion : ""
    }
    Rectangle {
        id: aeroBackground
        visible: wlAero
        color: win.palette.window
        gradient: wlDark ? aeroShading : null
        Gradient {
            id: aeroShading
            GradientStop { position: 0; color: "#30333a" }
            GradientStop { position: 0.24; color: "#23262c" }
            GradientStop { position: 1; color: "#17191d" }
        }
    }

    // La pantalla de la ventana es el destino por defecto de «Aplicar» («donde está el ratón»).
    onScreenChanged: Bridge.hostScreen = screen ? screen.name : ""
    Component.onCompleted: Bridge.hostScreen = screen ? screen.name : ""

    // --page=N abre la ventana en esa página (0 Biblioteca · 1 Workshop · 2 Ajustes · 3 Acerca de).
    // --link=<enlace>: abre «Descargar con enlace» con ese enlace ya analizado (p. ej. desde el navegador).
    readonly property string startLink: {
        for (const a of Qt.application.arguments)
            if (a.startsWith("--link=")) return a.slice(7)
        return ""
    }
    property int pageIndex: {
        for (const a of Qt.application.arguments)
            if (a.startsWith("--page=")) return Math.max(0, Math.min(3, parseInt(a.slice(7)) || 0))
        return 0
    }
    property string statusText: ""
    property bool statusIsError: false
    property var undoRemoved: null      // { path, name } del último fondo quitado

    function notify(text, isError) {
        statusText = text
        statusIsError = isError
        statusTimer.restart()
    }
    function nameOf(id) {
        for (const w of Bridge.wallpapers) if (w.id === id) return w.name
        return ""
    }
    function undoRemove() {
        if (!undoRemoved) return
        Bridge.importPaths([undoRemoved.path])
        undoRemoved = null
    }

    Timer { id: statusTimer; interval: win.statusIsError ? 8000 : 5000; onTriggered: { if (!Bridge.busy) win.statusText = ""; win.undoRemoved = null } }

    Connections {
        target: Bridge
        function onNotice(text, isError) { win.notify(text, isError) }
        function onError(msg) { win.notify(msg, true) }
        function onApplied(ok, id, msg) {
            win.notify(ok ? Tr.t("Fondo aplicado: ") + win.nameOf(id) : Tr.t("No se pudo aplicar: ") + msg, !ok)
        }
        function onLargeVideosFound(videos, paths) { videoDialog.openFor(videos, paths) }
        function onAdjustReady(info) { adjustDialog.openFor(info) }
        function onSceneReady(info) { sceneDialog.openFor(info) }
        function onOptimizeOffer(videos) { videoDialog.openFor(videos, null) }
        function onSteamLoginNeeded() { steamLoginDialog.begin() }
        function onRemoved(id, path) {
            const name = path.split("/").pop()
            win.undoRemoved = { path: path, name: name }
            win.notify(Tr.t("Quitado de la biblioteca: ") + name + Tr.t(" (el archivo sigue en su carpeta)"), false)
        }
    }

    // Atajos globales de la ventana
    Shortcut { sequences: [StandardKey.Find]; onActivated: { win.pageIndex = 0; library.focusSearch() } }
    Shortcut { sequences: [StandardKey.Open]; onActivated: filesDialog.open() }
    Shortcut { sequence: "Ctrl+Shift+O"; onActivated: folderDialog.open() }
    Shortcut { sequences: [StandardKey.Refresh]; onActivated: Bridge.refresh() }
    Shortcut { sequences: [StandardKey.Undo]; enabled: win.undoRemoved !== null; onActivated: win.undoRemove() }
    Shortcut { sequences: [StandardKey.Quit]; onActivated: Qt.quit() }
    Shortcut { sequence: "Ctrl+H"; onActivated: Bridge.openHud() }

    FileDialog {
        id: filesDialog
        title: Tr.t("Añadir imágenes y vídeos")
        fileMode: FileDialog.OpenFiles
        nameFilters: [Tr.t("Imágenes y vídeos (*.png *.jpg *.jpeg *.webp *.bmp *.gif *.avif *.tiff *.mp4 *.mkv *.webm *.mov *.avi *.m4v)"),
                      Tr.t("Escenas de Wallpaper Engine (project.json)"), Tr.t("Todos los archivos (*)")]
        onAccepted: Bridge.importPaths(selectedFiles)
    }
    FolderDialog {
        id: folderDialog
        title: Tr.t("Añadir una carpeta de fondos")
        onAccepted: Bridge.importPaths([selectedFolder])
    }

    AdjustDialog { id: adjustDialog }
    SceneDialog { id: sceneDialog }
    SteamLoginDialog { id: steamLoginDialog }

    // Versión portable en modo prueba: al cerrar con un fondo de prueba puesto, se pregunta si quitarlo ya.
    property bool trialAsked: false
    onClosing: (close) => {
        if (Bridge.trialMode && Bridge.trialActive && !trialAsked) {
            close.accepted = false
            trialCloseDialog.open()
        }
    }
    Connections {
        target: Bridge
        function onTrialEnded(quit) { if (quit) { win.trialAsked = true; win.close() } }
        function onQuitRequested() { Qt.quit() }     // «Reiniciar WLSelector» tras actualizar
    }
    Dialogo {
        id: trialCloseDialog
        wanted: 520
        title: Tr.t("¿Quitar el fondo de prueba?")
        Texto {
            text: Tr.t("Estás probando WLSelector desde la versión portable: el fondo que pusiste es solo para esta sesión.<br><br>")
                  + Tr.t("<b>Quitar el fondo</b>: el escritorio queda ahora mismo como estaba antes de probar WLSelector.<br><br>")
                  + Tr.t("<b>Dejarlo hasta cerrar sesión</b>: se queda hasta que cierres la sesión o reinicies; al volver a entrar, ")
                  + Tr.t("el escritorio estará como antes (aunque el pendrive ya no esté conectado).")
                  + (Bridge.otherManagers.length
                     ? "<br><br>" + Bridge.otherManagers.join(", ") + Tr.t(" sigue activo: no se ha desactivado nada.")
                     : "")
        }
        footer: DialogButtonBox {
            Button { text: Tr.t("Cancelar"); DialogButtonBox.buttonRole: DialogButtonBox.RejectRole }
            Button {
                text: Tr.t("Dejarlo hasta cerrar sesión")
                DialogButtonBox.buttonRole: DialogButtonBox.ActionRole
                onClicked: { win.trialAsked = true; trialCloseDialog.close(); win.close() }
            }
            Button {
                text: Tr.t("Quitar el fondo")
                icon.name: "edit-undo"
                enabled: !Bridge.busy
                DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole
            }
        }
        onAccepted: Bridge.endTrial(true)
    }

    // Contenido para adultos del Workshop de Steam: desactivado al principio; para activarlo hay que confirmar la edad.
    Dialogo {
        id: adultDialog
        property var after: null           // qué hacer si se activa (p. ej. volver a analizar el enlace)
        function ask(then) { after = then || null; adultAge.checked = false; open() }
        wanted: 480
        title: Tr.t("Contenido para adultos")
            Texto {
                text: Tr.t("Algunos fondos del Workshop de Wallpaper Engine están clasificados como <b>Questionable</b> ")
                      + Tr.t("(sugerente) o <b>Mature</b> (solo para adultos). Al activarlo, WLSelector te dejará verlos y descargarlos.")
            }
            Casilla { id: adultAge; text: Tr.t("Confirmo que soy mayor de edad") }
        footer: DialogButtonBox {
            Button { text: Tr.t("Cancelar"); DialogButtonBox.buttonRole: DialogButtonBox.RejectRole }
            Button {
                text: Tr.t("Activar")
                enabled: adultAge.checked
                DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole
            }
        }
        onAccepted: {
            Bridge.setSteamAdult(true)
            if (after) Qt.callLater(after)
        }
    }
    LinkDialog {
        id: linkDialog
        Component.onCompleted: if (win.startLink !== "") Qt.callLater(() => linkDialog.openWith(win.startLink))
    }

    // Vídeos que conviene convertir (al importar) o vídeo a optimizar (menú contextual): más grandes que la pantalla,
    // con demasiados fotogramas o en un formato que la gráfica no decodifica. Se elige el tamaño y el formato; los
    // formatos son los que la gráfica decodifica (Bridge.hardware.formats), con el más conveniente marcado.
    Dialogo {
        id: videoDialog
        property var videos: []
        property var paths: null           // null = vídeos que ya están en la biblioteca
        property var formats: []
        property string codec: ""
        readonly property bool importing: paths !== null
        readonly property int targetH: Math.min(Bridge.screenHeight, Bridge.screenWidth)
        readonly property bool anyLarge: videos.some(v => v.width > Bridge.screenWidth || v.height > Bridge.screenHeight)
        readonly property bool anyFast: videos.some(v => v.fps > 31)
        readonly property bool any60: videos.some(v => v.fps >= 50)
        readonly property var unsuited: videos.filter(v => v.suits === false)
        readonly property var card: Bridge.primaryCard()
        readonly property bool hwDecodes: Object.keys(Bridge.hardware.decode || {}).length > 0
        function openFor(v, p) {
            videos = v; paths = p
            formats = Bridge.hardware.formats || []
            const pick = formats.find(f => f.id === Bridge.codecPolicy) || formats.find(f => f.recommended) || formats[0]
            codec = pick ? pick.id : "h264"
            if (anyLarge || anyFast) opt30.checked = true
            else optOrig.checked = true
            remember.checked = false
            open()
        }
        function codecList(list) {
            return [...new Set(list.map(v => v.codecName || Bridge.codecName(v.codec)))].join(", ")
        }
        wanted: 600
        title: anyLarge
               ? (videos.length === 1 ? Tr.t("Vídeo más grande que tu pantalla")
                                      : videos.length + Tr.t(" vídeos más grandes que tu pantalla"))
               : unsuited.length > 0
                 ? (videos.length === 1 ? Tr.t("Vídeo en un formato que tu gráfica no decodifica")
                                        : videos.length + Tr.t(" vídeos en formatos que tu gráfica no decodifica"))
                 : Tr.t("Vídeo con demasiados fotogramas")

            Texto {
                visible: videoDialog.anyLarge || videoDialog.anyFast
                text: Tr.t("Tu pantalla es de ") + Bridge.screenWidth + "×" + Bridge.screenHeight + ". "
                      + (videoDialog.anyLarge
                         ? Tr.t("No verás la diferencia, pero un vídeo más grande gasta más batería y más memoria.")
                         : Tr.t("A 30 fps el fondo se ve casi igual y el escritorio trabaja la mitad."))
            }
            Texto {
                visible: videoDialog.unsuited.length > 0
                text: (videoDialog.hwDecodes && videoDialog.card
                       ? Tr.t("Tu gráfica (") + videoDialog.card.label + Tr.t(") no decodifica ") + videoDialog.codecList(videoDialog.unsuited)
                         + Tr.t(": lo haría el procesador, que gasta más batería y puede ir a tirones. ")
                       : Tr.t("Tu gráfica no decodifica vídeo, así que lo hace el procesador: ")
                         + videoDialog.codecList(videoDialog.unsuited) + Tr.t(" le cuesta más que H.264. "))
                      + Tr.t("Conviértelo a un formato de la lista de abajo.")
            }
            ColumnLayout {
                Layout.fillWidth: true
                spacing: 2
                Repeater {
                    model: videoDialog.videos.slice(0, 5)
                    Texto {
                        id: videoLine
                        required property var modelData
                        text: "• " + videoLine.modelData.name + "  —  " + videoLine.modelData.width + "×" + videoLine.modelData.height
                              + " · " + Math.round(videoLine.modelData.fps) + Tr.t(" fps · ") + (videoLine.modelData.codecName || videoLine.modelData.codec)
                              + (videoLine.modelData.bits > 8 ? " " + videoLine.modelData.bits + Tr.t(" bits") : "")
                              + (videoLine.modelData.suits === false ? Tr.t("  ✗ tu gráfica no lo decodifica") : "")
                    }
                }
                Label {
                    visible: videoDialog.videos.length > 5
                    opacity: 0.75
                    text: Tr.t("…y ") + (videoDialog.videos.length - 5) + Tr.t(" más")
                }
            }

            Texto { text: Tr.t("Tamaño"); font.weight: Font.DemiBold; Layout.topMargin: 4 }
            ButtonGroup { id: choiceGroup }
            Opcion {
                id: opt30
                ButtonGroup.group: choiceGroup
                text: Tr.t("Convertir a ") + videoDialog.targetH + Tr.t("p · 30 fps (recomendado)")
            }
            Opcion {
                id: opt60
                ButtonGroup.group: choiceGroup
                visible: videoDialog.any60 && videoDialog.anyLarge
                text: Tr.t("Convertir a ") + videoDialog.targetH + Tr.t("p · 60 fps (más fluido, más consumo)")
            }
            Opcion {
                id: optOrig
                ButtonGroup.group: choiceGroup
                visible: videoDialog.unsuited.length > 0
                text: Tr.t("Mantener el tamaño y los fps; solo cambiar el formato")
                      + (videoDialog.anyLarge || videoDialog.anyFast ? "" : Tr.t(" (recomendado)"))
            }
            Opcion {
                id: optKeep
                ButtonGroup.group: choiceGroup
                text: videoDialog.importing ? Tr.t("Importar tal cual") : Tr.t("Dejarlo como está")
            }

            Texto {
                visible: !optKeep.checked
                text: Tr.t("Formato") + (videoDialog.card ? Tr.t(" (según tu gráfica: ") + videoDialog.card.label + ")" : "")
                font.weight: Font.DemiBold
                Layout.topMargin: 4
            }
            ColumnLayout {                     // grupo propio: los botones de un mismo padre se excluyen entre sí
                Layout.fillWidth: true
                visible: !optKeep.checked
                spacing: 0
                Repeater {
                    model: videoDialog.formats
                    Opcion {
                        id: codecOption
                        required property var modelData
                        checked: videoDialog.codec === codecOption.modelData.id
                        onToggled: if (checked) videoDialog.codec = codecOption.modelData.id
                        text: "<b>" + codecOption.modelData.name + "</b>" + (codecOption.modelData.recommended ? Tr.t(" (recomendado)") : "")
                              + " — " + Tr.t(codecOption.modelData.detail) + (codecOption.modelData.hw ? Tr.t("; tu gráfica lo decodifica") : "")
                    }
                }
            }
            Texto {
                opacity: 0.75
                visible: !optKeep.checked
                text: Tr.t("Se crea una copia junto al original, p. ej. «nombre (") + videoDialog.targetH
                      + Tr.t("p30).mp4», y la biblioteca usa la copia. El original no se modifica ni se borra.")
            }
            Casilla {
                id: remember
                visible: videoDialog.importing
                text: Tr.t("Recordar mi elección (se puede cambiar en Ajustes)")
            }
        footer: DialogButtonBox {
            Button { text: Tr.t("Cancelar"); DialogButtonBox.buttonRole: DialogButtonBox.RejectRole }
            Button {
                text: videoDialog.importing ? Tr.t("Importar") : (optKeep.checked ? Tr.t("Cerrar") : Tr.t("Convertir"))
                highlighted: true
                DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole
            }
        }
        onAccepted: {
            const choice = optKeep.checked ? "keep" : opt60.checked ? "60" : optOrig.checked ? "orig" : "30"
            const f = formats.find(f => f.id === codec)
            const c = !f || f.recommended ? "auto" : codec   // el recomendado se guarda como «auto»: sigue a la gráfica
            if (importing) Bridge.importWithChoice(paths, videos, choice, c, remember.checked)
            else if (choice !== "keep") Bridge.optimizeVideos(videos, choice, c)
        }
    }

    Dialogo {
        id: removeDialog
        property var target: null
        wanted: 460
        title: Tr.t("¿Quitar de la biblioteca?")
        Texto {
            text: removeDialog.target
                  ? "«" + removeDialog.target.name + Tr.t("» dejará de aparecer en WLSelector.\n\nEl archivo no se borra: sigue en su carpeta y puedes deshacerlo con Ctrl+Z.")
                  : ""
        }
        footer: DialogButtonBox {
            Button { text: Tr.t("Cancelar"); DialogButtonBox.buttonRole: DialogButtonBox.RejectRole }
            Button { text: Tr.t("Quitar"); icon.name: "list-remove"; DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole }
        }
        onAccepted: if (target) Bridge.removeWallpaper(target.id)
        onClosed: library.focusGrid()
    }

    // Arrastrar archivos o carpetas sobre la ventana = importar
    DropArea {
        id: drop
        anchors.fill: parent
        onDropped: (d) => { if (d.hasUrls) Bridge.importPaths(d.urls) }
        Rectangle {
            anchors.fill: parent
            anchors.margins: 8
            z: 100
            visible: drop.containsDrag
            radius: 2
            color: Qt.rgba(win.palette.highlight.r, win.palette.highlight.g, win.palette.highlight.b, 0.15)
            border.width: 2
            border.color: win.palette.highlight
            Texto { anchors.centerIn: parent; width: parent.width - 32; horizontalAlignment: Text.AlignHCenter; text: Tr.t("Suelta para añadir a la biblioteca"); size: 1.5 }
        }
    }

    readonly property var pages: [
        { text: Tr.t("Biblioteca"), icon: "biblioteca", hint: Tr.t("Tus fondos") },
        { text: Tr.t("Workshop"), icon: "workshop", hint: Tr.t("Buscar y descargar fondos") },
        { text: Tr.t("Ajustes"), icon: "ajustes", hint: "" },
        { text: Tr.t("Acerca de"), icon: "acerca", hint: "" }
    ]
    function iconUrl(name) { return Qt.resolvedUrl("iconos/" + name + ".svg") }
    function showChangelog() { changelogDialog.open() }

    // Novedades de la versión: se abren solas la primera vez tras actualizar, y desde Ajustes → Actualizaciones.
    Dialogo {
        id: changelogDialog
        wanted: 560
        title: Bridge.changelog.length ? Tr.t("Novedades de WLSelector ") + Bridge.changelog[0].version : ""
        Repeater {
            model: Bridge.changelog.slice(0, 5)
            delegate: ColumnLayout {
                required property var modelData
                required property int index
                Layout.fillWidth: true
                spacing: 6
                Texto {
                    visible: index > 0
                    Layout.topMargin: 8
                    font.weight: Font.DemiBold
                    text: Tr.t("Versión ") + modelData.version
                }
                Repeater {
                    model: modelData[Tr.lang] || modelData.es
                    delegate: Texto {
                        required property string modelData
                        Layout.fillWidth: true
                        text: "•  " + modelData
                    }
                }
            }
        }
        footer: DialogButtonBox {
            Button { text: Tr.t("Entendido"); DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole }
        }
        onClosed: Bridge.changelogSeen()
    }
    Timer {
        // Cuando la ventana ya se ve (un diálogo abierto antes no se coloca bien).
        interval: 600
        running: Bridge.changelogAtStart
        onTriggered: if (Bridge.changelogAtStart && !changelogDialog.visible) changelogDialog.open()
    }

    GridLayout {
        anchors.fill: parent
        columns: win.narrow ? 1 : 2
        columnSpacing: 0
        rowSpacing: 0

        // Con poco sitio, las páginas van en pestañas arriba en vez de en la barra lateral.
        TabBar {
            visible: win.narrow
            Layout.fillWidth: true
            currentIndex: win.pageIndex
            Repeater {
                model: win.pages
                TabButton { id: pageTab; required property var modelData; required property int index; text: modelData.text; icon.source: win.iconUrl(modelData.icon); onClicked: win.pageIndex = index }
            }
        }

        // Barra lateral: el nombre arriba y las secciones con su icono.
        Pane {
            visible: !win.narrow
            Layout.fillHeight: true
            Layout.preferredWidth: Math.max(win.em * 13, quickButton.implicitWidth + 24)
            padding: 12
            topPadding: 18
            background: Rectangle {
                color: wlAero ? "transparent" : Qt.rgba(0, 0, 0, 0.22)
                SkeuoSurface {                           // Dark Aero: la barra, de plástico hundido
                    visible: wlAero
                    anchors.fill: parent
                    radius: 0
                    body: wlDark ? "#24262b" : win.palette.alternateBase
                    recessed: true
                }
                Rectangle {                              // borde derecho
                    visible: !wlAero
                    anchors { top: parent.top; bottom: parent.bottom; right: parent.right }
                    width: 1
                    color: win.hairline
                }
            }
            ColumnLayout {
                anchors.fill: parent
                spacing: 4
                RowLayout {
                    Layout.leftMargin: 6
                    Layout.bottomMargin: 18
                    spacing: 10
                    Item {                               // marca: un rombo del color de acento con una «W»
                        width: win.em * 2
                        height: width
                        Rectangle {
                            anchors.centerIn: parent
                            width: parent.width * 0.72
                            height: width
                            rotation: 45
                            color: win.palette.highlight
                        }
                        Label {
                            anchors.centerIn: parent
                            text: "W"
                            font.weight: Font.Black
                            font.pixelSize: parent.height * 0.56
                            color: win.palette.highlightedText
                        }
                    }
                    ColumnLayout {
                        spacing: 0
                        Texto { text: "WLSELECTOR"; size: 1.1; font.weight: Font.Bold; font.letterSpacing: 1.5; wrapMode: Text.NoWrap }
                        Texto {
                            text: Bridge.portable ? "portable" : (Bridge.loaded ? Bridge.wallpapers.length + Tr.t(" fondos") : "")
                            size: 0.9
                            opacity: 0.72
                            wrapMode: Text.NoWrap
                        }
                    }
                }
                Item {                                   // las secciones, unidas por una línea fina (como un árbol)
                    Layout.fillWidth: true
                    implicitHeight: navList.implicitHeight
                    Rectangle {
                        x: 5
                        width: 1
                        anchors { top: parent.top; bottom: parent.bottom; topMargin: 14; bottomMargin: 14 }
                        color: win.hairline
                    }
                    ColumnLayout {
                        id: navList
                        anchors { left: parent.left; right: parent.right }
                        spacing: 2
                        Repeater {
                            model: win.pages
                            ItemDelegate {
                                id: pageItem
                                required property var modelData
                                required property int index
                                Layout.fillWidth: true
                                text: pageItem.modelData.text
                                icon.source: win.iconUrl(pageItem.modelData.icon)
                                highlighted: win.pageIndex === pageItem.index
                                onClicked: win.pageIndex = pageItem.index
                            }
                        }
                    }
                }
                Item { Layout.fillHeight: true }
                Button {                                 // la acción más usada, siempre a mano
                    id: quickButton
                    Layout.fillWidth: true
                    text: Tr.t("Selector rápido")
                    icon.source: win.iconUrl("selector")
                    highlighted: true
                    onClicked: Bridge.openHud()
                    ToolTip.visible: hovered
                    ToolTip.text: Tr.t("Cambiar de fondo con el carrusel a pantalla completa (") + Bridge.shortcut + Tr.t(" desde cualquier lugar)")
                }
            }
        }

        ColumnLayout {
            Layout.fillWidth: true
            Layout.fillHeight: true
            spacing: 0

            // Lo primero que se ve: los pasos para usar Wallpaper Engine (iniciar sesión en Steam e instalarlo), hasta
            // que estén hechos o el usuario lo oculte («No uso Wallpaper Engine»).
            TarjetaSteam {
                id: steamBanner
                closable: true
                visible: !Bridge.steamHidden && step !== "ready" && win.pageIndex !== 2   // Ajustes ya la tiene en su sección
                Layout.leftMargin: win.narrow ? 10 : 24
                Layout.rightMargin: win.narrow ? 10 : 20
                Layout.topMargin: win.narrow ? 8 : 14
            }

            // Cabecera de la página: su título y sus acciones.
            RowLayout {
                Layout.fillWidth: true
                Layout.leftMargin: win.narrow ? 10 : 24
                Layout.rightMargin: win.narrow ? 10 : 20
                Layout.topMargin: win.narrow ? 8 : 16
                spacing: 8
                ColumnLayout {
                    spacing: 0
                    Layout.fillWidth: true
                    Texto {
                        text: win.pages[win.pageIndex].text
                        size: 1.7
                        font.weight: Font.Bold
                        wrapMode: Text.NoWrap
                        elide: Text.ElideRight
                    }
                    Texto {
                        visible: text !== "" && !win.narrow
                        text: win.pageIndex === 0 && Bridge.loaded
                              ? Bridge.wallpapers.length + Tr.t(" fondos · doble clic o «Aplicar» para ponerlo de fondo")
                              : win.pages[win.pageIndex].hint
                        opacity: 0.72
                        size: 0.9
                        wrapMode: Text.NoWrap
                        elide: Text.ElideRight
                    }
                }
                Button {
                    text: Tr.t("Añadir")
                    icon.source: win.iconUrl("anadir")
                    visible: win.pageIndex === 0         // solo en la Biblioteca
                    onClicked: addMenu.popup(this, 0, height + 4)
                    ToolTip.visible: hovered && !addMenu.visible
                    ToolTip.text: Tr.t("Añadir imágenes y vídeos de tu equipo a la biblioteca")
                    Menu {
                        id: addMenu
                        MenuItem { text: Tr.t("Archivos…   (Ctrl+O)"); icon.name: "document-open"; onTriggered: filesDialog.open() }
                        MenuItem { text: Tr.t("Carpeta…   (Ctrl+Mayús+O)"); icon.name: "folder-add"; onTriggered: folderDialog.open() }
                        MenuSeparator { visible: Bridge.defaultFolder !== "" }
                        MenuItem {
                            text: Tr.t("Abrir «Mis fondos» (") + Bridge.folderName + ")"
                            icon.name: "folder-pictures"
                            visible: Bridge.defaultFolder !== ""
                            height: visible ? implicitHeight : 0
                            onTriggered: Bridge.openDefaultFolder()
                        }
                    }
                }
                Button {
                    // Descargar un fondo desde un enlace (YouTube, Reddit, un vídeo directo…).
                    id: linkButton
                    text: win.narrow ? Tr.t("Enlace") : Tr.t("Descargar con enlace")
                    icon.source: win.iconUrl("enlace")
                    visible: win.pageIndex === 0         // solo en la Biblioteca, junto a «Añadir»
                    onClicked: linkDialog.openWith("")
                    ToolTip.visible: hovered
                    ToolTip.text: Tr.t("Descarga un fondo (también animado) desde un enlace: YouTube, Reddit, una página con vídeo o un archivo directo. Eliges el formato.")
                }
                Button {
                    text: Tr.t("Selector")
                    icon.source: win.iconUrl("selector")
                    visible: win.narrow && win.pageIndex === 0  // con barra lateral, está abajo en ella
                    highlighted: true
                    onClicked: Bridge.openHud()
                }
            }

            // Versión nueva en GitHub (cmd/wlselector-gui/actualizar.go): actualizar el AppImage integrado.
            Rectangle {
                id: updateBanner
                readonly property string state: Bridge.updateState
                visible: (state === "available" && !Bridge.updateDismissed) || state === "downloading" || state === "installing"
                         || state === "done" || state === "terminal" || (state === "error" && Bridge.updateVersion !== "")
                Layout.fillWidth: true
                Layout.margins: win.narrow ? 10 : 16
                Layout.bottomMargin: 0
                implicitHeight: updateRow.implicitHeight + 16
                radius: 2
                readonly property bool failed: state === "error" || state === "terminal"
                color: failed ? Qt.rgba(0.88, 0.34, 0.37, 0.10) : Qt.rgba(win.accent.r, win.accent.g, win.accent.b, 0.10)
                border.color: failed ? Qt.rgba(0.88, 0.34, 0.37, 0.6) : Qt.rgba(win.accent.r, win.accent.g, win.accent.b, 0.5)
                RowLayout {
                    id: updateRow
                    anchors { fill: parent; margins: 8; leftMargin: 12 }
                    spacing: 10
                    Texto {
                        text: updateBanner.failed ? "⚠" : "◆"; size: 1.1; Layout.fillWidth: false
                        color: updateBanner.failed ? "#e0575e" : win.accent
                    }
                    Texto {
                        text: {
                            const v = "WLSelector " + Bridge.updateVersion
                            switch (updateBanner.state) {
                            case "downloading": return Tr.t("Descargando ") + v + "…  " + Bridge.updateProgress + " %"
                            case "installing": return Tr.t("Instalando ") + v + "…"
                            case "done": return "<b>" + v + Tr.t(" instalado.</b> Reinicia WLSelector para usarlo (el fondo que tienes puesto sigue igual).")
                            case "error": case "terminal": return Bridge.updateError
                            }
                            return "<b>" + Tr.t("Hay una versión nueva: ") + v + "</b>"
                                   + (Bridge.updateTest ? Tr.t(" (de prueba)") : "") + Tr.t(". Tienes la ") + Bridge.updateCurrent + "."
                        }
                    }
                    ProgressBar {
                        visible: updateBanner.state === "downloading"
                        from: 0; to: 100; value: Bridge.updateProgress
                        Layout.preferredWidth: win.em * 10
                    }
                    BusyIndicator {
                        running: updateBanner.state === "installing"
                        visible: running
                        Layout.preferredHeight: 24
                        Layout.preferredWidth: 24
                    }
                    Button {
                        text: Tr.t("Novedades")
                        flat: true
                        visible: updateBanner.state === "available" && Bridge.updatePage !== ""
                        onClicked: Qt.openUrlExternally(Bridge.updatePage)
                        ToolTip.visible: hovered
                        ToolTip.text: Tr.t("Abre en el navegador la página de esta versión en GitHub")
                    }
                    Button {
                        text: updateBanner.state === "done" ? Tr.t("Reiniciar WLSelector")
                            : updateBanner.state === "error" ? Tr.t("Reintentar") : Tr.t("Actualizar")
                        highlighted: true
                        visible: updateBanner.state === "available" || updateBanner.state === "done"
                                 || updateBanner.state === "error"
                        onClicked: updateBanner.state === "done" ? Bridge.restartApp()
                                 : updateBanner.state === "error" ? Bridge.checkUpdate() : Bridge.installUpdate()
                        ToolTip.visible: hovered && updateBanner.state === "available"
                        ToolTip.text: Tr.t("Descarga la versión nueva desde GitHub, comprueba que llegó entera y la pone en lugar de la que tienes")
                    }
                    ToolButton {
                        text: "✕"
                        visible: updateBanner.state === "available" || updateBanner.failed || updateBanner.state === "done"
                        onClicked: updateBanner.state === "available" ? Bridge.dismissUpdate() : Bridge.updateState = ""
                        ToolTip.visible: hovered
                        ToolTip.text: Tr.t("Ahora no")
                    }
                }
            }

            // AppImage sin integrar: ofrecer integrarlo (o cambiar el integrado por este).
            Rectangle {
                id: appImageBanner
                visible: Bridge.appImageOffer !== ""
                Layout.fillWidth: true
                Layout.margins: win.narrow ? 10 : 16
                Layout.bottomMargin: 0
                implicitHeight: appImageRow.implicitHeight + 16
                radius: 2
                color: Qt.rgba(win.accent.r, win.accent.g, win.accent.b, 0.10)
                border.color: Qt.rgba(win.accent.r, win.accent.g, win.accent.b, 0.5)
                RowLayout {
                    id: appImageRow
                    anchors { fill: parent; margins: 8; leftMargin: 12 }
                    spacing: 10
                    Texto { text: "◆"; size: 1.1; color: win.accent; Layout.fillWidth: false }
                    Texto {
                        text: Bridge.appImageOffer === "actualizar"
                              ? Tr.t("<b>Este AppImage no es el integrado.</b> El del menú de aplicaciones es otro (quizá de una versión ")
                                + Tr.t("anterior). ¿Integrar este en su lugar?")
                              : Tr.t("<b>¿Integrar WLSelector en el sistema?</b> Lo copia a ~/Applications y lo añade al menú de ")
                                + Tr.t("aplicaciones, con el atajo Meta+Alt+W y lo que necesite tu escritorio. Se abre una terminal.")
                    }
                    Button {
                        text: Bridge.appImageOffer === "actualizar" ? Tr.t("Integrar este") : Tr.t("Integrar")
                        highlighted: true
                        onClicked: Bridge.integrateAppImage()
                    }
                    Button {
                        text: Tr.t("No volver a preguntar")
                        flat: true
                        onClicked: Bridge.dismissAppImage(true)
                    }
                    ToolButton {
                        text: "✕"
                        onClicked: Bridge.dismissAppImage(false)
                        ToolTip.visible: hovered
                        ToolTip.text: Tr.t("Ahora no")
                    }
                }
            }

            // Versión portable: modo prueba y otros programas de fondos (no se desactivan: se avisa).
            Rectangle {
                id: trialBanner
                property bool dismissed: false
                readonly property bool others: Bridge.otherManagers.length > 0
                visible: Bridge.portable && !dismissed && (others || Bridge.trialMode)
                Layout.fillWidth: true
                Layout.margins: win.narrow ? 10 : 16
                Layout.bottomMargin: 0
                implicitHeight: bannerRow.implicitHeight + 16
                radius: 2
                color: others ? Qt.rgba(0.95, 0.65, 0.15, 0.12) : Qt.rgba(0.22, 0.77, 0.73, 0.10)
                border.color: others ? Qt.rgba(0.95, 0.65, 0.15, 0.7) : Qt.rgba(0.22, 0.77, 0.73, 0.5)
                RowLayout {
                    id: bannerRow
                    anchors { fill: parent; margins: 8; leftMargin: 12 }
                    spacing: 10
                    Texto { text: trialBanner.others ? "⚠" : "ℹ"; size: 1.3; color: trialBanner.others ? "#f0a020" : "#39c5bb"; Layout.fillWidth: false }
                    Texto {
                        text: {
                            const who = "<b>" + Bridge.otherManagers.join(", ") + "</b>"
                            if (trialBanner.others && Bridge.trialMode)
                                return who + Tr.t(" está activo: el fondo de WLSelector se pondrá encima mientras pruebas. ")
                                       + Tr.t("Al cerrar WLSelector (eligiendo «Quitar el fondo») o la sesión vuelve el tuyo. No se desactiva nada.")
                            if (trialBanner.others)
                                return who + Tr.t(" también pone fondos: al iniciar sesión puede verse uno u otro. WLSelector no lo desactiva; ")
                                       + Tr.t("si quieres usar solo WLSelector, ciérralo o quítalo de tu arranque.")
                            return Tr.t("<b>Modo prueba:</b> los fondos que pongas son solo para esta sesión y el escritorio volverá a como estaba. ")
                                   + Tr.t("Para que se queden, activa «Mantener el fondo al iniciar sesión» en Ajustes.")
                        }
                    }
                    ToolButton {
                        text: "✕"
                        onClicked: trialBanner.dismissed = true
                        ToolTip.visible: hovered
                        ToolTip.text: Tr.t("Ocultar el aviso")
                    }
                }
            }

            StackLayout {
                Layout.fillWidth: true
                Layout.fillHeight: true
                Layout.margins: win.narrow ? 10 : 16
                Layout.leftMargin: win.narrow ? 10 : 24
                Layout.rightMargin: win.narrow ? 10 : 20
                currentIndex: win.pageIndex

                LibraryPage {
                    id: library
                    onRemoveRequested: (w) => { removeDialog.target = w; removeDialog.open() }
                    Component.onCompleted: focusGrid()
                }
                // Workshop, con la distribución de Skwd-wall (como Ajustes): a la izquierda de dónde (Wallhaven, yande.re o el
                // de Steam, con sus vistas debajo); a la derecha, en un panel con borde fino, lo elegido.
                GridLayout {
                    id: shops
                    property int source: 0                   // 0 Wallhaven · 1 Steam · 2 yande.re (el orden de la pila)
                    property string steamView: "video"       // video | scene | mine
                    readonly property var entries: [
                        { text: Tr.t("Wallhaven"), source: 0, view: "", child: false },
                        { text: "yande.re", source: 2, view: "", child: false },
                        { text: Tr.t("Steam"), source: 1, view: "", child: false },
                        { text: Tr.t("Vídeos"), source: 1, view: "video", child: true },
                        { text: Tr.t("Escenas"), source: 1, view: "scene", child: true },
                        { text: Tr.t("Mis suscripciones"), source: 1, view: "mine", child: true }
                    ]
                    function pick(e) {
                        source = e.source
                        if (e.view !== "") steamView = e.view
                    }
                    function isOn(e) { return e.source === source && (e.view === "" ? e.source !== 1 : e.view === steamView) }
                    columns: win.narrow ? 1 : 2
                    columnSpacing: 18
                    rowSpacing: 10

                    Flow {                                   // con poco sitio: arriba, como filtros
                        visible: win.narrow
                        Layout.fillWidth: true
                        spacing: 6
                        Repeater {
                            model: shops.entries.filter(e => e.source !== 1 || e.child)
                            FilterChip {
                                id: shopChip
                                required property var modelData
                                text: shopChip.modelData.child ? Tr.t("Steam: ") + shopChip.modelData.text : shopChip.modelData.text
                                checked: shops.isOn(shopChip.modelData)
                                onClicked: shops.pick(shopChip.modelData)
                            }
                        }
                    }

                    Item {                                   // la lista: Wallhaven y Steam con sus vistas, como un árbol
                        visible: !win.narrow
                        Layout.alignment: Qt.AlignTop
                        Layout.preferredWidth: win.em * 12
                        Layout.topMargin: 6
                        implicitHeight: shopList.implicitHeight
                        Rectangle {
                            x: 5
                            width: 1
                            anchors { top: parent.top; bottom: parent.bottom; topMargin: 14; bottomMargin: 14 }
                            color: win.hairline
                        }
                        ColumnLayout {
                            id: shopList
                            anchors { left: parent.left; right: parent.right }
                            spacing: 0
                            Repeater {
                                model: shops.entries
                                ItemDelegate {
                                    id: shopItem
                                    required property var modelData
                                    Layout.fillWidth: true
                                    leftInset: shopItem.modelData.child ? 16 : 0
                                    leftPadding: shopItem.modelData.child ? 34 : 18
                                    text: shopItem.modelData.text
                                    icon.source: shopItem.modelData.child ? "" : win.iconUrl(["workshop", "steam", "ilustraciones"][shopItem.modelData.source])
                                    font.weight: shopItem.modelData.child ? Font.Normal : Font.DemiBold
                                    highlighted: shops.isOn(shopItem.modelData)
                                    onClicked: shops.pick(shopItem.modelData)
                                    Rectangle {                  // la rama de las vistas de Steam
                                        visible: shopItem.modelData.child
                                        x: 21
                                        width: 1
                                        height: parent.height
                                        color: win.hairline
                                    }
                                }
                            }
                        }
                    }

                    Rectangle {                              // el panel de lo elegido
                        Layout.fillWidth: true
                        Layout.fillHeight: true
                        radius: 2
                        color: Qt.rgba(0, 0, 0, 0.18)
                        border.width: 1
                        border.color: win.hairline
                        StackLayout {
                            anchors.fill: parent
                            anchors.margins: win.narrow ? 10 : 16
                            currentIndex: shops.source
                            WorkshopPage {
                                onNotify: (text, isError) => win.notify(text, isError)
                            }
                            SteamPage {
                                mine: shops.steamView === "mine"
                                type: shops.steamView === "scene" ? "scene" : "video"
                            }
                            WorkshopPage {
                                shop: Yandere
                                yandere: true
                                onNotify: (text, isError) => win.notify(text, isError)
                            }
                        }
                    }
                }
                SettingsPage { }
                ScrollView {                             // Acerca de
                    id: about
                    clip: true
                    contentWidth: availableWidth
                    ColumnLayout {
                        width: about.availableWidth
                        spacing: 8
                        Texto { text: "WLSelector"; size: 1.95; font.weight: Font.DemiBold }
                        Texto { text: Tr.t("Gestor de fondos de pantalla estáticos y animados para Linux.") }
                        Texto { text: Tr.t("Versión ") + (typeof wlVersion === "undefined" ? "?" : wlVersion); opacity: 0.7 }
                        Texto { text: Tr.t("© 2026 Lost (LostXXI) · github.com/LostXXI/wlselector"); font.weight: Font.DemiBold }
                        Texto {
                            text: Tr.t("Licencia PolyForm Noncommercial 1.0.0: puedes usarlo, estudiarlo y modificarlo libremente para ")
                                  + Tr.t("uso personal y sin ánimo de lucro. Venderlo o usarlo para ganar dinero requiere permiso del autor.")
                            opacity: 0.8
                        }
                        Texto { text: Tr.t("Inspirado visualmente en Aura (github.com/antwny/aura); no reutiliza su código."); opacity: 0.7 }
                    }
                }
            }
        }
    }

    // Barra de estado: fondo actual, backend y mensajes (visibilidad del estado)
    footer: ToolBar {
        background: Rectangle {
            implicitHeight: wlAero ? 48 : 40
            color: wlAero ? "transparent" : Qt.rgba(0, 0, 0, 0.22)
            SkeuoSurface {                               // Dark Aero: de plástico con brillo
                visible: wlAero
                anchors.fill: parent
                radius: 0
                body: wlDark ? "#25282d" : win.palette.alternateBase
                glossy: true
                glow: 0
            }
            Rectangle { visible: !wlAero; anchors { left: parent.left; right: parent.right; top: parent.top } height: 1; color: win.hairline }
        }
        RowLayout {
            anchors.fill: parent
            anchors.leftMargin: 16
            anchors.rightMargin: 16
            spacing: 12
            ColumnLayout {
                // Con poco sitio, los mensajes ocupan el lugar del fondo actual.
                visible: !win.narrow || (win.statusText === "" && !Bridge.taskActive)
                Layout.fillWidth: true
                Layout.horizontalStretchFactor: 2
                spacing: 0
                Texto {
                    text: (Bridge.currentId ? Tr.t("Fondo actual: ") + (win.nameOf(Bridge.currentId) || Tr.t("fuera de la biblioteca"))
                                            : Tr.t("Fondo actual: desconocido"))
                          + (Bridge.screenPicker ? "  (" + Bridge.targetLabel + ")" : "")
                    wrapMode: Text.NoWrap
                    elide: Text.ElideRight
                    ToolTip.visible: currentHover.hovered && truncated
                    ToolTip.text: text
                    HoverHandler { id: currentHover }
                }
                Texto {
                    // Si el fondo está parado, por qué (una ventana que lo tapa, la batería, el modo juego): si no
                    // lo dijera, parecería roto. Si no, el escritorio.
                    readonly property var pauses: Bridge.pauseNote ? Bridge.pauseNote.split("\n") : []
                    text: pauses.length > 0
                          ? "⏸ " + pauses[0] + (pauses.length > 1 ? "  (+" + (pauses.length - 1) + ")" : "")
                          : Bridge.desktopName
                            + (Bridge.backend && Bridge.backend !== "ninguno" ? (Bridge.videoSupported ? Tr.t(" · imágenes y vídeo") : Tr.t(" · solo imágenes")) : "")
                    color: pauses.length > 0 ? (wlDark ? "#f2c46d" : "#8a5a00") : palette.windowText
                    opacity: pauses.length > 0 ? 1 : 0.7
                    size: 0.9
                    wrapMode: Text.NoWrap
                    elide: Text.ElideRight
                    ToolTip.visible: pauseHover.hovered && pauses.length > 0
                    ToolTip.text: Bridge.pauseNote + "\n\n"
                                  + Tr.t("Vuelve solo cuando deja de pasar. Cuándo se pausa se elige en Ajustes → Wallpapers → Vídeo; el modo juego, en Ajustes → Wallpapers → Escenas (ahí puedes decir qué programas no cuentan como juego).")
                    HoverHandler { id: pauseHover }
                }
            }
            ColumnLayout {
                visible: Bridge.taskActive
                Layout.fillWidth: win.narrow
                spacing: 2
                Texto { text: Bridge.taskText + "  " + Bridge.taskProgress + " %"; size: 0.9; wrapMode: Text.NoWrap; elide: Text.ElideMiddle; Layout.maximumWidth: win.narrow ? Infinity : win.em * 20 }
                ProgressBar { from: 0; to: 100; value: Bridge.taskProgress; Layout.fillWidth: true; Layout.preferredWidth: win.em * 14 }
            }
            BusyIndicator {
                running: Bridge.busy
                visible: running
                Layout.preferredHeight: 24
                Layout.preferredWidth: 24
            }
            Texto {                                  // los mensajes largos (errores) ocupan hasta tres líneas
                visible: text !== ""
                text: (win.statusIsError && win.statusText !== "" ? "⚠ " : "") + win.statusText   // no solo el color dice que es un error
                Layout.horizontalStretchFactor: 3
                color: win.statusIsError ? "#e0575e" : win.palette.windowText
                horizontalAlignment: win.narrow ? Text.AlignLeft : Text.AlignRight
                maximumLineCount: 3
                elide: Text.ElideRight
                ToolTip.visible: statusHover.hovered && truncated
                ToolTip.text: text
                HoverHandler { id: statusHover }
            }
            Button {
                text: Tr.t("Deshacer")
                icon.name: "edit-undo"
                visible: win.undoRemoved !== null
                onClicked: win.undoRemove()
            }
        }
    }
}
