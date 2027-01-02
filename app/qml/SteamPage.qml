// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Workshop de Steam: buscar fondos de Wallpaper Engine (solo ese Workshop) y ver tus suscripciones. Al elegir uno se abre
// «Descargar con enlace» con ese fondo: vista previa, formatos según tu gráfica, sesión de Steam y contenido para adultos.
// No se conecta a internet hasta abrir esta pestaña.
pragma ComponentBehavior: Bound

import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Item {
    id: page

    property bool mine: false                  // «Mis suscripciones» (lo elige la lista de la izquierda del Workshop)
    property string sorting: "trend"           // trend | mostrecent | totaluniquesubscribers | toprated
    property string type: "video"              // video | scene (también lo elige esa lista)
    onMineChanged: if (started) doSearch()
    onTypeChanged: if (started) doSearch()
    property bool started: false
    readonly property var genres: [            // etiquetas de Steam → nombre aquí
        ["", Tr.t("Todos")], ["Anime", Tr.t("Anime")], ["Game", Tr.t("Videojuegos")], ["Landscape", Tr.t("Paisajes")], ["Nature", Tr.t("Naturaleza")],
        ["Abstract", Tr.t("Abstracto")], ["Sci-Fi", Tr.t("Ciencia ficción")], ["Cyberpunk", Tr.t("Cyberpunk")], ["Fantasy", Tr.t("Fantasía")],
        ["Girls", Tr.t("Chicas")], ["Guys", Tr.t("Chicos")], ["Pixel art", Tr.t("Pixel art")], ["Relaxing", Tr.t("Relajante")], ["Music", Tr.t("Música")],
        ["Retro", Tr.t("Retro")], ["Animal", Tr.t("Animales")], ["Cartoon", Tr.t("Dibujos animados")], ["CGI", "CGI"], ["MMD", "MMD"],
        ["Medieval", Tr.t("Medieval")], ["Memes", Tr.t("Memes")], ["Sports", Tr.t("Deportes")], ["Technology", Tr.t("Tecnología")],
        ["Television", Tr.t("Televisión")], ["Vehicle", Tr.t("Vehículos")]]
    readonly property var resolutions: [
        ["", Tr.t("Cualquiera")], ["1920 x 1080", "1920×1080"], ["2560 x 1440", "2560×1440"], ["3840 x 2160", Tr.t("3840×2160 (4K)")],
        ["1366 x 768", "1366×768"], ["1280 x 720", "1280×720"]]

    function doSearch() {
        started = true
        if (mine) SteamWorkshop.subscribed()
        else SteamWorkshop.search(search.text.trim(), sorting, type,
                                  genreBox.currentIndex > 0 ? [genres[genreBox.currentIndex][0]] : [],
                                  resolutions[resBox.currentIndex][0])
        grid.positionViewAtBeginning()
    }
    function open(wp) { linkDialog.openWith(wp.url) }
    function typeName(t) { return ({ video: Tr.t("Vídeo"), scene: Tr.t("Escena"), web: Tr.t("Web"), application: Tr.t("Programa"), preset: Tr.t("Ajuste") })[t] || Tr.t("Fondo") }

    onVisibleChanged: if (visible && !started) doSearch()
    Component.onCompleted: if (visible && !started) doSearch()

    Binding { target: SteamWorkshop; property: "libraryPaths"; value: Bridge.wallpapers.map(w => w.path) }
    // Al cambiar el permiso de contenido para adultos cambian los resultados.
    readonly property bool adultAllowed: Bridge.steam.adult === true
    onAdultAllowedChanged: if (started) doSearch()

    ColumnLayout {
        anchors.fill: parent
        spacing: 12

        // Lo que falta para descargar (sesión de Steam) y para las escenas (Wallpaper Engine), con su progreso. Normalmente
        // está arriba de la ventana; aquí solo si allí se ocultó.
        TarjetaSteam {
            id: steamCard
            visible: Bridge.steamHidden && step !== "ready"
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 8
            visible: !page.mine
            TextField {
                id: search
                Layout.fillWidth: true
                placeholderText: Tr.t("Buscar en el Workshop de Wallpaper Engine: miku, lofi, paisaje…  (Enter)")
                Accessible.name: Tr.t("Buscar en el Workshop de Wallpaper Engine")
                onAccepted: page.doSearch()
                Keys.onEscapePressed: { text = ""; page.doSearch() }
            }
            Button {
                text: Tr.t("Buscar")
                highlighted: true
                onClicked: page.doSearch()
            }
        }

        // Filtros en una sola fila (salta de línea si no cabe): orden, género y resolución (qué ver y el tipo se eligen
        // en la lista de la izquierda del Workshop).
        Flow {
            Layout.fillWidth: true
            visible: !page.mine
            spacing: 8
            Desplegable {
                id: sortBox
                visible: !page.mine
                readonly property var ids: ["trend", "mostrecent", "totaluniquesubscribers", "toprated"]
                label: Tr.t("Orden")
                model: ["Populares", Tr.t("Recientes"), Tr.t("Más suscritos"), Tr.t("Mejor valorados")]
                currentIndex: Math.max(0, ids.indexOf(page.sorting))
                onActivated: { page.sorting = ids[currentIndex]; page.doSearch() }
            }
            Desplegable {
                id: genreBox
                visible: !page.mine
                label: Tr.t("Género")
                model: page.genres.map(g => g[1])
                onActivated: page.doSearch()
            }
            Desplegable {
                id: resBox
                visible: !page.mine
                label: Tr.t("Resolución")
                model: page.resolutions.map(r => r[1])
                onActivated: page.doSearch()
            }
        }

        RowLayout {
            Layout.fillWidth: true
            spacing: 10
            Texto {
                Layout.fillWidth: true
                opacity: 0.7
                size: 0.9
                text: (page.mine
                       ? (SteamWorkshop.searched ? SteamWorkshop.total + Tr.t(" fondos en tu equipo") : Tr.t("Tus suscripciones"))
                       : (SteamWorkshop.searched ? SteamWorkshop.total.toLocaleString(Qt.locale("es_ES"), "f", 0) + Tr.t(" fondos") : Tr.t("Workshop de Wallpaper Engine")))
                      + Tr.t(" · solo Wallpaper Engine · ") + (Bridge.steam.adult ? Tr.t("contenido para adultos permitido") : Tr.t("solo contenido apto"))
                      + Tr.t(" · se guardan en «") + Bridge.folderName + "»"
                      + (SteamWorkshop.keyError !== "" ? Tr.t(" · tu clave de la API no funcionó, se buscó en la página pública: ") + SteamWorkshop.keyError : "")
            }
            Texto {
                visible: Bridge.steam.loggedIn === true
                opacity: 0.7
                size: 0.9
                text: Tr.t("Steam: ") + Bridge.steam.account
                Layout.fillWidth: false
            }
            ToolButton {
                visible: Bridge.steam.loggedIn === true
                text: Tr.t("Cerrar sesión")
                onClicked: Bridge.steamLogout()
            }
        }

        GridView {
            id: grid
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            boundsBehavior: Flickable.StopAtBounds
            readonly property int columns: Math.max(1, Math.floor(width / Math.max(280, win.em * 15)))
            cellWidth: Math.floor(width / columns)
            cellHeight: cellWidth * 9 / 16 + Math.max(76, win.em * 3.4 + 20)
            model: SteamWorkshop.model
            cacheBuffer: cellHeight * 3
            ScrollBar.vertical: ScrollBar { }
            // Siempre hay unas páginas cargadas por delante de lo que se ve.
            readonly property real pageHeight: Math.ceil(30 / columns) * cellHeight
            function keepAhead() {
                if (count > 0 && SteamWorkshop.more && contentHeight - (contentY + height) < pageHeight * 2)
                    SteamWorkshop.loadMore()
            }
            onContentYChanged: keepAhead()
            onCountChanged: Qt.callLater(keepAhead)
            onHeightChanged: Qt.callLater(keepAhead)
            Connections {
                target: SteamWorkshop
                function onLoadingChanged() { if (!SteamWorkshop.loading) Qt.callLater(grid.keepAhead) }
            }
            FastWheel { flick: grid }

            delegate: Item {
                id: tile
                required property var wp
                required property int index
                width: grid.cellWidth
                height: grid.cellHeight
                readonly property bool have: SteamWorkshop.downloaded.indexOf(wp.id) >= 0
                // Imagen fija (los GIF animados solo se reproducen al elegir el fondo: así no ocupan memoria).
                property string still: SteamWorkshop.thumb(wp.thumb)
                Connections {
                    target: SteamWorkshop
                    function onThumbReady(preview, source) { if (preview === tile.wp.thumb) tile.still = source }
                }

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
                    onClicked: page.open(tile.wp)
                }
                ToolTip.visible: tileHover.hovered && !tile.wp.compatible
                ToolTip.text: tile.wp.reason
                ToolTip.delay: 600

                ColumnLayout {
                    anchors.fill: parent
                    anchors.margins: 12
                    spacing: 4

                    Item {
                        Layout.fillWidth: true
                        Layout.preferredHeight: width * 9 / 16
                        Rectangle {
                            anchors.fill: parent
                            color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.08)
                            visible: thumb.status !== Image.Ready
                        }
                        Miniatura {
                            id: thumb
                            anchors.fill: parent
                            radius: 0
                            source: tile.still
                            sourceSize.width: 480
                            opacity: tile.wp.compatible ? 1 : 0.45
                        }
                        Flow {                       // distintivos, encima de la miniatura
                            anchors { left: parent.left; top: parent.top; right: parent.right; margins: 8 }
                            spacing: 6
                            Badge { visible: tile.have; text: Tr.t("✓ Descargado"); color: Qt.darker(palette.highlight, 1.8) }
                            Badge { visible: tile.wp.local && !tile.have; text: Tr.t("En tu equipo"); color: "#2e7d32" }
                            Badge { visible: tile.wp.type !== "video"; text: page.typeName(tile.wp.type); color: "#5d4037" }
                            Badge { visible: tile.wp.adult; text: tile.wp.rating; color: "#b71c1c" }
                        }
                    }
                    Texto {
                        Layout.fillWidth: true
                        text: tile.wp.title
                        wrapMode: Text.NoWrap
                        elide: Text.ElideRight
                        font.weight: Font.DemiBold
                    }
                    RowLayout {
                        Layout.fillWidth: true
                        spacing: 6
                        Texto {
                            Layout.fillWidth: true
                            opacity: 0.75
                            size: 0.9
                            text: (tile.wp.width > 0 ? tile.wp.width + "×" + tile.wp.height + "  ·  " : "")
                                  + Bridge.formatSize(tile.wp.size)
                                  + (tile.wp.subscriptions > 0 ? "  ·  👥 " + tile.wp.subscriptions.toLocaleString(Qt.locale("es_ES"), "f", 0) : "")
                            wrapMode: Text.NoWrap
                            elide: Text.ElideRight
                        }
                        ToolButton {
                            icon.name: tile.have ? "dialog-ok-apply" : "download"
                            text: tile.have ? Tr.t("Aplicar") : ""
                            display: tile.have ? AbstractButton.TextBesideIcon : AbstractButton.IconOnly
                            enabled: tile.wp.compatible && !Bridge.busy
                            focusPolicy: Qt.NoFocus
                            ToolTip.visible: hovered
                            ToolTip.text: tile.have ? Tr.t("Aplicar este fondo") : Tr.t("Elegir formato y descargar")
                            Accessible.name: ToolTip.text
                            onClicked: tile.have ? Bridge.applyFile(SteamWorkshop.fileFor(tile.wp.id)) : page.open(tile.wp)
                        }
                    }
                }
            }

            footer: Item {
                width: grid.width
                height: SteamWorkshop.loading && SteamWorkshop.results.length > 0 ? 56 : 0
                BusyIndicator { anchors.centerIn: parent; running: parent.height > 0; visible: running }
            }

            // Estados: cargando, error, sin resultados
            Column {
                anchors.centerIn: parent
                spacing: 10
                visible: SteamWorkshop.results.length === 0
                width: Math.min(parent.width - 40, 520)
                BusyIndicator {
                    anchors.horizontalCenter: parent.horizontalCenter
                    running: SteamWorkshop.loading
                    visible: running
                }
                Texto {
                    width: parent.width
                    horizontalAlignment: Text.AlignHCenter
                    size: 1.2
                    visible: !SteamWorkshop.loading
                    text: SteamWorkshop.error !== "" ? SteamWorkshop.error
                        : !SteamWorkshop.searched ? ""
                        : page.mine ? Tr.t("No hay suscripciones en tu equipo. Al iniciar sesión e instalar Wallpaper Engine con SteamCMD, ")
                                      + Tr.t("SteamCMD baja los fondos a los que estás suscrito; también puedes buscarlos en «Explorar».")
                        : search.text !== "" ? Tr.t("Nada en el Workshop para «") + search.text + "»"
                        : Tr.t("No hay fondos con estos filtros")
                }
                Button {
                    anchors.horizontalCenter: parent.horizontalCenter
                    visible: SteamWorkshop.error !== "" && !SteamWorkshop.loading
                    text: Tr.t("Reintentar")
                    icon.name: "view-refresh"
                    onClicked: page.doSearch()
                }
            }
        }

        RowLayout {
            Layout.fillWidth: true
            visible: SteamWorkshop.error !== "" && SteamWorkshop.results.length > 0
            Texto { text: "⚠ " + SteamWorkshop.error; color: "#e0575e" }
            Button { text: Tr.t("Reintentar"); onClicked: SteamWorkshop.loadMore() }
        }
    }

    component Badge: Rectangle {             // en Dark Aero, una placa de plástico del mismo color
        id: badge
        property alias text: badgeText.text
        height: badgeText.implicitHeight + 6
        width: badgeText.implicitWidth + 12
        radius: wlAero ? 4 : 0
        SkeuoSurface { visible: wlAero; anchors.fill: parent; radius: 4; body: badge.color; glossy: true; glow: 0 }
        Texto { id: badgeText; anchors.centerIn: parent; color: "white"; size: 0.9; wrapMode: Text.NoWrap; font.weight: Font.DemiBold }
    }
}
