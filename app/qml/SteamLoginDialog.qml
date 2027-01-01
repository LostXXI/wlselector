// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector
// Iniciar sesión en Steam (para descargar fondos del Workshop de Wallpaper Engine). Cuenta y contraseña; después, si
// Steam lo pide, el código de Steam Guard (del correo o de la app del móvil). La contraseña se le pasa a SteamCMD y se
// olvida: WLSelector no la guarda.
import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Controls.impl

Dialogo {
    id: dlg
    property string step: "account"     // account | working | emailCode | appCode | phone | done | failed
    property string message: ""
    readonly property bool asking: step === "account" || step === "emailCode" || step === "appCode"
    wanted: 500
    title: Tr.t("Iniciar sesión en Steam")
    closePolicy: step === "working" || step === "phone" ? Popup.NoAutoClose : Popup.CloseOnEscape

    function begin() {
        step = "account"; message = ""
        user.text = Bridge.steam.account || ""
        password.text = ""; code.text = ""
        open();
        (user.text === "" ? user : password).forceActiveFocus()
    }
    function submit() {
        if (step === "account") {
            if (user.text.trim() === "" || password.text === "") return
            step = "working"; message = Tr.t("Preparando…")
            Bridge.steamLogin(user.text.trim(), password.text)
            password.text = ""
        } else if (step === "emailCode" || step === "appCode") {
            if (code.text.trim() === "") return
            Bridge.steamAnswer(code.text.trim())
            code.text = ""
        }
    }

    Connections {
        target: Bridge
        function onSteamLoginStep(s, msg) {
            if (!dlg.opened) return
            dlg.step = s
            dlg.message = msg
            if (s === "emailCode" || s === "appCode") code.forceActiveFocus()
            if (s === "phone") phonePopup.open(); else phonePopup.close()
        }
    }
    onRejected: if (step !== "done") Bridge.steamCancelLogin()

        Texto {
            visible: dlg.step === "account"
            text: Tr.t("Hace falta una cuenta de Steam que tenga <b>Wallpaper Engine</b> comprado. WLSelector descarga los fondos con ")
                  + Tr.t("SteamCMD, el descargador oficial de Valve: no hay que instalar Steam ni abrir Wallpaper Engine.")
        }
        Aviso {                                       // Steam Guard: casi todas las cuentas lo tienen
            visible: dlg.step === "account"
            icon: "telefono"
            tint: "#66c0f4"
            text: Tr.t("<b>Ten tu teléfono a mano.</b> Si tu cuenta usa Steam Guard, después de la contraseña Steam te pedirá ")
                  + Tr.t("<b>aprobar el inicio de sesión en la app de Steam</b> del móvil (o escribir un código). Hazlo en menos de ")
                  + Tr.t("un par de minutos o habrá que empezar de nuevo.")
        }
        Texto {
            visible: dlg.step === "account" && !Bridge.steam.installed
            opacity: 0.75
            text: Tr.t("La primera vez se descarga SteamCMD (unos 200 MB) en tu carpeta personal; no necesita permisos de administrador.")
        }
        Aviso {
            visible: dlg.step === "account" && Bridge.steam.has32bit === false
            icon: "aviso"
            text: Tr.t("SteamCMD es un programa de 32 bits y faltan sus librerías. En Void: <b>sudo xbps-install -S void-repo-multilib</b> y luego <b>sudo xbps-install -S glibc-32bit libgcc-32bit</b>; ")
                  + Tr.t("en Debian: <b>sudo apt install lib32gcc-s1</b>; en Arch: <b>sudo pacman -S lib32-gcc-libs</b>; ")
                  + Tr.t("en Fedora: <b>sudo dnf install glibc.i686 libgcc.i686</b>; en openSUSE: <b>sudo zypper install glibc-32bit libgcc_s1-32bit</b>.")
        }
        Label { text: Tr.t("Nombre de cuenta"); visible: dlg.step === "account" }
        TextField {
            id: user
            visible: dlg.step === "account"
            Layout.fillWidth: true
            placeholderText: Tr.t("El nombre con el que entras a Steam (no tu apodo)")
            inputMethodHints: Qt.ImhNoAutoUppercase | Qt.ImhNoPredictiveText
            onAccepted: password.forceActiveFocus()
        }
        Label { text: Tr.t("Contraseña"); visible: dlg.step === "account" }
        TextField {
            id: password
            visible: dlg.step === "account"
            Layout.fillWidth: true
            echoMode: TextInput.Password
            inputMethodHints: Qt.ImhSensitiveData | Qt.ImhNoPredictiveText
            onAccepted: dlg.submit()
        }
        Texto {
            visible: dlg.step === "account"
            opacity: 0.75
            size: 0.9
            text: Tr.t("WLSelector no guarda tu contraseña: se la pasa a SteamCMD, que guarda solo un permiso de sesión ")
                  + Tr.t("(como la app de Steam). Puedes cerrarla cuando quieras en Ajustes → Steam y Wallpaper Engine.")
        }

        Texto {
            visible: dlg.step === "emailCode" || dlg.step === "appCode"
            text: dlg.step === "emailCode"
                  ? Tr.t("Steam te envió un <b>código de Steam Guard</b> por correo. Escríbelo aquí:")
                  : Tr.t("Abre la <b>app de Steam</b> del móvil → Steam Guard y escribe el código que aparece:")
        }
        TextField {
            id: code
            visible: dlg.step === "emailCode" || dlg.step === "appCode"
            Layout.fillWidth: true
            font.capitalization: Font.AllUppercase
            inputMethodHints: Qt.ImhUppercaseOnly | Qt.ImhNoPredictiveText
            onAccepted: dlg.submit()
        }

        RowLayout {
            visible: dlg.step === "working"
            spacing: 10
            BusyIndicator { running: dlg.step === "working" }
            Texto { text: dlg.message }
        }
        Texto {
            visible: dlg.step === "done"
            text: Tr.t("✓ Sesión iniciada como <b>") + dlg.message + Tr.t("</b>. Ya puedes descargar vídeos del Workshop.")
        }
        TarjetaSteam {                                // el paso 2: instalar Wallpaper Engine (para las escenas)
            visible: dlg.step === "done" && step !== "ready"
        }
        Texto {
            visible: dlg.step === "failed"
            color: "#ff8a80"
            text: Tr.t("No se pudo iniciar sesión: ") + dlg.message
        }

    // Botones como en las demás ventanas: «Cancelar» y, a su derecha, la acción principal (que no cierra la ventana).
    footer: Item {
        implicitHeight: footerRow.implicitHeight + 32
        RowLayout {
            id: footerRow
            anchors { fill: parent; leftMargin: 20; rightMargin: 20; topMargin: 12; bottomMargin: 20 }
            spacing: 8
            Item { Layout.fillWidth: true }
            Button {
                text: dlg.step === "done" ? Tr.t("Cerrar") : Tr.t("Cancelar")
                onClicked: dlg.reject()
            }
            Button {
                visible: dlg.asking || dlg.step === "failed"
                text: dlg.step === "failed" ? Tr.t("Volver a intentar") : dlg.step === "account" ? Tr.t("Iniciar sesión") : Tr.t("Enviar código")
                highlighted: true
                enabled: dlg.step === "failed" || (dlg.step === "account" ? user.text.trim() !== "" && password.text !== "" : code.text.trim() !== "")
                onClicked: dlg.step === "failed" ? dlg.begin() : dlg.submit()
            }
        }
    }

    // Mientras SteamCMD espera que se apruebe el inicio de sesión en la app de Steam del móvil.
    Popup {
        id: phonePopup
        parent: Overlay.overlay
        anchors.centerIn: parent
        modal: true
        closePolicy: Popup.NoAutoClose
        width: Math.min(440, parent ? parent.width - 32 : 440)
        padding: 24
        ColumnLayout {
            width: phonePopup.availableWidth
            spacing: 14
            IconImage {
                Layout.alignment: Qt.AlignHCenter
                sourceSize: Qt.size(56, 56)
                source: win.iconUrl("telefono")
                color: "#66c0f4"
            }
            Texto {
                text: Tr.t("Confirma el inicio de sesión en tu teléfono")
                size: 1.3
                font.weight: Font.Bold
                horizontalAlignment: Text.AlignHCenter
            }
            Texto {
                text: Tr.t("Abre la <b>app de Steam</b> en tu móvil. Te aparecerá un aviso de <b>Steam Guard</b> con este inicio ")
                      + Tr.t("de sesión: pulsa <b>«Aprobar»</b>. Esta ventana se cerrará sola en cuanto Steam lo confirme.")
                horizontalAlignment: Text.AlignHCenter
                opacity: 0.85
            }
            RowLayout {
                Layout.alignment: Qt.AlignHCenter
                spacing: 10
                BusyIndicator { running: phonePopup.visible; Layout.preferredHeight: 28; Layout.preferredWidth: 28 }
                Texto { text: Tr.t("Esperando a Steam…"); opacity: 0.7; Layout.fillWidth: false; wrapMode: Text.NoWrap }
            }
            Button {
                Layout.alignment: Qt.AlignHCenter
                text: Tr.t("Cancelar el inicio de sesión")
                onClicked: { phonePopup.close(); dlg.reject() }
            }
        }
    }
}
