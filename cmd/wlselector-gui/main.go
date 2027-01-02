// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// wlselector-gui es la interfaz gráfica de WLSelector. Para todo lo que toca el escritorio o la biblioteca llama a la CLI
// `wlselector` sin esperar: la interfaz nunca se queda parada por Plasma ni por ffmpeg.
//
//	wlselector-gui                      ventana principal (--page=N: 0 Biblioteca, 1 Workshop, 2 Ajustes, 3 Acerca de)
//	wlselector-gui --hud                selector rápido a pantalla completa (--imagenes: empieza en imágenes)
//	wlselector-gui --desktop            iconos del escritorio de WLSelector, encima del fondo animado (--profile=P: el de pcmanfm-qt)
//	wlselector-gui --import <ruta>...   ventana principal e importa esas rutas («Abrir con» desde el gestor de archivos)
//	wlselector-gui --link=<enlace>      «Descargar con enlace» con ese enlace ya analizado
//	wlselector-gui --appimage-thumb <AppImage> <salida.png> [tamaño]   icono de un AppImage (para el gestor de archivos)
//
// WLSELECTOR_TIMING=1 imprime cuánto tarda en aparecer el primer fotograma.
package main

import (
	"fmt"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/LostXXI/wlselector"
	"github.com/LostXXI/wlselector/internal/apps"
	"github.com/LostXXI/wlselector/internal/gpu"
	"github.com/LostXXI/wlselector/internal/qml"
	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/LostXXI/wlselector/internal/workshop"
)

var started = time.Now()

func main() {
	if slices.Contains(os.Args, "--version") {
		fmt.Println("WLSelector", wlselector.Version())
		return
	}
	if i := slices.Index(os.Args, "--appimage-thumb"); i >= 0 { // lo llama el gestor de archivos (miniaturas.go)
		os.Exit(runAppImageThumb(os.Args[i+1:]))
	}
	sys.MoveLegacy() // las carpetas de cuando se llamaba NekoWall (antes que Qt, que crearía la de ajustes vacía)
	sys.AddUserBin()
	sys.AddBundledTools()
	if slices.Contains(os.Args, "--hud") {
		os.Exit(runHud())
	}
	if slices.Contains(os.Args, "--desktop") {
		os.Exit(runDesktop())
	}
	os.Exit(runMain())
}

// startUI arranca Qt y prepara los archivos de las ventanas. widgets: si usan controles (el selector no).
func startUI(widgets bool) bool {
	// Gráfica antigua: Qt dibuja con el procesador y las ventanas prescinden de los efectos, que pueden colgarla.
	old := gpu.Old()
	if old && os.Getenv("QT_QUICK_BACKEND") == "" {
		sys.SetOwnEnv("QT_QUICK_BACKEND", "software")
		sys.SetOwnEnv("QT_FFMPEG_DECODING_HW_DEVICE_TYPES", ",") // la vista previa de los enlaces, sin decodificar por hardware
	}
	if d := sys.QtSettingsHome(); d != "" { // versión portable: los ajustes y las cachés de la ventana, en su carpeta
		qml.SettingsHome(d)
		sys.PortableCaches()
	}
	qml.Init(widgets)
	qml.PickIconTheme() // fuera de KDE, el tema de iconos del sistema (y otro de respaldo): con iconos y rápida
	apps.PreferredFileManager = preferredFileManager
	qml.Context("wlSimple", old || os.Getenv("QT_QUICK_BACKEND") == "software")
	qml.Context("wlVersion", wlselector.Version())
	qml.Context("wlAero", aeroTheme()) // el diseño Dark Aero (tema.go)
	dir, err := uiDir()
	if err != nil {
		fmt.Fprintln(os.Stderr, "error: no se pudieron preparar las ventanas:", err)
		return false
	}
	qml.Dir = dir
	return connectLanguage()
}

func timing() {
	if os.Getenv("WLSELECTOR_TIMING") == "1" {
		fmt.Fprintf(os.Stderr, "[timing] primer fotograma: %d ms desde main (epoch %d)\n", time.Since(started).Milliseconds(), time.Now().UnixMilli())
	}
}

