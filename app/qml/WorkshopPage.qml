// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Workshop: buscar y descargar fondos de Wallhaven o de yande.re (la misma página, con «shop» y «yandere»). Las
// descargas van a la carpeta de fondos y aparecen solas en la biblioteca. Solo contenido apto (SFW). No se conecta a
// internet hasta abrir esta página.
pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Item {
    id: page

    property QtObject shop: Workshop        // Workshop (Wallhaven) o Yandere
    property bool yandere: false
    readonly property string siteName: yandere ? "yande.re" : "Wallhaven"
    property string sorting: "popular"     // popular | recent | toplist | random
    property bool catGeneral: true
    property bool catAnime: true
    property bool catPeople: true
    property bool forMyScreen: false
    property bool started: false

    signal notify(string text, bool isError)

    function categories() {
        return (catGeneral ? "1" : "0") + (catAnime ? "1" : "0") + (catPeople ? "1" : "0")
    }
    function doSearch() {
        started = true
        page.shop.search(search.text, sorting, categories(),
                        forMyScreen ? Bridge.screenWidth + "x" + Bridge.screenHeight : "")
        grid.positionViewAtBeginning()
    }
    function searchTag(name) {
        details.close()
        search.text = name
        doSearch()
    }
    function shortSize(bytes) { return Bridge.formatSize(bytes) }

    // La primera búsqueda se hace al abrir la página, no al abrir WLSelector.
    onVisibleChanged: if (visible && !started) doSearch()
    Component.onCompleted: if (visible && !started) doSearch()

    Binding { target: page.shop; property: "folder"; value: Bridge.defaultFolder }
    Binding { target: page.shop; property: "libraryPaths"; value: Bridge.wallpapers.map(w => w.path) }

    Connections {
        target: page.shop
        function onDownloadFinished(id, path, applyAfter) {
            if (applyAfter) {
                Bridge.applyFile(path)
            } else {
                // Se añade a la biblioteca enseguida (también si se había eliminado antes).
                Bridge.importPaths([path])
                page.notify(Tr.t("Descargado en «") + Bridge.folderName + "»: " + path.split("/").pop(), false)
            }
        }
        function onDownloadFailed(id, message) { page.notify(Tr.t("No se pudo descargar: ") + message, true) }
    }

    ColumnLayout {
        anchors.fill: parent
        spacing: 12

        RowLayout {
            Layout.fillWidth: true
            spacing: 10
            TextField {
                id: search
                Layout.fillWidth: true
                placeholderText: page.yandere ? Tr.t("Buscar en yande.re: miku, genshin impact, landscape…  (varias, con comas; Enter)")
                                              : Tr.t("Buscar en Wallhaven: miku, cyberpunk, paisaje…  (Enter)")
                Accessible.name: page.yandere ? Tr.t("Buscar en yande.re") : Tr.t("Buscar en Wallhaven")
                ToolTip.visible: page.yandere && hovered && text === ""
                ToolTip.text: Tr.t("yande.re busca por etiquetas en inglés: «miku» encuentra hatsune_miku. Separa varias con comas.")
                onAccepted: page.doSearch()
                Keys.onEscapePressed: { text = ""; page.doSearch() }
            }
            Button {
                text: Tr.t("Buscar")
                icon.name: "search"
                highlighted: true
                onClicked: page.doSearch()
            }
        }

        Flow {
            Layout.fillWidth: true
            spacing: 8
            Desplegable {
                // yande.re sin «Aleatorio»: su orden al azar no devuelve nada en cuanto se busca una etiqueta
                readonly property var ids: page.yandere ? ["popular", "recent", "toplist"] : ["popular", "recent", "toplist", "random"]
                label: Tr.t("Orden")
                model: [Tr.t("Populares"), Tr.t("Recientes"), Tr.t("Top del mes"), Tr.t("Aleatorio")].slice(0, ids.length)
                currentIndex: Math.max(0, ids.indexOf(page.sorting))
                onActivated: { page.sorting = ids[currentIndex]; page.doSearch() }
            }
            Item { width: 6; height: 1 }
            Flow {  // etiqueta + chips: el grupo salta de línea entero (y, si no cabe, se parte)
                visible: !page.yandere      // yande.re es todo anime: no tiene categorías
                width: page.width < win.em * 30 ? parent.width : undefined
                spacing: 8
                rightPadding: 14            // separación entre grupos
                Label { text: Tr.t("Categoría"); height: Math.max(32, implicitHeight + 12); verticalAlignment: Text.AlignVCenter; opacity: 0.7; rightPadding: 2 }
                FilterChip {
                    text: Tr.t("Anime"); autoExclusive: false; checked: page.catAnime
                    onClicked: { page.catAnime = checked; page.doSearch() }
                }
                FilterChip {
                    text: Tr.t("General"); autoExclusive: false; checked: page.catGeneral
                    onClicked: { page.catGeneral = checked; page.doSearch() }
                }
                FilterChip {
                    text: Tr.t("Personas"); autoExclusive: false; checked: page.catPeople
                    onClicked: { page.catPeople = checked; page.doSearch() }
                }
            }
            Flow {  // etiqueta + chips: el grupo salta de línea entero (y, si no cabe, se parte)
                width: page.width < win.em * 30 ? parent.width : undefined
                spacing: 8
                rightPadding: 14            // separación entre grupos
                Label { text: Tr.t("Tamaño"); height: Math.max(32, implicitHeight + 12); verticalAlignment: Text.AlignVCenter; opacity: 0.7; rightPadding: 2 }
                FilterChip {
                    width: page.width < win.em * 30 ? Math.min(implicitWidth, parent.width) : implicitWidth
                    text: Tr.t("Para mi pantalla (") + Bridge.screenWidth + "×" + Bridge.screenHeight + Tr.t(" o más)")
                    autoExclusive: false; checked: page.forMyScreen
                    onClicked: { page.forMyScreen = checked; page.doSearch() }
                }
            }
        }

        Texto {
            opacity: 0.7
            size: 0.9
            text: page.shop.searched
                  ? page.shop.total.toLocaleString(Qt.locale("es_ES"), "f", 0)
                    + (page.yandere ? Tr.t(" ilustraciones en yande.re · solo contenido apto · se guardan en «") : Tr.t(" fondos en Wallhaven · solo contenido apto · se guardan en «"))
                    + Bridge.folderName + Tr.t("» · necesita internet (lo descargado funciona sin conexión)")
                  : (page.yandere ? Tr.t("Ilustraciones de yande.re · solo contenido apto · se guardan en «") : Tr.t("Fondos de wallhaven.cc · solo contenido apto · se guardan en «"))
                    + Bridge.folderName + "»"
        }

        GridView {
            id: grid
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            boundsBehavior: Flickable.StopAtBounds
            readonly property int columns: Math.max(1, Math.floor(width / Math.max(280, win.em * 15)))
            cellWidth: Math.floor(width / columns)
            cellHeight: cellWidth * 10 / 16 + Math.max(56, win.em * 2 + 20)
            model: page.shop.model
            cacheBuffer: cellHeight * 3
            ScrollBar.vertical: ScrollBar { }
            // Siempre hay 3 páginas cargadas por delante de lo que se ve (72 fondos de margen): al bajar
            // casi nunca se llega al final vacío, y si el usuario se queda mirando, se deja de pedir.
            readonly property real pageHeight: Math.ceil(24 / columns) * cellHeight
            function keepAhead() {
                if (count > 0 && contentHeight - (contentY + height) < pageHeight * 3)
                    page.shop.loadMore()   // no hace nada si ya está cargando o no hay más
            }
            onContentYChanged: keepAhead()
            onCountChanged: Qt.callLater(keepAhead)
            onHeightChanged: Qt.callLater(keepAhead)
            Connections {
                target: page.shop
                function onLoadingChanged() { if (!page.shop.loading) Qt.callLater(grid.keepAhead) }
            }
            FastWheel { flick: grid }

            delegate: Item {
                id: tile
                required property var wp
                required property int index
                width: grid.cellWidth
                height: grid.cellHeight
                readonly property bool have: page.shop.downloaded.indexOf(wp.id) >= 0
                readonly property var pct: page.shop.progress[wp.id]

                SkeuoSurface {                   // Dark Aero: de plástico, como en la Biblioteca
                    visible: wlAero
                    anchors.fill: parent
                    anchors.margins: 5
                    radius: 6
                    body: tileHover.hovered ? Qt.lighter(palette.alternateBase, 1.18) : palette.alternateBase
                    glow: tileHover.hovered ? 0.42 : 0.2
                    glowBlur: tileHover.hovered ? 16 : 12
                    glowSpread: 0
                }
                Rectangle {                      // recta y con borde fino, como en la Biblioteca
                    visible: !wlAero
                    anchors.fill: parent
                    anchors.margins: 5
                    radius: 2
                    color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, tileHover.hovered ? 0.07 : 0.03)
                    border.width: 1
                    border.color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, tileHover.hovered ? 0.3 : 0.12)
                }
                HoverHandler { id: tileHover }
                MouseArea {
                    anchors.fill: parent
                    cursorShape: Qt.PointingHandCursor
                    onClicked: details.openFor(tile.wp)
                }

                ColumnLayout {
                    anchors.fill: parent
                    anchors.margins: 12
                    spacing: 6

                    Item {
                        Layout.fillWidth: true
                        Layout.preferredHeight: width * 10 / 16
                        Rectangle {
                            anchors.fill: parent
                            color: tile.wp.colors.length > 0 ? tile.wp.colors[0]
                                 : Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.08)
                            opacity: 0.5
                            visible: thumb.status !== Image.Ready
                        }
                        Miniatura {
                            id: thumb
                            anchors.fill: parent
                            radius: 0
                            source: tile.wp.thumb
                            // las ilustraciones suelen ser verticales y lo importante (la cara) está arriba
                            verticalAlignment: page.yandere ? Image.AlignTop : Image.AlignVCenter
                        }
                        Rectangle {
                            visible: tile.have
                            anchors { left: parent.left; top: parent.top; margins: 8 }
                            height: haveLabel.implicitHeight + 6; width: haveLabel.implicitWidth + 14
                            color: Qt.darker(palette.highlight, 1.8)
                            Texto { id: haveLabel; anchors.centerIn: parent; text: Tr.t("✓ Descargado"); color: "white"; size: 0.9 }
                        }
                        ProgressBar {
                            visible: tile.pct !== undefined
                            anchors { left: parent.left; right: parent.right; bottom: parent.bottom; margins: 8 }
                            from: 0; to: 100; value: tile.pct || 0
                        }
                    }
                    RowLayout {
                        Layout.fillWidth: true
                        spacing: 6
                        Texto {
                            text: tile.wp.resolution + "  ·  " + page.shortSize(tile.wp.size)
                            wrapMode: Text.NoWrap
                            elide: Text.ElideRight
                        }
                        ToolButton {
                            icon.name: tile.have ? "dialog-ok-apply" : "download"
                            text: tile.have ? Tr.t("Aplicar") : ""
                            display: tile.have ? AbstractButton.TextBesideIcon : AbstractButton.IconOnly
                            enabled: tile.pct === undefined && !Bridge.busy
                            focusPolicy: Qt.NoFocus
                            ToolTip.visible: hovered
                            ToolTip.text: tile.have ? Tr.t("Aplicar este fondo") : Tr.t("Descargar a «") + Bridge.folderName + "»"
                            Accessible.name: ToolTip.text
                            onClicked: tile.have ? Bridge.applyFile(page.shop.fileFor(tile.wp.id))
                                                 : page.shop.download(tile.wp, false)
                        }
                    }
                }
            }

            footer: Item {
                width: grid.width
                height: page.shop.loading && page.shop.results.length > 0 ? 56 : 0
                BusyIndicator { anchors.centerIn: parent; running: parent.height > 0; visible: running }
            }

            // Estados: cargando, error, sin resultados
            Column {
                anchors.centerIn: parent
                spacing: 10
                visible: page.shop.results.length === 0
                width: Math.min(parent.width - 40, 480)
                BusyIndicator {
                    anchors.horizontalCenter: parent.horizontalCenter
                    running: page.shop.loading
                    visible: running
                }
                Texto {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    size: 1.2
                    visible: !page.shop.loading
                    text: page.shop.error !== "" ? page.shop.error
                        : page.shop.searched ? (search.text !== "" ? (page.yandere ? Tr.t("Nada en yande.re para «") : Tr.t("Nada en Wallhaven para «")) + search.text + "»"
                                                                  : Tr.t("No hay fondos con estos filtros"))
                        : ""
                }
                Button {
                    anchors.horizontalCenter: parent.horizontalCenter
                    visible: page.shop.error !== "" && !page.shop.loading
                    text: Tr.t("Reintentar")
                    icon.name: "view-refresh"
                    onClicked: page.doSearch()
                }
            }
        }

        // Error al cargar más páginas (con resultados ya en pantalla)
        RowLayout {
            Layout.fillWidth: true
            visible: page.shop.error !== "" && page.shop.results.length > 0
            Texto { text: "⚠ " + page.shop.error; color: "#e0575e" }
            Button { text: Tr.t("Reintentar"); onClicked: page.shop.loadMore() }
        }
    }

    // Panel de detalle: imagen grande, datos, etiquetas y descarga.
    Popup {
        id: details
        property var wp: null
        property var tags: []
        property string uploader: ""
        readonly property bool have: wp !== null && page.shop.downloaded.indexOf(wp.id) >= 0
        readonly property var pct: wp ? page.shop.progress[wp.id] : undefined

        function openFor(w) {
            wp = w
            tags = w.tags || []               // yande.re las trae con los resultados
            uploader = w.uploader || ""
            if (!w.tags) page.shop.fetchTags(w.id)
            open()
        }

        parent: Overlay.overlay
        anchors.centerIn: parent
        width: Math.min(parent.width - (win.narrow ? 16 : 60), 1200)
        height: Math.min(parent.height - (win.narrow ? 16 : 60), 860)
        modal: true
        padding: 16
        Overlay.modal: Rectangle { color: Qt.rgba(0, 0, 0, 0.6) }

        Connections {
            target: page.shop
            function onTagsReady(id, tags, uploader) {
                if (details.wp && details.wp.id === id) { details.tags = tags; details.uploader = uploader }
            }
        }

        contentItem: ColumnLayout {
            spacing: 12
            Item {
                Layout.fillWidth: true
                Layout.fillHeight: true
                // Miniatura de fondo mientras llega la imagen completa.
                Image {
                    anchors.fill: parent
                    source: details.wp ? details.wp.thumb : ""
                    fillMode: Image.PreserveAspectFit
                    visible: full.status !== Image.Ready
                }
                Image {
                    id: full
                    anchors.fill: parent
                    source: details.visible && details.wp ? details.wp.full : ""
                    fillMode: Image.PreserveAspectFit
                    asynchronous: true
                    sourceSize.width: 1600
                }
                BusyIndicator {
                    anchors.centerIn: parent
                    running: full.status === Image.Loading
                    visible: running
                }
            }
            Texto {
                text: details.wp
                      ? details.wp.resolution + "  ·  " + page.shortSize(details.wp.size)
                        + (details.wp.category ? "  ·  " + ({ anime: Tr.t("Anime"), general: Tr.t("General"), people: Tr.t("Personas") }[details.wp.category] || details.wp.category) : "")
                        + (page.yandere ? "  ·  ★ " : "  ·  ♥ ") + details.wp.favorites
                        + (details.uploader ? Tr.t("  ·  subido por ") + details.uploader : "")
                      : ""
                size: 1.05
            }
            Flow {
                Layout.fillWidth: true
                spacing: 6
                visible: details.tags.length > 0
                Repeater {
                    model: details.tags.slice(0, 16)
                    FilterChip {
                        id: tagChip
                        required property var modelData
                        width: Math.min(implicitWidth, parent.width)
                        text: "# " + tagChip.modelData
                        checkable: false
                        autoExclusive: false
                        implicitHeight: win.em + 8
                        ToolTip.visible: hovered
                        ToolTip.text: Tr.t("Buscar «") + tagChip.modelData + Tr.t("» en Workshop")
                        onClicked: page.searchTag(tagChip.modelData)
                    }
                }
            }
            Flow {
                Layout.fillWidth: true
                spacing: 8
                Button {
                    id: webButton
                    text: page.yandere ? Tr.t("Ver en yande.re") : Tr.t("Ver en Wallhaven")
                    icon.name: "internet-services"
                    onClicked: Qt.openUrlExternally(details.wp.url)
                    ToolTip.visible: hovered
                    ToolTip.text: Tr.t("Abre la página del fondo (autor, fuente original y comentarios)")
                }
                Item {                       // separa los botones de la derecha, si caben en una línea
                    readonly property real free: parent.width - webButton.width - closeButton.width - getButton.width - applyButton.width - 4 * 8
                    visible: free > 8
                    width: free; height: closeButton.height
                    ProgressBar {
                        visible: details.pct !== undefined
                        from: 0; to: 100; value: details.pct || 0
                        anchors { right: parent.right; verticalCenter: parent.verticalCenter }
                        width: Math.min(180, parent.width)
                    }
                }
                Button {
                    id: closeButton
                    text: Tr.t("Cerrar")
                    onClicked: details.close()
                }
                Button {
                    id: getButton
                    text: details.have ? Tr.t("Ya descargado") : Tr.t("Descargar")
                    icon.name: "download"
                    enabled: !details.have && details.pct === undefined
                    onClicked: page.shop.download(details.wp, false)
                }
                Button {
                    id: applyButton
                    text: details.have ? Tr.t("Aplicar") : Tr.t("Descargar y aplicar")
                    icon.name: "dialog-ok-apply"
                    highlighted: true
                    enabled: details.pct === undefined && !Bridge.busy
                    onClicked: {
                        if (details.have) Bridge.applyFile(page.shop.fileFor(details.wp.id))
                        else page.shop.download(details.wp, true)
                        details.close()
                    }
                }
            }
        }
    }

}
