// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// «Bridge»: lo que ven las ventanas de WLSelector. Aquí no hay lógica: las propiedades las pone Go (cmd/wlselector-gui) y las
// funciones lo llaman. No se llama Bridge.qml porque taparía el nombre «Bridge» en esta carpeta.
import QtQuick

Conexion {
    // ── Entorno ──
    property bool wayland: false
    property bool glass: false            // el compositor desenfoca detrás de la ventana
    property bool reducedMotion: false
    property int screenWidth: 1920        // pantalla principal en píxeles reales
    property int screenHeight: 1080
    property int fitW: 1920               // la pantalla más grande: a ella se ajustan las imágenes
    property int fitH: 1080
    property string shortcut: "Meta+Alt+W"   // en niri, el elegido con «Cambiar atajo…»
    function fitWidth() { return fitW }
    function fitHeight() { return fitH }
    function fitSizeText() { return fitW + "×" + fitH }

    // ── Escritorio ──
    property string backend: ""
    readonly property bool otherX11: backend === "xfce" || backend === "lxqt" || backend === "x11"   // X11 sin KDE ni MATE
    readonly property bool gnomeLike: backend === "gnome" || backend === "cinnamon" || backend === "budgie"   // fondo con gsettings
    readonly property string desktopName: ({ plasma: Tr.t("KDE Plasma"), mate: "MATE", xfce: "XFCE", lxqt: "LXQt", x11: "X11",
                                             gnome: "GNOME", cinnamon: Tr.t("Cinnamon"), budgie: Tr.t("Budgie"),
                                             ninguno: Tr.t("escritorio no compatible todavía") })[backend] || backend
    property string sessionType: ""       // "wayland" o "x11"
    property string installPrefix: ""     // la orden para instalar paquetes aquí («sudo apt install»), o ""
    // «:  sudo apt install mpv» (o «con el gestor de paquetes de tu sistema»), para los avisos de lo que falta
    function installHint(pkgs) { return installPrefix ? ":  " + installPrefix + " " + pkgs : Tr.t(" con el gestor de paquetes de tu sistema") }
    property bool videoSupported: false
    property string dbPath: ""
    property string thumbsDir: ""
    property int pauseMode: 0
    property bool batteryPauses: true
    property int batteryLevel: 10
    property bool videoPluginInstalled: false
    property bool desktopIcons: false
    property var colors: ({})             // colores del sistema según el fondo: on, folders, tone, busy, needed, optional
    signal statusChanged()
    property bool videoSound: false        // el sonido de los vídeos de fondo
    property int videoVolume: 50
    function setVideoSettings(mode, battery, level, sound, volume) {
        call("setVideoSettings", mode, battery, level, sound === undefined ? videoSound : sound,
             volume === undefined ? videoVolume : volume)
    }
    // ── AppImage: integrarlo en el sistema (menú, atajo…) ──
    property string appImageOffer: ""     // "" | "integrar" | "actualizar"
    function integrateAppImage() { call("integrateAppImage") }
    function dismissAppImage(forever) { call("dismissAppImage", forever) }

    // ── Actualizaciones del AppImage integrado (cmd/wlselector-gui/actualizar.go) ──
    property bool updateSupported: false   // hay un AppImage integrado que actualizar
    property bool updateCheck: true        // buscar al abrir la ventana
    property bool updatePrerelease: false  // contar también las versiones de prueba
    property string updateCurrent: ""
    property string updateState: ""        // "" | checking | available | downloading | installing | done | uptodate | error | terminal
    property string updateVersion: ""
    property string updatePage: ""
    property string updateNotes: ""
    property bool updateTest: false        // la nueva es de prueba
    property int updateProgress: 0
    property string updateError: ""
    property bool updateDismissed: false   // «Ahora no»: el aviso no sale hasta la próxima vez que se abra
    signal quitRequested()
    function checkUpdate() { call("checkUpdate") }
    function setUpdateOptions(check, prerelease) { call("setUpdateOptions", check, prerelease) }
    function installUpdate() { call("installUpdate") }
    function dismissUpdate() { call("dismissUpdate") }
    function restartApp() { call("restartApp") }
    // ── Diseño de las ventanas (Ajustes → UI) ──
    property string theme: ""             // "" (el de siempre) o "aero" (Dark Aero)
    // ── Por qué está parado el fondo (barra de abajo), una línea por motivo; "" si no lo está ──
    property string pauseNote: ""
    function setTheme(t) { call("setTheme", t) }
    // ── Versión portable: modo prueba (los fondos son solo para esta sesión) ──
    property bool portable: false
    property bool trialMode: false        // los fondos que se pongan son de prueba
    property bool trialKeep: false        // «Mantener el fondo al iniciar sesión»
    property bool trialActive: false      // hay un fondo de prueba puesto
    property var otherManagers: []        // otros programas de fondos en marcha (Waywallen, swww…)
    signal trialEnded(bool quit)
    function loadTrial() { call("loadTrial") }
    function setTrialKeep(on) { call("setTrialKeep", on) }
    function endTrial(thenQuit) { call("endTrial", thenQuit) }
    function setDesktopIcons(on) { call("setDesktopIcons", on) }
    function loadDesktopIcons() { call("loadDesktopIcons") }
    function loadColors() { call("loadColors") }
    function setColors(on, folders, tone) { call("setColors", on, folders, tone) }
    function openShortcutSettings() { call("openShortcutSettings") }
    function registerMateShortcut() { call("registerMateShortcut") }
    function registerNiriShortcut() { call("registerShortcut", "niri-shortcut") }
    function changeNiriShortcut(key) { call("changeNiriShortcut", key) }   // key con la sintaxis de niri: Mod+Shift+S
    signal niriShortcutChanged(bool ok, string message)
    function registerX11Shortcut() { call("registerShortcut", "x11-shortcut") }
    function registerWlrShortcut() { call("registerShortcut", "wlr-shortcut") }
    function registerGnomeShortcut() { call("registerShortcut", "gnome-shortcut") }

    // ── Biblioteca ──
    property var wallpapers: []
    property bool loaded: false
    property bool hudResident: false      // el selector rápido se oculta al cerrarse en vez de terminar (ver sesion.go)
    property bool busy: false
    property string currentId: ""         // fondo de la pantalla de destino
    property int thumbVersion: 0          // cambia al regenerar las miniaturas, para volver a cargarlas
    property string defaultFolder: ""     // Imágenes/WLSelector (o la que ya tenía): lo que se copia ahí aparece solo
    readonly property string folderName: defaultFolder !== "" ? defaultFolder.replace(/\/+$/, "").split("/").pop() : "WLSelector"
    signal wallpapersAboutToChange()      // la ventana congela su selección para restaurarla después
    signal applied(bool ok, string id, string message)
    signal notice(string text, bool isError)
    signal error(string message)
    signal removed(string id, string path)
    function refresh() { call("refresh") }
    function apply(id) { call("apply", id) }
    function applyFile(path) { call("applyFile", path) }
    function setFavorite(id, on) { call("setFavorite", id, on) }
    function importPaths(paths) { call("importPaths", texts(paths)) }
    function importWithChoice(paths, videos, choice, codec, remember) { call("importWithChoice", texts(paths), videos, choice, codec, remember) }
    function removeWallpaper(id) { call("removeWallpaper", id) }
    function removeMany(ids, trashFiles) { call("removeMany", ids, trashFiles) }
    function regenerateThumbs() { call("regenerateThumbs") }
    function revealInFolder(path) { call("revealInFolder", path) }
    function openDefaultFolder() { call("openDefaultFolder") }
    // Carpetas de la biblioteca ({path, count, exists, own}) y gestor de archivos con que se abren
    property var libraryFolders: []
    property var fileManagers: []          // {id, name, icon} de los instalados
    property string fileManager: ""        // el elegido; "" = el predeterminado del sistema
    property string autoFileManager: ""    // nombre del predeterminado del sistema
    function loadFolders() { call("loadFolders") }
    function removeFolder(path) { call("removeFolder", path) }
    function openFolder(path) { call("openFolder", path) }
    function openSteamPage(id) { call("openSteamPage", id) }   // la página del fondo en Steam (para suscribirse)
    function loadFileManagers() { call("loadFileManagers") }
    function setFileManager(id) { call("setFileManager", id) }
    function formatSize(bytes) {
        if (!(bytes > 0)) return ""
        const mb = bytes / 1048576
        return mb >= 1 ? mb.toFixed(1) + Tr.t(" MB") : Math.max(1, Math.floor(bytes / 1024)) + Tr.t(" KB")
    }

    // ── Pantalla de destino ──
    property var screens: []
    property string hostScreen: ""        // pantalla en la que está la ventana (la pone la ventana)
    property string target: ""            // "" = la de la ventana, "*" = todas, o el nombre de una
    property string targetLabel: ""
    property bool screenPicker: false     // el escritorio admite un fondo por pantalla
    onHostScreenChanged: call("setHostScreen", hostScreen)
    onTargetChanged: call("setTarget", target)
    function cycleTarget() { call("cycleTarget") }
    function cursorScreenIndex() { return call("cursorScreenIndex") }
    function accentOf(path) { return call("accentOf", path) }    // color de acento sacado de una imagen, o ""

    // ── Conversiones y descargas ──
    property bool taskActive: false
    property int taskProgress: 0
    property string taskText: ""
    property string largeVideoPolicy: "ask"   // vídeos más grandes que la pantalla al importar: ask | 30 | 60 | keep
    onLargeVideoPolicyChanged: call("setLargeVideoPolicy", largeVideoPolicy)
    property string codecPolicy: "auto"       // formato de las conversiones: auto | h264 | hevc | vp9 | mpeg2video
    // Análisis de las gráficas (`wlselector hw --json`): cards (label, role, driver, vaDriver, error, primary, decodes,
    // missing), decode (códec → bits que decodifica la principal), old, formats (id, name, hw, detail, recommended), advice.
    property var hardware: ({ cards: [], decode: {}, formats: [], old: false, advice: "" })
    function setCodecPolicy(codec) { call("setCodecPolicy", codec) }
    function refreshHardware() { call("refreshHardware") }
    function codecName(codec) {
        return ({ h264: "H.264", hevc: Tr.t("HEVC (H.265)"), vp9: "VP9", av1: "AV1", vp8: "VP8", mpeg2video: "MPEG-2",
                  vc1: Tr.t("VC-1 (WMV9)"), mpeg4: "MPEG-4" })[codec] || String(codec).toUpperCase()
    }
    function primaryCard() { return hardware.cards.find(c => c.primary) || null }
    signal largeVideosFound(var videos, var paths)
    signal optimizeOffer(var videos)
    signal adjustReady(var info)              // target, source, name, width, height
    signal linkInfoReady(string url, var info)
    signal linkInfoFailed(string url, string message)
    signal linkPreviewReady(string url, string path)
    signal linkPreviewFailed(string url, string message)
    function requestOptimize(path) { call("requestOptimize", path) }
    function optimizeVideos(videos, choice, codec) { call("optimizeVideos", videos, choice, codec) }
    function openAdjust(path, name) { call("openAdjust", path, name) }
    function adjustImage(target, name, sx, sy, x, y, fill, applyNow) { call("adjustImage", target, name, sx, sy, x, y, fill, applyNow) }
    // «Ajustar escena»: las opciones de una escena de Wallpaper Engine, con vista previa.
    signal sceneReady(var info)                       // properties, missing, engine, width, height, id, path, name
    signal scenePreviewReady(string path, string file)
    signal scenePreviewFailed(string message)
    function openScene(id, path, name) { call("openScene", id, path, name) }
    function scenePreview(path, values, w, h) { call("scenePreview", path, values, w, h) }
    function saveScene(id, path, changed, applyNow) { call("saveScene", id, path, changed, applyNow) }
    property var sceneSettings: ({ live: true, fps: 0, fpsUsed: 30, quality: 1, sound: true, media: true, desktopLive: false,
                                   oldGpu: false, camera: false, cameraZoom: 110, gpu: "auto", gpuUsed: "", hasDedicated: false,
                                   play: false, playVolume: 50, gamePause: true, games: [], notGames: [],
                                   gpuLimit: 0, gpuLimitUsed: 35, gpuLimitAuto: 35 })
    function setSceneGames(on, games, notGames) { call("setSceneGames", on, games, notGames) }   // modo juego
    function setSceneGPULimit(percent) { call("setSceneGPULimit", percent) }   // 0: automático; -1: sin límite
    function setScenePlay(on, volume) { call("setScenePlay", on, volume) }   // música y sonidos de las escenas
    function loadSceneSettings() { call("loadSceneSettings") }
    function setSceneGPU(prefer) { call("setSceneGPU", prefer) }   // "auto" (la dedicada) o "integrada"
    // media, camera y cameraZoom: si no se dan, se quedan como están
    function setSceneSettings(live, fps, quality, sound, media, camera, cameraZoom) {
        call("setSceneSettings", live, fps, quality, sound, media === undefined ? sceneSettings.media !== false : media,
             camera === undefined ? sceneSettings.camera === true : camera,
             cameraZoom === undefined ? (sceneSettings.cameraZoom || 110) : cameraZoom)
    }
    function clipboardUrl() { return call("clipboardUrl") }
    function linkInfo(url) { call("linkInfo", url) }
    function linkPreview(url) { call("linkPreview", url) }
    function linkDownload(url, format, convertTo, reencode, title, applyAfter, audio) {
        call("linkDownload", url, format, convertTo, reencode, title, applyAfter, audio === true)
    }
    property bool linkAudio: false           // «Con audio» en «Descargar con enlace» (se recuerda)
    function setLinkAudio(on) { call("setLinkAudio", on) }

    // ── Steam (Workshop de Wallpaper Engine) ──
    // installed: SteamCMD descargado; account: cuenta; loggedIn: sesión guardada; adult: contenido para adultos permitido
    // engine: Wallpaper Engine listo para las escenas; engineFull: instalado entero (se puede recortar); engineMB: lo que ocupa
    // engineSource: de dónde salen sus archivos (custom: la carpeta elegida · own: el que instaló WLSelector · steam: el del
    // cliente de Steam); engineDir: esa carpeta; engineFolders: [{ path, kind: projects | workshop }] carpetas de fondos
    // que ya hay en el equipo (los proyectos de su editor y el Workshop del cliente de Steam)
    property var steam: ({ installed: false, account: "", loggedIn: false, adult: false, has32bit: true,
                           engine: false, engineFull: false, engineMB: 0, engineSource: "", engineDir: "", engineFolders: [], apiKey: "" })
    signal steamLoginStep(string step, string message)   // password | emailCode | appCode | phone | working | done | failed
    // Instalación de Wallpaper Engine: running; phase (preparing | downloading | verifying | trimming | done | failed |
    // cancelled); pct (0–100); doneMB y totalMB (0 si no se sabe); error
    property var engineJob: ({ running: false, phase: "", pct: 0, doneMB: 0, totalMB: 0, error: "" })
    property bool steamHidden: false       // el aviso de Steam de arriba de la ventana, oculto («No uso Wallpaper Engine»)
    function setSteamHidden(on) { call("setSteamHidden", on) }
    function installEngine() { call("installEngine") }
    function cancelEngine() { call("cancelEngine") }
    function trimEngine() { call("trimEngine") }
    function removeEngine() { call("removeEngine") }
    function setEngineFolder(folder) { call("setEngineFolder", folder) }    // "" vuelve a buscarlo solo
    signal steamLoginNeeded()
    function loadSteam() { call("loadSteam") }
    function steamLogin(user, password) { call("steamLogin", user, password) }
    function steamAnswer(code) { call("steamAnswer", code) }
    function steamCancelLogin() { call("steamCancelLogin") }
    function steamLogout() { call("steamLogout") }
    function setSteamAdult(on) { call("setSteamAdult", on) }
    // Clave de la API de Steam (opcional): steam.apiKey es la guardada, tapada («••••1A2B»), o "".
    property bool steamKeyBusy: false      // probándola con Steam
    property string steamKeyError: ""      // por qué no se guardó
    function setSteamApiKey(key) { call("setSteamApiKey", key) }
    function removeSteamApiKey() { call("removeSteamApiKey") }

    // ── Novedades ──
    property var changelog: []             // [{ version, es: [...], en: [...], ja: [...] }], la más nueva primero
    property bool changelogAtStart: false  // enseñarlas al abrir (se acaba de actualizar)
    function changelogSeen() { call("changelogSeen") }

    // ── Selector rápido ──
    property string mascotUrl: ""
    property bool showMascot: true
    onShowMascotChanged: call("setShowMascot", showMascot)
    function setMascotImage(url) { call("setMascotImage", String(url)) }
    function openHud() { call("openHud") }
    property bool hudResidentSetting: true   // Ajustes: el selector rápido se queda preparado para abrirse al instante
    function setHudResident(on) { call("setHudResident", on) }
    function hudClosing() { call("hudClosing") }
}