func runHud() int {
	s := openSession()
	if s == nil {
		return 0 // había un selector abierto: se le ha pedido que se cierre
	}
	b := newBridge()
	b.prefetch() // la lista se va leyendo mientras Qt arranca
	if !startUI(false) || !b.connect() {
		return 1
	}
	b.Do("hudClosing", func(qml.Args) { s.hidden() })
	// Preparado: al cerrarse se oculta (Hud.qml) y se queda esperando la siguiente pulsación.
	b.Set(map[string]any{"hudResident": s.stays()})
	b.Expose("Bridge")
	// Con layer-shell en Wayland si el módulo existe; si no (X11, p. ej. MATE), el selector normal.
	file := "Hud.qml"
	if b.wayland && qml.HasModule("org/kde/layershell") {
		file = "HudWayland.qml"
	}
	var w *qml.Window
	qml.On("frame", func() {
		if b.glass {
			w.BlurBehind() // KWin puede ignorarlo antes del primer fotograma
		}
		timing()
		b.watch()
		b.syncFolders() // fondos nuevos en las carpetas, sin retrasar la apertura
	})
	if w = qml.Open(file); w == nil {
		return 1
	}
	if b.glass {
		w.BlurBehind()
	}
	s.onPress = func() { w.Call("leave") }
	s.onStay = func() { w.Call("stay") }
	s.onToggle = func() { w.Call("close") }
	s.onShow = func(images bool) {
		t0 := time.Now()
		refreshLanguage() // pudo cambiarse en Ajustes mientras estaba oculto
		b.loadStatus()    // el fondo actual pudo cambiar mientras estaba oculto
		b.loadList()      // y la lista, si se preparó al iniciar sesión (la vigilancia empieza al mostrarse; sin cambios no se redibuja)
		w.Call(map[bool]string{false: "reopen", true: "reopenImages"}[images])
		if b.glass { // KWin puede ignorar el desenfoque hasta que la ventana se ve
			w.BlurBehind()
			time.AfterFunc(80*time.Millisecond, func() { qml.Post(w.BlurBehind) })
		}
		if os.Getenv("WLSELECTOR_TIMING") == "1" {
			fmt.Fprintf(os.Stderr, "[timing] mostrado de nuevo: %d ms (epoch %d)\n", time.Since(t0).Milliseconds(), time.Now().UnixMilli())
		}
		b.syncFolders()
	}
	code := qml.Exec()
	s.close()
	return code
}

func runMain() int {
	go ensureThumbnailer()
	b := newBridge()
	if !openMain(b) {
		return 1
	}
	if paths := importArgs(os.Args); len(paths) > 0 {
		qml.Post(func() { b.importPaths(paths) })
	}
	return qml.Exec()
}

// openMain abre la ventana principal.
func openMain(b *bridge) bool {
	b.prefetch()
	if !startUI(true) {
		return false
	}
	qml.Context("wlDark", chooseStyle())
	qml.NetworkCache(workshop.ThumbsDir(), 200<<20)
	if !b.connect() {
		return false
	}
	b.connectLibrary()
	b.connectFolders()
	b.connectTasks()
	b.connectSteam()
	b.connectDesktop()
	b.connectTrial()
	b.connectScenes()
	b.connectAppImage()
	b.connectUpdates()
	b.connectTheme()
	b.connectPauses()
	b.connectChangelog()
	b.Expose("Bridge")
	qml.On("frame", timing)
	if !connectWorkshop() || !connectSteamShop() || qml.Open("Main.qml") == nil {
		return false
	}
	b.watch()
	b.loadVideoSettings()
	b.loadAppImage()
	b.loadUpdates()
	b.syncFolders()
	return true
}

// importArgs son las rutas que siguen a --import.
func importArgs(args []string) []string {
	i := slices.Index(args, "--import")
	if i < 0 {
		return nil
	}
	rest := args[i+1:]
	if end := slices.IndexFunc(rest, func(a string) bool { return strings.HasPrefix(a, "--") }); end >= 0 {
		rest = rest[:end]
	}
	return rest
}

