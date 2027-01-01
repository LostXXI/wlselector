// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Ajustes: solo opciones que funcionan hoy. Lo pendiente se nombra como pendiente.
// Distribución como la de Skwd-wall: a la izquierda las secciones (rombo en la elegida, unidas por una línea fina); a la
// derecha, en un panel con borde fino, solo la sección elegida. Con poco sitio, las secciones van arriba como filtros.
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
    property string chosen: ""                  // el título de la elegida ("" = la primera)
    readonly property var shown: sections.filter(s => s.available)
    readonly property var current: shown.find(s => s.title === chosen) || shown[0] || null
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
        property int order
        property bool available: true
        visible: available && page.current === seccion
        Layout.fillWidth: true
        spacing: 8
        Component.onCompleted: page.sections = page.sections.concat([seccion]).sort((x, y) => x.order - y.order)
    }
    component Hint: Texto {
        opacity: 0.75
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
            model: page.shown
            FilterChip {
                id: sectionChip
                required property var modelData
                text: sectionChip.modelData.corto || sectionChip.modelData.title
                checked: page.current === sectionChip.modelData
                onClicked: page.chosen = sectionChip.modelData.title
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
                model: page.shown
                ItemDelegate {
                    id: sectionItem
                    required property var modelData
                    Layout.fillWidth: true
                    text: sectionItem.modelData.corto || sectionItem.modelData.title
                    highlighted: page.current === sectionItem.modelData
                    onClicked: page.chosen = sectionItem.modelData.title
                }
            }
        }
    }

    Rectangle {                                 // el panel de la sección elegida
        Layout.fillWidth: true
        Layout.fillHeight: true
        radius: 2
        color: Qt.rgba(0, 0, 0, 0.18)
        border.width: 1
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
                    Rectangle { width: 8; height: 8; rotation: 45; color: palette.highlight }
                    Texto { text: page.current ? page.current.title : ""; size: 1.45; font.weight: Font.Bold }
                }
                Rectangle {
                    Layout.fillWidth: true
                    Layout.bottomMargin: 6
                    height: 1
                    color: win.hairline
                }

                Seccion {
                    title: "Steam y Wallpaper Engine"; corto: "Steam"; order: 0
                    Hint {
                        text: "Para los fondos del Workshop de Wallpaper Engine. Hace falta una cuenta de Steam que tenga Wallpaper Engine, "
                              + "pero no hay que abrirlo: WLSelector usa SteamCMD, el descargador oficial de Valve."
                    }
                    TarjetaSteam { always: true }
                    Casilla {
                        text: "Mostrar los pasos de Steam arriba de la ventana hasta terminarlos"
                        checked: !Bridge.steamHidden
                        onToggled: Bridge.setSteamHidden(!checked)
                    }
                    RowLayout {
                        spacing: 8
                        Button {
                            visible: Bridge.steam.loggedIn === true
                            text: "Cambiar de cuenta"
                            onClicked: steamLoginDialog.begin()
                        }
                        Button {
                            visible: Bridge.steam.engine === true && Bridge.engineJob.running !== true
                            text: "Borrar Wallpaper Engine (" + Bridge.steam.engineMB + " MB)"
                            onClicked: removeEngineDialog.open()
                        }
                    }
                    Dialogo {
                        id: removeEngineDialog
                        wanted: 460
                        title: "¿Borrar Wallpaper Engine?"
                        Texto {
                            text: "Las escenas dejarán de poder dibujarse hasta que lo vuelvas a instalar (otra descarga de unos 780 MB). "
                                  + "Los vídeos y las escenas que ya grabaste como vídeo siguen funcionando."
                        }
                        footer: DialogButtonBox {
                            Button { text: "Cancelar"; DialogButtonBox.buttonRole: DialogButtonBox.RejectRole }
                            Button { text: "Borrar"; DialogButtonBox.buttonRole: DialogButtonBox.AcceptRole }
                        }
                        onAccepted: Bridge.removeEngine()
                    }
                    Casilla {
                        text: "Permitir contenido para adultos (Questionable y Mature)"
                        checked: Bridge.steam.adult === true
                        onToggled: {
                            if (checked) {
                                checked = Qt.binding(() => Bridge.steam.adult === true)   // se marca solo si se confirma la edad
                                adultDialog.ask(null)
                            } else Bridge.setSteamAdult(false)
                        }
                    }
                    Hint {
                        text: "Desactivado al principio, como en Steam. Mientras esté desactivado, esos fondos no se descargan y su "
                              + "vista previa no se muestra. Solo afecta al Workshop de Steam: Wallhaven sigue mostrando solo contenido apto para todos."
                    }
                }

                Seccion {
                    title: "Versión portable"; corto: "Portable"; order: 1; available: Bridge.portable
                    Hint {
                        visible: Bridge.portable
                        text: "Estás usando WLSelector desde su carpeta (por ejemplo, un pendrive): la biblioteca, los ajustes y las descargas se guardan allí."
                    }
                    Switch {
                        visible: Bridge.portable
                        text: "Mantener el fondo al iniciar sesión"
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
                              ? "Los fondos se quedan como con WLSelector instalado: el arranque y el atajo " + Bridge.shortcut
                                + " apuntan a esta carpeta. Si al iniciar sesión el pendrive no está, no habrá fondo de WLSelector."
                              : "<b>Modo prueba:</b> los fondos son solo para esta sesión. No se añade nada al arranque del escritorio y, "
                                + "al iniciar la próxima sesión (o al cerrar WLSelector eligiendo «Quitar el fondo»), el escritorio queda "
                                + "como estaba, aunque el pendrive ya no esté. Otros programas de fondos no se desactivan."
                    }
                    Line {
                        visible: Bridge.portable && Bridge.trialMode && Bridge.trialActive
                        Button {
                            text: "Quitar ahora el fondo de prueba"
                            icon.name: "edit-undo"
                            enabled: !Bridge.busy
                            onClicked: Bridge.endTrial(false)
                        }
                    }
                }

                Seccion {
                    title: "Selector rápido (HUD)"; corto: "Selector rápido"; order: 2
                    Hint { text: "Carrusel a pantalla completa para cambiar de fondo al instante. ←/→ para moverte, Enter para aplicar, Esc para cerrar." }
                    Line {
                        InLine { text: "Atajo de teclado:"; beside: openNow }
                        KeyCap { text: Bridge.shortcut; height: openNow.height }
                        Button {
                            text: "Registrar atajo"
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
                            text: Bridge.backend === "xfce" || Bridge.gnomeLike ? "Cambiar en Teclado…" : Bridge.backend === "lxqt" ? "Cambiar en Atajos de LXQt…" : Bridge.backend === "mate" ? "Cambiar en Atajos de teclado…" : "Cambiar en Ajustes del sistema…"
                            icon.name: "configure-shortcuts"
                            onClicked: Bridge.openShortcutSettings()
                        }
                        Button {
                            // niri no tiene ventana de atajos: la combinación se elige aquí y va a su configuración.
                            visible: Bridge.backend === "niri"
                            text: "Cambiar atajo…"
                            icon.name: "configure-shortcuts"
                            onClicked: niriKeyDialog.begin()
                        }
                        Button { id: openNow; text: "Abrir ahora"; icon.name: "view-preview"; onClicked: Bridge.openHud() }
                    }
                    Casilla {
                        text: "Tenerlo preparado para que se abra al instante"
                        checked: Bridge.hudResidentSetting
                        onToggled: Bridge.setHudResident(checked)
                    }
                    Hint { text: "Queda oculto esperando el atajo desde que inicias sesión (usa unos 60 MB de memoria). Sin esto, cada vez tarda medio segundo o más en abrirse." }
                    Dialogo {
                        id: niriKeyDialog
                        wanted: 480
                        title: "Cambiar el atajo del selector rápido"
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
                                problem = "Esa tecla no se puede usar. Prueba con una letra, un número o una tecla F."
                                return
                            }
                            const full = mods.concat([t]).join("+")
                            if (!/^(F\d+|Print)$/.test(t) && !mods.some(m => m === "Mod" || m === "Ctrl" || m === "Alt")) {
                                key = ""; shown = human(full)
                                problem = "Tiene que llevar Meta, Ctrl o Alt: si no, esa tecla dejaría de escribir."
                                return
                            }
                            key = full; shown = human(full); problem = ""
                        }

                        Texto {
                            text: "Pulsa la combinación nueva, por ejemplo Meta+Shift+S. Tiene que llevar Meta, Ctrl o Alt "
                                  + "(las teclas F e Imprimir pantalla valen solas). Ahora: " + Bridge.shortcut + "."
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
                                text: niriKeyDialog.shown || "Pulsa las teclas…"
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
                            text: "Si niri ya usa esa combinación, no llega a esta ventana: niri hace lo suyo. Elige otra."
                        }
                        onOpened: catcher.forceActiveFocus()
                        footer: DialogButtonBox {
                            Button { text: "Cancelar"; DialogButtonBox.buttonRole: DialogButtonBox.RejectRole }
                            Button {
                                // No cierra al pulsarlo: espera a saber si niri aceptó la combinación.
                                text: niriKeyDialog.busy ? "Guardando…" : "Guardar"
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
                        InLine { text: "Mostrar los iconos del escritorio (con vídeo de fondo):"; beside: peekKey }
                        KeyCap { id: peekKey; text: "Meta+Alt+D" }
                        InLine { text: "(se registra con «Registrar atajo»)"; opacity: 0.7; beside: peekKey }
                    }

                    Line {
                        CheckBox {
                            text: "Mostrar ilustración en el selector"
                            checked: Bridge.showMascot
                            onToggled: Bridge.showMascot = checked
                        }
                        Button { text: "Elegir imagen…"; icon.name: "insert-image"; onClicked: mascotDialog.open() }
                    }
                    Hint { text: "Se muestra a la derecha del selector, fundida con el fondo. Se guarda una copia en " + (Bridge.dbPath ? Bridge.dbPath.replace(/\/[^\/]*$/, "/") : "~/.local/share/wlselector/") + " (no forma parte del programa): úsala solo para uso personal si es arte de otra persona." }
                    FileDialog {
                        id: mascotDialog
                        title: "Elegir ilustración para el selector"
                        nameFilters: ["Imágenes (*.png *.jpg *.jpeg *.webp)"]
                        onAccepted: Bridge.setMascotImage(selectedFile)
                    }
                }

                Seccion {
                    title: "Vídeo: pausa, ahorro y sonido"; corto: "Vídeo"; order: 3; available: page.videoDesktop
                    Hint {
                        visible: !page.videoDesktop && Bridge.backend !== "" && Bridge.backend !== "niri"
                        text: "Los fondos de vídeo todavía no están disponibles en este escritorio (" + Bridge.backend + "): por ahora WLSelector aplica imágenes."
                    }
                    Hint {
                        visible: Bridge.backend === "niri"
                        text: Bridge.videoSupported
                              ? "En niri los vídeos de fondo los reproduce mpvpaper (uno por pantalla) y WLSelector los pausa según estas opciones (cada pantalla por separado). "
                                + "Debajo queda un fotograma del vídeo, así los colores del sistema (Noctalia) siguen al fondo."
                              : "Para fondos de vídeo en niri instala mpvpaper" + Bridge.installHint("mpvpaper")
                    }
                    Hint {
                        visible: Bridge.backend === "wlroots"
                        text: Bridge.videoSupported
                              ? "Los vídeos de fondo los reproduce mpvpaper (uno por pantalla) y WLSelector los pausa según estas opciones. "
                                + "Si usas los iconos del escritorio de pcmanfm-qt, WLSelector vuelve transparente su fondo y pone el vídeo debajo: se ven sus iconos y el vídeo a la vez."
                              : "Para fondos de vídeo instala mpvpaper" + Bridge.installHint("mpvpaper") + " (en Arch/Artix está en AUR: yay -S mpvpaper)."
                    }
                    Hint {
                        visible: (Bridge.backend === "mate" || Bridge.otherX11) && !Bridge.videoPluginInstalled
                        text: "Para fondos de vídeo en " + Bridge.desktopName + " instala mpv y xwinwrap" + Bridge.installHint("mpv xwinwrap")
                    }
                    Aviso {
                        visible: Bridge.backend === "mate" && Bridge.videoPluginInstalled && !Bridge.desktopIcons
                        text: "<b>Con el escritorio de Caja, los iconos y un fondo animado no pueden verse a la vez.</b> "
                              + "Caja no permite iconos con fondo transparente, así que el vídeo los tapa. "
                              + "Para verlos juntos, activa más abajo <b>los iconos del escritorio de WLSelector</b>. "
                              + "Sin ellos, el clic derecho del escritorio y el doble clic sobre un icono siguen respondiendo. "
                              + "Pulsa <b>Meta+Alt+D</b> para pausar el vídeo y ver los iconos; vuelve a pulsarlo para seguir. "
                              + "Con un fondo de imagen, los iconos se ven siempre."
                    }
                    Aviso {
                        visible: (Bridge.backend === "xfce" || Bridge.backend === "lxqt") && Bridge.videoPluginInstalled && !Bridge.desktopIcons
                        text: "<b>El vídeo de fondo tapa los iconos del escritorio de " + Bridge.desktopName + "</b>, que no pueden ser transparentes. "
                              + "Para verlos juntos, activa más abajo <b>los iconos del escritorio de WLSelector</b>. "
                              + "Sin ellos, pulsa <b>Meta+Alt+D</b> para pausar el vídeo y ver los iconos; vuelve a pulsarlo para seguir. "
                              + "Con un fondo de imagen, los iconos se ven siempre."
                    }
                    Hint {
                        visible: Bridge.gnomeLike && !Bridge.videoSupported
                        text: "Para fondos de vídeo en " + Bridge.desktopName + " instala mpv y xwinwrap" + Bridge.installHint("mpv xwinwrap")
                              + (Bridge.sessionType === "wayland" ? ". Con Wayland van por Xwayland, así que también hace falta que la sesión lo tenga." : "")
                    }
                    Hint {
                        visible: Bridge.gnomeLike && Bridge.videoSupported
                        text: "Con un vídeo de fondo, los iconos del escritorio (Nemo, la extensión de iconos de GNOME o los de Budgie) quedan debajo. "
                              + "Pulsa <b>Meta+Alt+D</b> para pausar el vídeo y verlos; vuelve a pulsarlo para seguir."
                              + (Bridge.sessionType === "wayland" ? " Con Wayland, el vídeo no se pausa solo cuando hay ventanas encima." : "")
                    }
                    Hint {
                        visible: Bridge.backend === "plasma" && !Bridge.videoPluginInstalled
                        text: "El plugin de vídeo de Plasma (Smart Video Wallpaper Reborn) no está instalado: estas opciones no tendrán efecto."
                    }
                    GridLayout {
                        Layout.fillWidth: true
                        columns: page.availableWidth < win.em * 32 ? 1 : 2
                        columnSpacing: 12
                        rowSpacing: 8
                        visible: page.videoDesktop
                        enabled: Bridge.videoPluginInstalled
                        Texto { text: "Pausar el vídeo cuando haya:"; Layout.fillWidth: parent.columns === 1 }
                        ComboBox {
                            id: pauseBox
                            Layout.fillWidth: true
                            Layout.maximumWidth: win.em * 23
                            model: ["Una ventana maximizada o a pantalla completa", "Una ventana activa",
                                    "Cualquier ventana visible (máximo ahorro)", "Nunca"]
                            currentIndex: Bridge.pauseMode
                            onActivated: (i) => Bridge.setVideoSettings(i, batteryBox.checked, levelBox.value)
                            Accessible.name: "Cuándo pausar el vídeo"
                        }
                        CheckBox {
                            id: batteryBox
                            text: "Pausar con batería por debajo del"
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
                                Accessible.name: "Nivel de batería"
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
                            text: "Reproducir el sonido de los vídeos"
                            checked: Bridge.videoSound
                            onToggled: {
                                // Se muestra ya; si no se pudo guardar, vuelve a lo guardado (loadVideoSettings tras guardar).
                                Bridge.videoSound = checked
                                checked = Qt.binding(() => Bridge.videoSound)
                                Bridge.setVideoSettings(pauseBox.currentIndex, batteryBox.checked, levelBox.value, Bridge.videoSound, Math.round(volumeSlider.value))
                            }
                        }
                        Label {
                            text: "Volumen"
                            opacity: soundSwitch.checked ? 0.8 : 0.4
                        }
                        Slider {
                            id: volumeSlider
                            from: 0; to: 100; stepSize: 5
                            value: Bridge.videoVolume
                            enabled: soundSwitch.checked
                            Layout.preferredWidth: win.em * 10
                            onMoved: volumeTimer.restart()
                            Accessible.name: "Volumen de los vídeos de fondo"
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
                        text: "Apagado por defecto. El sonido se para junto con el vídeo cuando se pausa. Los vídeos descargados sin audio siguen en silencio."
                    }
                    Hint { visible: Bridge.backend === "plasma"; text: "Medido en un portátil: con el vídeo en pausa, Plasma pasa de ~17 % a ~3,5 % de CPU." }

                    Texto {
                        text: "Al importar vídeos más grandes que tu pantalla (" + Bridge.screenWidth + "×" + Bridge.screenHeight
                              + ") o en un formato que tu gráfica no decodifica:"
                        Layout.topMargin: 8
                    }
                    ComboBox {
                        Layout.fillWidth: true
                        Layout.maximumWidth: win.em * 26
                        readonly property var values: ["ask", "30", "60", "orig", "keep"]
                        model: ["Preguntar cada vez",
                                "Convertir a " + Math.min(Bridge.screenHeight, Bridge.screenWidth) + "p · 30 fps",
                                "Convertir a " + Math.min(Bridge.screenHeight, Bridge.screenWidth) + "p · 60 fps (si el original los tiene)",
                                "Mantener el tamaño; solo cambiar el formato si tu gráfica no lo decodifica",
                                "Importar tal cual"]
                        currentIndex: Math.max(0, values.indexOf(Bridge.largeVideoPolicy))
                        onActivated: (i) => Bridge.largeVideoPolicy = values[i]
                        Accessible.name: "Qué hacer con vídeos grandes al importar"
                    }
                    Hint { text: "La conversión crea una copia junto al original («nombre (1080p30).mp4») y la biblioteca usa la copia. El original no se toca. También puedes optimizar un vídeo que ya está en la biblioteca: clic derecho → «Optimizar para mi pantalla…»." }
                }

                Seccion {
                    title: "Tu equipo y los vídeos"; corto: "Tu equipo"; order: 4
                    Hint {
                        text: "WLSelector le pregunta a cada gráfica qué formatos de vídeo decodifica ella misma (sin cargar al procesador). "
                              + "Al convertir un vídeo solo te ofrece esos formatos, con el más conveniente marcado."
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
                            Hint { text: "Controlador: " + gpuCard.modelData.driver + (gpuCard.modelData.vaDriver ? " · vídeo: " + gpuCard.modelData.vaDriver : "") }
                            Texto { visible: gpuCard.modelData.decodes.length > 0; text: "✓ Decodifica: " + gpuCard.modelData.decodes.join(", ") }
                            Hint { visible: gpuCard.modelData.missing.length > 0; text: "✗ No decodifica: " + gpuCard.modelData.missing.join(", ") }
                            Hint { visible: gpuCard.modelData.decodes.length === 0 && gpuCard.modelData.error !== ""; text: "No se sabe qué decodifica: " + gpuCard.modelData.error }
                        }
                    }
                    Hint { visible: Bridge.hardware.cards.length === 0; text: "Analizando las gráficas…" }
                    Hint {
                        visible: Bridge.hardware.old
                        text: "Modo de gráfica antigua: los vídeos los decodifica el procesador, así que se ofrecen los formatos más ligeros para él."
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
                            text: "Copiar la orden"
                            onClicked: {
                                copier.text = Bridge.hardware.advice.split(":  ").pop()
                                copier.selectAll(); copier.copy()
                                win.notify("Orden copiada: pégala en una terminal", false)
                            }
                        }
                        Button { text: "Volver a analizar"; onClicked: Bridge.refreshHardware() }
                    }
                    Texto { text: "Formato de las conversiones:"; Layout.topMargin: 8 }
                    ComboBox {
                        id: codecBox
                        Layout.fillWidth: true
                        Layout.maximumWidth: win.em * 26
                        readonly property var formats: Bridge.hardware.formats || []
                        readonly property var recommended: formats.find(f => f.recommended)
                        readonly property var values: ["auto"].concat(formats.filter(f => !f.recommended).map(f => f.id))
                        model: ["Automático" + (recommended ? ": " + recommended.name : "") + " (recomendado)"]
                               .concat(formats.filter(f => !f.recommended).map(f => f.name))
                        currentIndex: Math.max(0, values.indexOf(Bridge.codecPolicy))
                        onActivated: (i) => Bridge.setCodecPolicy(values[i])
                        Accessible.name: "Formato de las conversiones"
                    }
                    Hint {
                        readonly property var f: (codecBox.formats || []).find(x => x.id === codecBox.values[codecBox.currentIndex])
                                                 || codecBox.recommended
                        visible: f !== undefined
                        text: f ? f.name + ": " + f.detail + (f.hw ? "; tu gráfica lo decodifica." : ".") : ""
                    }
                }

                Seccion {
                    title: "Escenas de Wallpaper Engine"; corto: "Escenas"; order: 5
                    Hint {
                        text: Bridge.sceneSettings.desktopLive
                              ? "En vivo, la escena se dibuja en cada momento: el reloj da la hora real y lo que reacciona al ratón o a la "
                                + "música se mueve. Se para con las mismas reglas que los vídeos."
                              : "En este escritorio las escenas se ven, por ahora, como un bucle grabado de 30 s con sus opciones."
                    }
                    Casilla {
                        text: "Escenas en vivo"
                        enabled: Bridge.sceneSettings.desktopLive === true && !Bridge.sceneSettings.oldGpu
                        checked: Bridge.sceneSettings.live === true && enabled
                        onToggled: Bridge.setSceneSettings(checked, Bridge.sceneSettings.fps, Bridge.sceneSettings.quality,
                                                           Bridge.sceneSettings.sound !== false)
                    }
                    Hint {
                        visible: Bridge.sceneSettings.oldGpu === true
                        text: "Tu gráfica es antigua: las escenas se ven como bucle grabado (en vivo la ahogarían)."
                    }
                    Casilla {
                        visible: Bridge.sceneSettings.hasDedicated === true
                        text: "Dibujar las escenas con la gráfica dedicada"
                        checked: Bridge.sceneSettings.gpu !== "integrada"
                        onToggled: Bridge.setSceneGPU(checked ? "auto" : "integrada")
                    }
                    Hint {
                        visible: (Bridge.sceneSettings.gpuUsed || "") !== ""
                        text: "Las escenas se dibujan con: " + Bridge.sceneSettings.gpuUsed + "."
                              + (Bridge.sceneSettings.hasDedicated === true
                                 ? " Con la dedicada van más fluidas y casi no gastan procesador; con la integrada, el portátil gasta "
                                   + "menos batería. Se nota al volver a poner la escena."
                                 : "")
                    }
                    RowLayout {
                        spacing: 8
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        Texto { text: "Fotogramas por segundo"; Layout.fillWidth: false }
                        ComboBox {
                            model: ["15", "30", "60"]
                            currentIndex: Math.max(0, model.indexOf(String(Bridge.sceneSettings.fps || 30)))
                            onActivated: (i) => Bridge.setSceneSettings(Bridge.sceneSettings.live, Number(model[i]), Bridge.sceneSettings.quality,
                                                                        Bridge.sceneSettings.sound !== false)
                        }
                        Texto { text: "Calidad"; Layout.fillWidth: false; Layout.leftMargin: 12 }
                        ComboBox {
                            readonly property var values: [0.5, 0.75, 1]
                            model: ["50 %", "75 %", "100 %"]
                            currentIndex: Math.max(0, values.indexOf(Bridge.sceneSettings.quality || 1))
                            onActivated: (i) => Bridge.setSceneSettings(Bridge.sceneSettings.live, Bridge.sceneSettings.fps, values[i],
                                                                        Bridge.sceneSettings.sound !== false)
                        }
                    }
                    Casilla {
                        text: "Reaccionar al sonido"
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        checked: Bridge.sceneSettings.sound !== false && enabled
                        onToggled: Bridge.setSceneSettings(Bridge.sceneSettings.live, Bridge.sceneSettings.fps, Bridge.sceneSettings.quality, checked)
                    }
                    Casilla {
                        text: "Mostrar lo que suena en los reproductores"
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
                            text: "Reproducir la música y los sonidos de las escenas"
                            checked: Bridge.sceneSettings.play === true && parent.enabled
                            onToggled: Bridge.setScenePlay(checked, Math.round(scenePlaySlider.value))
                        }
                        Label {
                            text: "Volumen"
                            opacity: scenePlaySwitch.checked ? 0.8 : 0.4
                        }
                        Slider {
                            id: scenePlaySlider
                            from: 0; to: 100; stepSize: 5
                            value: Bridge.sceneSettings.playVolume !== undefined ? Bridge.sceneSettings.playVolume : 50
                            enabled: scenePlaySwitch.checked
                            Layout.preferredWidth: win.em * 10
                            onMoved: scenePlayTimer.restart()
                            Accessible.name: "Volumen de la música de las escenas"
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
                        text: "La cámara sigue al ratón"
                        enabled: Bridge.sceneSettings.live === true && Bridge.sceneSettings.desktopLive === true
                        checked: Bridge.sceneSettings.camera === true && enabled
                        onToggled: Bridge.setSceneSettings(Bridge.sceneSettings.live, Bridge.sceneSettings.fps, Bridge.sceneSettings.quality,
                                                           Bridge.sceneSettings.sound !== false, undefined, checked)
                    }
                    RowLayout {
                        spacing: 8
                        enabled: cameraBox.checked
                        Label {
                            text: "Fuerza"
                            opacity: cameraBox.checked ? 0.8 : 0.4
                        }
                        Slider {
                            id: cameraSlider
                            from: 105; to: 130; stepSize: 1
                            value: Bridge.sceneSettings.cameraZoom || 110
                            Layout.preferredWidth: win.em * 10
                            onMoved: cameraTimer.restart()
                            Accessible.name: "Fuerza de la cámara que sigue al ratón"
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
                        text: "Con «La cámara sigue al ratón», la escena se ve un poco ampliada y la vista se desliza hacia donde va el "
                              + "ratón, como si una cámara lo siguiera; la fuerza es cuánto se amplía (más fuerza, más recorrido). Se nota "
                              + "al momento, y cada escena puede tener la suya en sus opciones."
                    }
                    Hint {
                        text: "Las escenas que se mueven con la música escuchan lo que suena en el equipo mientras se ven (no se graba "
                              + "nada). Las que muestran la canción (título, portada, barra de progreso) la leen de los reproductores "
                              + "(Spotify, el navegador, Elisa, VLC…). La música y los sonidos que traen algunas escenas suenan con «Reproducir la música y los "
                              + "sonidos de las escenas» (se callan cuando la escena no se ve). Menos fotogramas o menos calidad gastan menos batería y gráfica. Los cambios se ven al volver a "
                              + "poner la escena."
                    }
                }

                Seccion {
                    title: "Iconos del escritorio"; corto: "Iconos"; order: 6; available: page.ownIcons
                    Casilla {
                        visible: page.ownIcons
                        text: "Usar los iconos del escritorio de WLSelector (se ven encima del fondo animado)"
                        checked: Bridge.desktopIcons
                        onToggled: Bridge.setDesktopIcons(checked)
                        Component.onCompleted: if (page.ownIcons) Bridge.loadDesktopIcons()
                    }
                    Hint {
                        visible: Bridge.backend === "mate"
                        text: "El escritorio de Caja no puede ser transparente, así que el vídeo de fondo tapa sus iconos. Con esta "
                              + "opción WLSelector dibuja el escritorio por su cuenta, encima del vídeo, imitando a Caja: los mismos "
                              + "iconos, nombres, posiciones (las de Caja), ajustes, menús y teclado. Al desactivarla vuelve el "
                              + "escritorio de Caja tal como estaba."
                    }
                    Hint {
                        visible: Bridge.backend === "wlroots"
                        text: "Con el escritorio de pcmanfm-qt no hace falta: WLSelector vuelve transparente su fondo y pone el vídeo "
                              + "debajo, así se ven SUS iconos y el vídeo a la vez. Esta opción es una alternativa (o para sway, niri… "
                              + "que no traen iconos): WLSelector dibuja la carpeta Escritorio por su cuenta, imitando a pcmanfm-qt con "
                              + "sus mismos ajustes, perfil y posiciones, y lo reemplaza en el inicio (vuelve al desactivarla)."
                    }

                    Hint {
                        visible: Bridge.otherX11
                        text: Bridge.backend === "xfce"
                              ? "WLSelector dibuja la carpeta Escritorio encima del vídeo y oculta los iconos de XFCE (vuelven al desactivarlo). Tienen su "
                                + "propia colocación: no siguen las posiciones de XFCE. Necesita el compositor de XFCE, que viene activado."
                              : Bridge.backend === "lxqt"
                              ? "WLSelector sustituye al escritorio de pcmanfm-qt (vuelve al desactivarlo) e imita sus iconos, ajustes y posiciones, encima "
                                + "del vídeo. Necesita un compositor, por ejemplo picom."
                              : "WLSelector dibuja la carpeta Escritorio encima del fondo. Necesita un compositor (por ejemplo picom) y no funciona en "
                                + "gestores de ventanas de mosaico, como i3 o bspwm."
                    }
                }

                Seccion {
                    title: "Colores del sistema"; corto: "Colores"; order: 7
                    Casilla {
                        id: colorsBox
                        text: "Colores del sistema según el fondo"
                        checked: Bridge.colors.on === true
                        enabled: checked || !(Bridge.colors.needed || Bridge.colors.busy)
                        onToggled: Bridge.setColors(checked, Bridge.colors.folders !== false, Bridge.colors.tone || "auto")
                        Component.onCompleted: Bridge.loadColors()
                    }
                    Hint {
                        text: Bridge.backend === "plasma"
                              ? "Al cambiar de fondo, WLSelector pone como color de énfasis de Plasma el color principal de la imagen (en un vídeo, de un "
                                + "fotograma). Al desactivarlo vuelve el que tenías."
                              : "Al cambiar de fondo, los programas GTK toman los colores de la imagen (en un vídeo, de un fotograma). "
                                + "Al desactivarlo vuelven tu tema y tus iconos. "
                                + (Bridge.backend === "x11" ? "Los programas abiertos lo muestran al volver a abrirlos." : "Los de GTK 4 lo muestran al volver a abrirlos.")
                    }
                    Hint { visible: !!Bridge.colors.busy; text: (Bridge.colors.busy || "") + "." }
                    Hint {
                        visible: !!Bridge.colors.needed
                        text: "Para usarlo instala estos paquetes:  " + (Bridge.colors.needed || "")
                    }
                    Casilla {
                        visible: Bridge.backend !== "plasma"
                        text: "También las carpetas (iconos Papirus)"
                        checked: Bridge.colors.folders !== false && !Bridge.colors.optional
                        enabled: colorsBox.checked && !Bridge.colors.optional
                        onToggled: Bridge.setColors(true, checked, Bridge.colors.tone || "auto")
                    }
                    Hint {
                        visible: Bridge.backend !== "plasma" && !!Bridge.colors.optional
                        text: "Para el color de las carpetas instala:  " + (Bridge.colors.optional || "")
                    }
                    Line {
                        visible: Bridge.backend !== "plasma"
                        enabled: colorsBox.checked
                        InLine { text: "Tono:"; beside: toneBox }
                        ComboBox {
                            id: toneBox
                            readonly property var values: ["auto", "dark", "light"]
                            model: ["Como tu tema", "Oscuro", "Claro"]
                            currentIndex: Math.max(0, values.indexOf(Bridge.colors.tone))
                            onActivated: (i) => Bridge.setColors(true, Bridge.colors.folders !== false, values[i])
                            Accessible.name: "Tono de los colores"
                        }
                    }
                }

                Seccion {
                    title: "Animaciones"; order: 8
                    Hint {
                        text: (Bridge.backend === "plasma"
                               ? "WLSelector sigue la preferencia de KDE «Velocidad de animación» (Ajustes del sistema → Accesibilidad / Comportamiento general). "
                               : "Para quitar las animaciones del selector, inicia WLSelector con WLSELECTOR_REDUCED_MOTION=1. ")
                              + "Estado actual: " + (Bridge.reducedMotion
                                    ? "animaciones reducidas: el HUD se muestra sin inclinación ni transiciones."
                                    : "animaciones activadas.")
                    }
                }

                Seccion {
                    title: "Escritorio"; order: 9
                    Hint {
                        text: "Backend: " + (Bridge.backend || "detectando…")
                              + (Bridge.backend === "plasma" ? " (KDE Plasma)" : Bridge.backend === "mate" ? " (MATE, X11)"
                                 : Bridge.backend === "xfce" ? " (XFCE, X11)" : Bridge.backend === "lxqt" ? " (LXQt, X11)" : Bridge.backend === "x11" ? " (gestor de ventanas de X11)"
                                 : Bridge.backend === "niri" ? " (niri, Wayland · imágenes con Noctalia o awww)"
                                 : Bridge.backend === "wlroots" ? " (Wayfire, sway u otro compositor wlroots)" : "")
                              + " · Fondos de vídeo: " + (Bridge.videoSupported
                                    ? (Bridge.backend === "mate" || Bridge.otherX11 ? "disponibles (mpv + xwinwrap)"
                                       : (Bridge.backend === "niri" || Bridge.backend === "wlroots") ? "disponibles (mpvpaper)"
                                                                 : "disponibles (plugin Smart Video Wallpaper Reborn)")
                                    : Bridge.backend === "plasma" ? "no disponibles; instala un plugin de vídeo para Plasma 6"
                                                                  : (Bridge.backend === "mate" || Bridge.otherX11) ? "no disponibles; instala mpv y xwinwrap"
                                                                  : "no disponibles; instala mpvpaper")
                    }
                }

                Seccion {
                    title: "Miniaturas"; order: 10
                    Hint { text: "Se guardan en caché para que la biblioteca y el HUD abran rápido. Regenéralas si alguna se ve mal o desactualizada." }
                    PathLabel { text: Bridge.thumbsDir }
                    Button {
                        text: "Regenerar todas las miniaturas"
                        icon.name: "view-refresh"
                        enabled: !Bridge.busy
                        onClicked: Bridge.regenerateThumbs()
                    }
                }

                Seccion {
                    title: "Biblioteca"; order: 11
                    Hint { text: "WLSelector indexa los archivos en su ubicación original: no los copia ni los modifica. Quitar un fondo o una carpeta de la biblioteca no borra los archivos." }

                    Texto { text: "Carpetas de la biblioteca"; font.weight: Font.DemiBold; Layout.topMargin: 6 }
                    Hint {
                        text: "WLSelector revisa estas carpetas y añade solo lo que copies en ellas."
                        Component.onCompleted: Bridge.loadFolders()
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
                            color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, folderRow.asking ? 0.09 : 0.05)
                            border.color: Qt.rgba(palette.text.r, palette.text.g, palette.text.b, 0.12)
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
                                    Accessible.name: "Abrir " + folderRow.modelData.path
                                }
                                ColumnLayout {
                                    spacing: 2
                                    Layout.fillWidth: true
                                    Texto {
                                        text: folderRow.asking
                                              ? "¿Quitar esta carpeta de la biblioteca? Sus " + folderRow.modelData.count + " fondos dejan de aparecer; los archivos no se borran."
                                              : folderRow.modelData.path
                                        elide: folderRow.asking ? Text.ElideNone : Text.ElideMiddle
                                        wrapMode: folderRow.asking ? Text.Wrap : Text.NoWrap
                                    }
                                    Hint {
                                        visible: !folderRow.asking
                                        text: (folderRow.modelData.count === 1 ? "1 fondo" : folderRow.modelData.count + " fondos")
                                              + (folderRow.modelData.own ? " · la carpeta de WLSelector: lo que descargas va aquí" : "")
                                              + (folderRow.modelData.exists ? "" : " · no está (¿disco sin montar?)")
                                    }
                                }
                                Button {
                                    visible: !folderRow.asking
                                    enabled: folderRow.modelData.exists
                                    text: "Abrir"
                                    icon.name: "document-open-folder"
                                    onClicked: Bridge.openFolder(folderRow.modelData.path)
                                    ToolTip.visible: hovered
                                    ToolTip.text: "Abrir en " + (fileManagerBox.currentIndex > 0 ? fileManagerBox.currentText
                                                                 : (Bridge.autoFileManager || "el gestor de archivos"))
                                }
                                Button {
                                    visible: !folderRow.asking
                                    text: "Quitar…"
                                    icon.name: "list-remove"
                                    onClicked: folderRow.asking = true
                                }
                                Button {
                                    visible: folderRow.asking
                                    text: "Quitar"
                                    icon.name: "list-remove"
                                    onClicked: { folderRow.asking = false; Bridge.removeFolder(folderRow.modelData.path) }
                                }
                                Button {
                                    visible: folderRow.asking
                                    text: "Cancelar"
                                    onClicked: folderRow.asking = false
                                }
                            }
                        }
                    }
                    Hint {
                        visible: Bridge.libraryFolders.length === 0
                        text: "Aún no hay carpetas."
                    }
                    Button {
                        text: "Añadir carpeta…"
                        icon.name: "folder-new"
                        onClicked: addFolderDialog.open()
                        FolderDialog {
                            id: addFolderDialog
                            title: "Añadir una carpeta de fondos"
                            onAccepted: Bridge.importPaths([selectedFolder])
                        }
                    }

                    Texto { text: "Gestor de archivos"; font.weight: Font.DemiBold; Layout.topMargin: 10 }
                    Hint { text: "Con él se abren las carpetas desde WLSelector: «Abrir», «Mostrar en la carpeta» y las carpetas de los iconos del escritorio." }
                    ComboBox {
                        id: fileManagerBox
                        Layout.preferredWidth: 360
                        textRole: "name"
                        valueRole: "id"
                        model: [{ id: "", name: "Automático (" + (Bridge.autoFileManager || "el del sistema") + ")" }].concat(Bridge.fileManagers)
                        currentIndex: Math.max(0, indexOfValue(Bridge.fileManager))
                        onActivated: Bridge.setFileManager(currentValue)
                        Accessible.name: "Gestor de archivos"
                        Component.onCompleted: Bridge.loadFileManagers()
                    }

                    Texto { text: "Archivo de la biblioteca"; opacity: 0.75; Layout.topMargin: 6 }
                    PathLabel { text: Bridge.dbPath }
                }

                Seccion {
                    title: "Pendiente (aún no implementado)"; corto: "Pendiente"; order: 12
                    Hint {
                        text: "• Rotación automática de fondos\n"
                              + "• Quedarse en la bandeja del sistema para abrir el HUD más rápido"
                    }
                }
                Item { Layout.preferredHeight: 20 }
            }
        }
    }
}
