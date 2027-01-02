// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Los dos pasos para usar el Workshop de Wallpaper Engine, en una tarjeta: 1) iniciar sesión en Steam; 2) instalar
// Wallpaper Engine con SteamCMD (para las escenas), con su barra de progreso. Solo se ve lo que falta: con todo listo,
// desaparece (salvo «always», que deja una línea con el estado).
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: card
    property bool always: false                       // mostrar también cuando ya está todo listo
    property bool closable: false                     // con «✕» para ocultarla («No uso Wallpaper Engine»)
    readonly property var st: Bridge.steam
    readonly property var job: Bridge.engineJob
    readonly property bool loggedIn: st.loggedIn === true
    readonly property bool working: job.running === true
    readonly property bool ready: loggedIn && st.engine === true && !st.engineFull && !working
    // login | install | working | failed | trim | ready
    readonly property string step: !loggedIn ? "login"
                                  : working ? "working"
                                  : job.phase === "failed" ? "failed"
                                  : st.engine !== true ? "install"
                                  : st.engineFull ? "trim" : "ready"

    visible: always || step !== "ready"
    Layout.fillWidth: true
    implicitHeight: body.implicitHeight + 28
    radius: wlAero ? 6 : 2
    color: wlAero ? "transparent" : Qt.rgba(0.106, 0.157, 0.22, 0.82)  // el azul de Steam, dejando ver el fondo
    border.width: wlAero ? 0 : 1
    border.color: Qt.rgba(0.4, 0.75, 0.96, 0.35)
    SkeuoSurface {                                    // Dark Aero: una placa gris, con el acento de la ventana
        visible: wlAero
        anchors.fill: parent
        radius: 6
        body: palette.alternateBase
    }

    function phaseText() {
        switch (job.phase) {
        case "downloading":
            return Tr.t("Descargando Wallpaper Engine… ") + job.pct + " %"
                   + (job.totalMB > 0 ? "  ·  " + job.doneMB + Tr.t(" de ") + job.totalMB + Tr.t(" MB") : "")
        case "verifying": return Tr.t("Comprobando los archivos… ") + job.pct + " %"
        case "trimming": return Tr.t("Quedándose solo con lo que usan las escenas…")
        }
        return Tr.t("Preparando la instalación (SteamCMD se conecta a Steam)…")
    }

    RowLayout {
        id: body
        anchors { fill: parent; leftMargin: 18; rightMargin: 18; topMargin: 14; bottomMargin: 14 }
        spacing: 16

        Item {                                         // número del paso o ✓, en un rombo
            Layout.alignment: Qt.AlignTop
            width: win.em * 2.3
            height: width
            Rectangle {
                anchors.centerIn: parent
                width: parent.width * 0.74
                height: width
                rotation: 45
                color: card.step === "ready" ? "#2e7d32" : card.step === "failed" ? "#b3412f" : "#66c0f4"
            }
            Label {
                anchors.centerIn: parent
                text: card.step === "ready" ? "✓" : card.step === "failed" ? "!" : card.step === "login" ? "1" : "2"
                font.bold: true
                font.pixelSize: parent.height * 0.5
                color: "#0b1a26"
            }
        }

        ColumnLayout {
            Layout.fillWidth: true
            spacing: 6
            Texto {
                color: wlAero ? palette.windowText : "white"
                font.weight: Font.DemiBold
                size: 1.1
                text: ({
                    login: Tr.t("Paso 1 de 2 · Inicia sesión en Steam"),
                    install: Tr.t("Paso 2 de 2 · Instala Wallpaper Engine para las escenas"),
                    working: Tr.t("Instalando Wallpaper Engine"),
                    failed: Tr.t("No se pudo instalar Wallpaper Engine"),
                    trim: Tr.t("Wallpaper Engine ocupa más de lo necesario"),
                    ready: Tr.t("Steam y Wallpaper Engine listos")
                })[card.step]
            }
            Texto {
                color: "#c7d5e0"
                size: 0.92
                text: {
                    switch (card.step) {
                    case "login":
                        return Bridge.steam.has32bit === false
                               ? Tr.t("Antes faltan las librerías de 32 bits de SteamCMD: el botón te dice cuáles instalar.")
                               : Tr.t("Hace falta una cuenta de Steam <b>con Wallpaper Engine comprado</b> (Steam solo deja descargar ")
                                 + Tr.t("su Workshop a quien lo tiene). No hay que instalar Steam ni abrir Wallpaper Engine. Para mirar ")
                                 + Tr.t("no hace falta. Ten el <b>teléfono a mano</b>: Steam Guard puede pedirte aprobar el inicio de sesión.")
                    case "install":
                        return Tr.t("Las escenas usan los efectos de Wallpaper Engine. WLSelector lo instala con SteamCMD y tu cuenta ")
                               + Tr.t("(unos 780 MB de descarga) y se queda solo con lo que necesitan: unos 90 MB. Los vídeos no lo necesitan.")
                    case "working":
                        return card.phaseText()
                    case "failed":
                        return card.job.error
                    case "trim":
                        return Tr.t("Está instalado entero (") + Bridge.steam.engineMB + Tr.t(" MB), pero las escenas solo usan su carpeta de ")
                               + Tr.t("efectos (unos 90 MB). Puedes liberar el resto sin perder nada.")
                    }
                    return Tr.t("Sesión iniciada como «") + Bridge.steam.account + Tr.t("». Las escenas usan Wallpaper Engine (")
                           + Bridge.steam.engineMB + Tr.t(" MB).")
                }
            }
            ProgressBar {
                Layout.fillWidth: true
                Layout.topMargin: 4
                visible: card.step === "working"
                from: 0
                to: 100
                value: card.job.pct
                indeterminate: card.job.phase === "preparing" || card.job.phase === "trimming"
                palette.highlight: wlAero ? win.palette.highlight : "#66c0f4"
            }
        }

        ColumnLayout {
            Layout.alignment: Qt.AlignVCenter
            spacing: 6
            Button {
                Layout.fillWidth: true
                Layout.minimumWidth: implicitWidth
                visible: card.step !== "ready" || card.always
                highlighted: card.step !== "ready"
                palette.highlight: wlAero ? win.palette.highlight : "#66c0f4"
                palette.highlightedText: wlAero ? win.palette.highlightedText : "#0b1a26"
                icon.source: card.step === "login" ? win.iconUrl("steam") : card.step === "working" ? "" : win.iconUrl("descargar")
                text: ({
                    login: Tr.t("Iniciar sesión en Steam"),
                    install: Tr.t("Instalar Wallpaper Engine"),
                    working: Tr.t("Cancelar"),
                    failed: Tr.t("Volver a intentar"),
                    trim: Tr.t("Liberar espacio"),
                    ready: Tr.t("Cerrar sesión")
                })[card.step]
                onClicked: {
                    switch (card.step) {
                    case "login": steamLoginDialog.begin(); break
                    case "install": case "failed": Bridge.installEngine(); break
                    case "working": Bridge.cancelEngine(); break
                    case "trim": Bridge.trimEngine(); break
                    case "ready": Bridge.steamLogout(); break
                    }
                }
            }
        }

        ToolButton {
            visible: card.closable && card.step !== "working"
            Layout.alignment: Qt.AlignTop
            text: "✕"
            palette.buttonText: "#c7d5e0"
            onClicked: Bridge.setSteamHidden(true)
            ToolTip.visible: hovered
            ToolTip.text: Tr.t("Ocultar este aviso (no uso Wallpaper Engine). Sigue en Workshop → Steam y en Ajustes.")
            Accessible.name: Tr.t("Ocultar el aviso de Steam")
        }
    }
}