// chooseStyle elige el aspecto de los controles: WLEstilo, el propio (app/qml/WLEstilo, sobre Fusion, que viene con Qt),
// igual en todos los escritorios. Con WLSELECTOR_STYLE=nativo, el de antes: Breeze en KDE si su módulo de QML está
// instalado (qqc2-desktop-style) y si no, Fusion. Devuelve si se ponen los colores oscuros propios: con WLEstilo siempre
// (salvo que se pida claro); con el nativo, fuera de KDE, salvo que el sistema pida claro o ya dé una paleta oscura. (En
// niri, por ejemplo, Qt no sabe el modo del sistema y caía en la paleta clara.)
func chooseStyle() (dark bool) {
	if os.Getenv("QT_QUICK_CONTROLS_STYLE") != "" {
		return false
	}
	kde := sys.CurrentDesktopIs("KDE")
	switch {
	case os.Getenv("WLSELECTOR_STYLE") != "nativo":
		// WLEstilo va con sus propios colores oscuros en todos los escritorios (también en KDE): la ventana deja ver el
		// fondo de pantalla oscurecido detrás. Salvo que se pida claro.
		qml.ImportPath(qml.Dir)
		if aeroTheme() {
			qml.Style("WLAero")
		} else {
			qml.Style("WLEstilo")
		}
		// Los cuadros de Qt para elegir archivos o carpetas (cuando el escritorio no da los suyos, como en Wayfire sin
		// portal) tienen versiones para los estilos de Qt, pero no para WLEstilo: Qt 6.8 (el del AppImage) caía en la
		// básica, con la barra de la ruta en blanco aunque los colores sean oscuros, y el texto no se leía. Con este
		// selector usan la de Fusion, el estilo del que parte WLEstilo (el Qt 6.11 de Void ya lo hacía solo).
		if os.Getenv("QT_FILE_SELECTORS") == "" {
			sys.SetOwnEnv("QT_FILE_SELECTORS", "Fusion")
		}
		if i := qml.GetInfo(); os.Getenv("WLSELECTOR_LIGHT") != "" || i.LightAsked {
			return false
		}
		if aeroTheme() {
			qml.Palette(aeroColors())
		} else {
			qml.Palette(darkColors())
		}
		return true
	case kde && qml.HasModule("org/kde/desktop"):
		qml.Style("org.kde.desktop")
		return false
	default:
		qml.Style("Fusion")
	}
	if i := qml.GetInfo(); kde || os.Getenv("WLSELECTOR_LIGHT") != "" || i.LightAsked || i.DarkPalette {
		return false
	}
	qml.Palette(darkColors())
	return true
}

// Grupos y papeles de QPalette, para las paletas propias.
const palAll, palDisabled = 5, 1 // QPalette::All y Disabled

const (
	palWindowText      = 0
	palButton          = 1
	palLight           = 2
	palMidlight        = 3
	palDarkRole        = 4
	palMid             = 5
	palText            = 6
	palBrightText      = 7
	palButtonText      = 8
	palBase            = 9
	palWindow          = 10
	palShadow          = 11
	palHighlight       = 12
	palHighlightedText = 13
	palLink            = 14
	palAlternateBase   = 16
	palToolTipBase     = 18
	palToolTipText     = 19
	palPlaceholderText = 20
)

// darkColors es la paleta oscura propia. Main.qml repite los mismos colores para los controles de Qt Quick, que toman la
// paleta de la ventana y no la de la aplicación.
func darkColors() []qml.Color {
	return []qml.Color{
		{Group: palAll, Role: palWindow, Value: "#17171a"}, {Group: palAll, Role: palWindowText, Value: "#ece8e3"},
		{Group: palAll, Role: palBase, Value: "#111113"}, {Group: palAll, Role: palAlternateBase, Value: "#1c1c20"},
		{Group: palAll, Role: palToolTipBase, Value: "#26262b"}, {Group: palAll, Role: palToolTipText, Value: "#ece8e3"},
		{Group: palAll, Role: palPlaceholderText, Value: "#8f8b86"}, {Group: palAll, Role: palText, Value: "#ece8e3"},
		{Group: palAll, Role: palButton, Value: "#26262b"}, {Group: palAll, Role: palButtonText, Value: "#ece8e3"},
		{Group: palAll, Role: palBrightText, Value: "#ff8a80"}, {Group: palAll, Role: palLink, Value: "#39c5bb"},
		{Group: palAll, Role: palHighlight, Value: "#39c5bb"}, {Group: palAll, Role: palHighlightedText, Value: "#0b0f14"},
		{Group: palAll, Role: palLight, Value: "#343a44"}, {Group: palAll, Role: palMidlight, Value: "#2c323b"},
		{Group: palAll, Role: palMid, Value: "#22272e"}, {Group: palAll, Role: palDarkRole, Value: "#101216"}, {Group: palAll, Role: palShadow, Value: "#000000"},
		{Group: palDisabled, Role: palWindowText, Value: "#6b727c"}, {Group: palDisabled, Role: palText, Value: "#6b727c"},
		{Group: palDisabled, Role: palButtonText, Value: "#6b727c"}, {Group: palDisabled, Role: palHighlight, Value: "#3a4048"},
	}
}

// aeroColors es la paleta del diseño Dark Aero: grises más claros y acento verde agua (Main.qml repite los mismos).
func aeroColors() []qml.Color {
	return []qml.Color{
		{Group: palAll, Role: palWindow, Value: "#1b1d21"}, {Group: palAll, Role: palWindowText, Value: "#f0f2f4"},
		{Group: palAll, Role: palBase, Value: "#121316"}, {Group: palAll, Role: palAlternateBase, Value: "#26292f"},
		{Group: palAll, Role: palToolTipBase, Value: "#3b4048"}, {Group: palAll, Role: palToolTipText, Value: "#f0f2f4"},
		{Group: palAll, Role: palPlaceholderText, Value: "#a5adb6"}, {Group: palAll, Role: palText, Value: "#f0f2f4"},
		{Group: palAll, Role: palButton, Value: "#3b4048"}, {Group: palAll, Role: palButtonText, Value: "#f0f2f4"},
		{Group: palAll, Role: palBrightText, Value: "#ff8a80"}, {Group: palAll, Role: palLink, Value: "#7ed8c1"},
		{Group: palAll, Role: palHighlight, Value: "#7ed8c1"}, {Group: palAll, Role: palHighlightedText, Value: "#0b211d"},
		{Group: palAll, Role: palLight, Value: "#343a44"}, {Group: palAll, Role: palMidlight, Value: "#2c323b"},
		{Group: palAll, Role: palMid, Value: "#22272e"}, {Group: palAll, Role: palDarkRole, Value: "#101216"}, {Group: palAll, Role: palShadow, Value: "#000000"},
		{Group: palDisabled, Role: palWindowText, Value: "#89929c"}, {Group: palDisabled, Role: palText, Value: "#89929c"},
		{Group: palDisabled, Role: palButtonText, Value: "#89929c"}, {Group: palDisabled, Role: palHighlight, Value: "#3a4048"},
	}
}

// ── Workshop ────────────────────────────────────────────────────────────────

// workshopPage conecta internal/workshop con su página («Workshop» o «Yandere» en QML, app/qml/Taller.qml).
type workshopPage struct {
	*qml.Object
	rows *qml.Model
}

func (p workshopPage) Clear()                       { p.rows.Reset(nil) }
func (p workshopPage) Append(rows []map[string]any) { p.rows.Append(rows) }

// connectWorkshop conecta las dos páginas: Wallhaven («Workshop» en QML) y yande.re («Yandere»).
func connectWorkshop() bool {
	return connectShop("Workshop", workshop.New) && connectShop("Yandere", workshop.NewYandere)
}

func connectShop(name string, create func(workshop.UI, func(func())) *workshop.Workshop) bool {
	o := qml.NewObject("Taller.qml")
	if o == nil {
		return false
	}
	w := create(workshopPage{o, o.Model("model", "wp")}, qml.Post)
	o.Do("setFolder", func(a qml.Args) { w.SetFolder(a.Str(0)) })
	o.Do("setLibraryPaths", func(a qml.Args) { w.SetLibraryPaths(a.Strs(0)) })
	o.Do("search", func(a qml.Args) { w.Search(a.Str(0), a.Str(1), a.Str(2), a.Str(3)) })
	o.Do("loadMore", func(qml.Args) { w.LoadMore() })
	o.Do("fetchTags", func(a qml.Args) { w.FetchTags(a.Str(0)) })
	o.Do("download", func(a qml.Args) {
		wp := a.At(0)
		file := wp.Get("file").StrOr("") // el original (yande.re); en Wallhaven, el mismo que se ve
		if file == "" {
			file = wp.Get("full").StrOr("")
		}
		w.Download(wp.Get("id").StrOr(""), file, a.Bool(1))
	})
	o.Handle("fileFor", func(a qml.Args) any { return w.FileFor(a.Str(0)) })
	o.Expose(name)
	return true
}
