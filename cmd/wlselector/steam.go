// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/LostXXI/wlselector/internal/guard"
	"github.com/LostXXI/wlselector/internal/scene"
	"github.com/LostXXI/wlselector/internal/steam"
)

// Fondos del Workshop de Wallpaper Engine (ver internal/steam). Se descargan con «Descargar con enlace», igual que los
// de YouTube: link-info reconoce los enlaces del Workshop y link-download --format steam los baja con SteamCMD.

// steamCommand: `wlselector steam [status|install|login [CUENTA]|logout|adult on|off] [--json]`.
func steamCommand(o options) error {
	what := "status"
	if a := o.args(); len(a) > 0 {
		what = a[0]
	}
	switch what {
	case "status":
		source, engineDir := steam.EngineSource()
		// Carpetas de fondos que ya están en el equipo: los proyectos del editor de Wallpaper Engine y el Workshop del
		// cliente de Steam (la ventana ofrece añadirlas a la biblioteca).
		found := []map[string]string{}
		for _, d := range steam.EngineProjects() {
			found = append(found, map[string]string{"path": d, "kind": "projects"})
		}
		for _, d := range steam.SystemWorkshops() {
			found = append(found, map[string]string{"path": d, "kind": "workshop"})
		}
		st := map[string]any{"installed": steam.Installed(), "account": steam.Account(), "loggedIn": steam.LoggedIn(),
			"adult": steam.AdultAllowed(), "has32bit": steam.Has32Bit(), "dir": steam.Dir(),
			"engine": steam.EngineAssets() != "", "engineFull": steam.FullEngine(), "engineMB": steam.EngineBytes() >> 20,
			"engineSource": source, "engineDir": engineDir, "engineCustom": steam.CustomEngine(), "engineFolders": found,
			"apiKey": steam.MaskedAPIKey()}
		if o.has("--json") {
			printJSON(st)
			return nil
		}
		switch {
		case !steam.Installed():
			fmt.Println("SteamCMD no está descargado (se descarga al iniciar sesión).")
		case steam.LoggedIn():
			fmt.Printf("Sesión iniciada en Steam como «%s».\n", steam.Account())
		default:
			fmt.Println("Sin sesión de Steam: `wlselector steam login TU_CUENTA`.")
		}
		switch {
		case source == "custom":
			fmt.Printf("Wallpaper Engine: el de la carpeta elegida (%s).\n", engineDir)
		case source == "steam":
			fmt.Printf("Wallpaper Engine: el de tu Steam (%s).\n", engineDir)
		case steam.FullEngine():
			fmt.Printf("Wallpaper Engine: instalado entero (%d MB); `wlselector steam engine trim` deja solo lo que usan las escenas.\n", steam.EngineBytes()>>20)
		case steam.EngineAssets() != "":
			fmt.Printf("Wallpaper Engine: listo para las escenas (%d MB).\n", steam.EngineBytes()>>20)
		default:
			fmt.Println("Wallpaper Engine: sin instalar (`wlselector steam engine install`, con la sesión iniciada).")
		}
		fmt.Printf("Contenido para adultos: %s\n", map[bool]string{true: "permitido", false: "bloqueado"}[steam.AdultAllowed()])
		if k := steam.MaskedAPIKey(); k != "" {
			fmt.Printf("Clave de la API de Steam: %s (se busca en la API oficial del Workshop)\n", k)
		}
		return nil
	case "key":
		return apiKeyCommand(o)
	case "install":
		return steam.Install(func(s string) { fmt.Println(s) })
	case "login":
		return steamLoginTerminal(o)
	case "logout":
		return say("Sesión de Steam cerrada", steam.Logout())
	case "adult":
		a := o.args()
		if len(a) < 2 || (a[1] != "on" && a[1] != "off") {
			return errors.New("uso: wlselector steam adult on|off")
		}
		return say(map[bool]string{true: "Contenido para adultos permitido", false: "Contenido para adultos bloqueado"}[a[1] == "on"],
			steam.SetAdult(a[1] == "on"))
	case "remove":
		return say("SteamCMD borrado (con la sesión)", steam.Remove())
	case "engine":
		return engineCommand(o)
	case "search":
		page, err := o.integer("--page", 1)
		if err != nil {
			return err
		}
		q := steam.Query{Text: strings.Join(o.args()[1:], " "), Sort: o.or("--sort", "trend"), Type: o.or("--type", "video"),
			Resolution: o.or("--resolution", ""), Page: page}
		if g := o.or("--genre", ""); g != "" {
			q.Genres = strings.Split(g, ",")
		}
		r, err := steam.Browse(q)
		if err != nil {
			return err
		}
		if o.has("--json") {
			printJSON(r)
			return nil
		}
		fmt.Printf("Página %d de %d (%d fondos)\n", r.Page, r.Pages, r.Total)
		for _, it := range r.Items {
			fmt.Printf("  %-11s %-50.50s  %dx%d  %d MB\n", it.ID, it.Title, it.Width, it.Height, it.Size>>20)
		}
		return nil
	case "subscribed":
		items, err := steam.Subscribed()
		if o.has("--json") {
			printJSON(items)
			return err
		}
		for _, it := range items {
			fmt.Printf("  %-11s %-6s %-50.50s  %d MB\n", it.ID, it.Type, it.Title, it.Size>>20)
		}
		return err
	}
	return fmt.Errorf("uso: wlselector steam [status|login [CUENTA]|logout|adult on|off|search [TEXTO]|subscribed|key [set|remove]|remove|engine install|trim|remove] (no «%s»)", what)
}

// engineCommand instala Wallpaper Engine (solo lo que usan las escenas), recorta una instalación entera o lo borra.
func engineCommand(o options) error {
	a := o.args()
	what := ""
	if len(a) > 1 {
		what = a[1]
	}
	switch what {
	case "use":
		dir := ""
		switch {
		case len(a) >= 3:
			dir = a[2]
		case !o.has("--auto"):
			return errors.New("uso: wlselector steam engine use CARPETA (la de Wallpaper Engine o su carpeta assets) | --auto")
		}
		root, err := steam.SetCustomEngine(dir)
		if err != nil {
			return err
		}
		if root == "" {
			return say("Wallpaper Engine se vuelve a buscar solo", nil)
		}
		return say("Las escenas usan Wallpaper Engine de "+root, nil)
	case "install":
		last := ""
		err := steam.InstallEngine(context.Background(), func(st steam.EngineState) {
			line := engineLine(st)
			if line != last {
				last = line
				fmt.Println(line)
			}
		})
		return say(fmt.Sprintf("Wallpaper Engine listo para las escenas (%d MB)", steam.EngineBytes()>>20), err)
	case "trim":
		before := steam.EngineBytes()
		err := steam.Trim()
		return say(fmt.Sprintf("Quedó solo lo que usan las escenas: %d MB liberados", (before-steam.EngineBytes())>>20), err)
	case "remove":
		return say("Wallpaper Engine borrado: las escenas no se podrán dibujar hasta volver a instalarlo", steam.RemoveEngine())
	}
	return errors.New("uso: wlselector steam engine install|use CARPETA|trim|remove")
}

// engineLine es una línea de avance de la instalación de Wallpaper Engine.
func engineLine(st steam.EngineState) string {
	switch st.Phase {
	case "downloading":
		if st.Total > 0 {
			return fmt.Sprintf("Descargando Wallpaper Engine: %d %%  (%d de %d MB)", st.Pct, st.Done>>20, st.Total>>20)
		}
		return fmt.Sprintf("Descargando Wallpaper Engine: %d %%", st.Pct)
	case "verifying":
		return fmt.Sprintf("Comprobando los archivos: %d %%", st.Pct)
	case "trimming":
		return "Quedándose solo con lo que usan las escenas…"
	}
	return "Preparando la instalación…"
}

// steamLoginTerminal inicia sesión en la terminal: SteamCMD pregunta la contraseña y el código directamente.
func steamLoginTerminal(o options) error {
	if !steam.Installed() {
		if err := steam.Install(func(s string) { fmt.Println(s) }); err != nil {
			return err
		}
	}
	user := ""
	if a := o.args(); len(a) > 1 {
		user = a[1]
	}
	if user == "" {
		fmt.Print("Cuenta de Steam (el nombre con el que entras, no el apodo): ")
		fmt.Scanln(&user)
	}
	l, err := steam.StartLogin(user)
	if err != nil {
		return err
	}
	return loginLoop(l.Events, l.Answer, l.Cancel, readSecret, func() {
		fmt.Printf("Sesión iniciada como «%s». Ya puedes descargar fondos del Workshop.\n", steam.Account())
	})
}

// loginLoop atiende el inicio de sesión en la terminal: pregunta lo que pide SteamCMD (read) y se lo manda (answer).
func loginLoop(events <-chan steam.Event, answer func(string) error, cancel func(), read func(secret bool) (string, error),
	done func()) error {
	ask := map[steam.Step]string{steam.NeedPassword: "Contraseña (no se ve al escribir): ",
		steam.NeedEmailCode: "Código de Steam Guard que te llegó por correo: ", steam.NeedAppCode: "Código de la app de Steam del móvil: "}
	// Lo que se escribe se lee aparte: si mientras tanto el inicio de sesión termina (p. ej. se aprobó en el móvil), eso
	// manda, y no se queda esperando a que se escriba algo que ya no hace falta.
	type reply struct {
		text string
		err  error
	}
	var typed chan reply
	for {
		var ev steam.Event
		var open bool
		select {
		case ev, open = <-events:
		case r := <-typed:
			typed = nil
			if r.err != nil { // sin terminal (o Ctrl+D): no se puede seguir
				cancel()
				return r.err
			}
			answer(r.text) // si SteamCMD ya terminó, da igual: lo dice el evento siguiente
			continue
		}
		if !open {
			return errors.New("SteamCMD se cerró sin iniciar sesión")
		}
		if typed != nil && (ev.Step == steam.LoggedInOK || ev.Step == steam.LoginFailed) {
			stty("echo") // se había dejado de ver lo que se escribe (la contraseña)
			fmt.Println()
		}
		switch ev.Step {
		case steam.LoggedInOK:
			done()
			return nil
		case steam.LoginFailed:
			return ev.Err
		case steam.NeedPhoneOK:
			fmt.Println("Confirma el inicio de sesión en la app de Steam del móvil: te aparece un aviso de Steam Guard, pulsa «Aprobar». Esperando…")
		default:
			fmt.Print(ask[ev.Step])
			typed = make(chan reply, 1)
			go func(secret bool, out chan reply) {
				text, err := read(secret)
				out <- reply{text, err}
			}(ev.Step == steam.NeedPassword, typed)
		}
	}
}

// readSecret lee una línea; si secret, sin que se vea en la terminal.
func readSecret(secret bool) (string, error) {
	if secret {
		if stty("-echo") == nil {
			defer func() { stty("echo"); fmt.Println() }()
		}
	}
	var s string
	_, err := fmt.Scanln(&s)
	return strings.TrimSpace(s), err
}

// stty cambia el modo de la terminal (p. ej. «-echo»: no enseñar lo que se escribe).
func stty(arg string) error {
	tty, err := os.Open("/dev/tty")
	if err != nil {
		return err
	}
	defer tty.Close()
	c := exec.Command("stty", arg)
	c.Stdin = tty
	return c.Run()
}

// ── Descargar con enlace ────────────────────────────────────────────────────

// steamLinkInfo es lo que enseña la ventana de «Descargar con enlace» de un fondo del Workshop.
func steamLinkInfo(id string) (map[string]any, error) {
	it, err := steam.Details(id)
	if err != nil {
		return nil, err
	}
	thumbnail := it.Preview
	if it.Adult && !steam.AdultAllowed() {
		thumbnail = "" // la vista previa de un fondo para adultos tampoco se enseña si no se aceptó
	}
	local := steam.LocalDir(it.ID)
	formats, missing := steamFormats(&it, local)
	return map[string]any{
		"title": it.Title, "thumbnail": thumbnail, "webpage_url": "https://steamcommunity.com/sharedfiles/filedetails/?id=" + it.ID,
		"preview": "", "preview_codec": "", "image": false, "formats": roundFps(formats),
		"steam": map[string]any{"id": it.ID, "type": it.Type, "rating": it.Rating, "compatible": it.Compatible,
			"reason": it.Reason, "adult": it.Adult, "installed": steam.Installed(), "loggedIn": steam.LoggedIn(),
			"local":   local != "",
			"account": steam.Account(),
			// escenas: si falta Wallpaper Engine (sus shaders) y qué piezas no se verán (solo si ya está en el equipo)
			"needsEngine": it.Type == "scene" && steam.EngineAssets() == "", "missing": missing},
	}, nil
}

// steamFormats son los formatos en que se puede guardar un fondo del Workshop (ninguno si no es compatible) y, si es una
// escena que ya está en el equipo, las piezas que no se verán. local: su carpeta descargada, o "".
func steamFormats(it *steam.Item, local string) (formats []format, missing []string) {
	missing = []string{}
	if !it.Compatible {
		return []format{}, missing
	}
	size := it.Size
	f := format{ID: "steam", Width: it.Width, Height: it.Height, Ext: "mp4", Codec: "Steam Workshop", Size: &size}
	if it.Type != "scene" {
		return addConversions([]format{f}), missing
	}
	// La escena se guarda tal cual y se dibuja al ponerla, a la resolución que se elija; sin la etiqueta de resolución,
	// 1080p.
	if f.Height <= 0 || f.Width <= 0 {
		f.Width, f.Height = 1920, 1080
	}
	f.Codec, f.Ext, f.Scene = "Escena", "", true
	if local == "" {
		return []format{f}, missing
	}
	if sc, err := scene.Load(local, steam.EngineAssets()); err == nil {
		missing = append(missing, sc.Missing...)
		sc.Close()
	}
	return []format{f}, missing
}

// withSteam baja el fondo con SteamCMD y deja su vídeo en tmpDir; si es una escena, la dibuja y graba en un vídeo en
// bucle. Lo que SteamCMD bajó para esto se borra después (queda solo el vídeo, en la carpeta de fondos); una suscripción que ya
// estaba en el equipo no se toca: se copia su vídeo.
func (d *download) withSteam(bar progress) (string, error) {
	id, ok := steam.IDFromURL(d.url)
	if !ok {
		return "", errors.New("no es un enlace del Workshop de Steam")
	}
	// Una suscripción que SteamCMD ya bajó se usa tal cual (también sin conexión); si no, se descarga.
	local := steam.LocalDir(id)
	it, err := steam.Details(id) // también aquí: la clasificación y el tipo se comprueban siempre, no solo en la ventana
	switch {
	case err != nil && local == "":
		return "", err
	case err == nil && !it.Compatible:
		return "", errors.New(it.Reason)
	case it.Type == "scene" && steam.EngineAssets() == "":
		return "", errNeedEngine
	}
	dir := local
	renderBar, baseBar := wholeBar, progress{90, 0}
	if it.Preset { // un preset pesa poco: casi todo es bajar su fondo base
		baseBar = progress{15, 75}
	}
	if dir == "" {
		dlBar := bar
		if it.Type == "scene" { // después se comprueba qué piezas no se dibujan
			dlBar, renderBar = progress{0, 90}, progress{90, 10}
			if it.Preset {
				dlBar = progress{0, 15}
			}
		}
		dlBar.report(0)
		if dir, err = steam.Download(id, it.Size, dlBar.report); err != nil {
			return "", err
		}
		defer os.RemoveAll(dir)
	}
	p, err := steam.ReadProject(dir)
	if err != nil {
		return "", err
	}
	if found := guard.Programs(dir); len(found) > 0 { // un .exe escondido en una escena o junto al vídeo: no se guarda
		return "", errors.New("el fondo " + guard.Describe(found))
	}
	if (p.Rating == "Questionable" || p.Rating == "Mature") && !steam.AdultAllowed() { // sin conexión, lo dice project.json
		return "", errors.New("contenido para adultos (" + p.Rating + "): actívalo en Ajustes → Steam y Wallpaper Engine para usarlo")
	}
	if p.Dependency != "" {
		return d.presetScene(dir, id, baseBar, renderBar)
	}
	if p.Type == "scene" {
		return d.keepScene(dir, local != "", renderBar)
	}
	if p.Type != "" && p.Type != "video" {
		return "", fmt.Errorf("el fondo descargado es de tipo «%s», no un vídeo ni una escena", p.Type)
	}
	video, err := steam.VideoFile(dir, p)
	if err != nil {
		return "", err
	}
	dest := filepath.Join(d.tmpDir, "descarga"+strings.ToLower(filepath.Ext(video)))
	if local != "" {
		err = copyFile(video, dest)
	} else {
		err = move(video, dest)
	}
	if err != nil {
		return "", err
	}
	os.Chmod(dest, 0o644) // Steam los deja como ejecutables
	return dest, nil
}

// presetScene usa un preset: baja (o toma del equipo) el fondo del que depende, con las mismas comprobaciones que
// cualquier fondo, y deja en tmpDir una escena con los dos juntos (ver steam.PresetProject).
func (d *download) presetScene(presetDir, presetID string, baseBar, renderBar progress) (string, error) {
	p, err := steam.ReadProject(presetDir)
	if err != nil {
		return "", err
	}
	baseID := p.Dependency
	baseDir := steam.LocalDir(baseID)
	bi, err := steam.Details(baseID)
	switch {
	case err != nil && baseDir == "":
		return "", fmt.Errorf("no se pudo consultar el fondo del que depende este preset: %w", err)
	case err == nil && (!bi.Compatible || bi.Type != "scene"):
		why := bi.Reason
		if why == "" {
			why = "no es una escena"
		}
		return "", fmt.Errorf("este preset es para «%s», que no se puede usar: %s", bi.Title, why)
	}
	if baseDir == "" {
		baseBar.report(0)
		if baseDir, err = steam.Download(baseID, bi.Size, baseBar.report); err != nil {
			return "", fmt.Errorf("no se pudo bajar el fondo del que depende este preset: %w", err)
		}
		defer os.RemoveAll(baseDir)
	}
	bp, err := steam.ReadProject(baseDir)
	if err != nil {
		return "", err
	}
	if found := guard.Programs(baseDir); len(found) > 0 {
		return "", errors.New("el fondo base del preset " + guard.Describe(found))
	}
	if (bp.Rating == "Questionable" || bp.Rating == "Mature") && !steam.AdultAllowed() {
		return "", errors.New("el fondo base del preset es contenido para adultos (" + bp.Rating + "): actívalo en Ajustes → Steam y Wallpaper Engine para usarlo")
	}
	if bp.Type != "scene" {
		return "", errors.New("este preset es para un fondo que no es una escena: WLSelector solo usa los de escenas")
	}
	merged := filepath.Join(d.tmpDir, "preset")
	if err := copyDir(baseDir, merged); err != nil {
		return "", err
	}
	// Los archivos del preset (sus imágenes en «files/», su vista previa) encima de los del base.
	ents, err := os.ReadDir(presetDir)
	if err != nil {
		return "", err
	}
	for _, e := range ents {
		if e.Name() == "project.json" {
			continue
		}
		from, to := filepath.Join(presetDir, e.Name()), filepath.Join(merged, e.Name())
		if e.IsDir() {
			err = copyDir(from, to)
		} else if e.Type().IsRegular() {
			err = copyFile(from, to)
		}
		if err != nil {
			return "", err
		}
	}
	baseJSON, err := os.ReadFile(filepath.Join(baseDir, "project.json"))
	if err != nil {
		return "", err
	}
	presetJSON, err := os.ReadFile(filepath.Join(presetDir, "project.json"))
	if err != nil {
		return "", err
	}
	project, err := steam.PresetProject(baseJSON, presetJSON, presetID)
	if err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(merged, "project.json"), project, 0o644); err != nil {
		return "", err
	}
	return d.keepScene(merged, false, renderBar)
}

var errNeedEngine = errors.New("para convertir escenas hace falta Wallpaper Engine instalado con SteamCMD (sus shaders; " +
	"unos 770 MB). WLSelector no lo abre: solo usa sus archivos")

// keepScene deja la escena (su carpeta entera) en tmpDir para guardarla en la carpeta de fondos: se dibuja al ponerla, con las
// opciones que elija el usuario. Una suscripción se copia (no se toca); lo que bajó SteamCMD para esto, se mueve.
func (d *download) keepScene(dir string, subscribed bool, bar progress) (string, error) {
	dest := filepath.Join(d.tmpDir, "escena")
	bar.report(0)
	if subscribed || os.Rename(dir, dest) != nil {
		if err := copyDir(dir, dest); err != nil {
			return "", err
		}
	} else { // movida tal cual: Steam deja los archivos como ejecutables
		filepath.WalkDir(dest, func(p string, e fs.DirEntry, err error) error {
			if err == nil && e.Type().IsRegular() {
				os.Chmod(p, 0o644)
			}
			return nil
		})
	}
	if sc, err := scene.Load(dest, steam.EngineAssets()); err == nil {
		d.missing = append([]string{}, sc.Missing...)
		sc.Close()
	}
	bar.report(100)
	return dest, nil
}

// copyDir copia una carpeta con sus subcarpetas (sin enlaces simbólicos; los archivos, sin permiso de ejecución: Steam
// los deja así).
func copyDir(from, to string) error {
	return filepath.WalkDir(from, func(p string, e fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dst := filepath.Join(to, rel)
		switch {
		case e.IsDir():
			return os.MkdirAll(dst, 0o755)
		case e.Type().IsRegular():
			if err := copyFile(p, dst); err != nil {
				return err
			}
			return os.Chmod(dst, 0o644)
		}
		return nil
	})
}

// copyFile copia un archivo (sin tocar el original).
func copyFile(from, to string) error {
	in, err := os.Open(from)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(to)
	if err != nil {
		return err
	}
	_, err = io.Copy(out, in)
	if err = errors.Join(err, out.Close()); err != nil {
		os.Remove(to)
	}
	return err
}

// apiKeyCommand: `wlselector steam key [set|remove]`. La clave se lee de la entrada, no de la orden: los argumentos de
// un programa los puede leer cualquiera en /proc.
func apiKeyCommand(o options) error {
	a := o.args()
	switch {
	case len(a) < 2:
		if k := steam.MaskedAPIKey(); k != "" {
			fmt.Printf("Clave de la API de Steam: %s\n", k)
		} else {
			fmt.Println("Sin clave de la API de Steam: se busca en la página pública del Workshop.")
		}
		return nil
	case a[1] == "remove":
		return say("Clave de la API de Steam quitada: se busca en la página pública del Workshop", steam.RemoveAPIKey())
	case a[1] == "set":
		if len(a) > 2 {
			return errors.New("no escribas la clave en la orden: `wlselector steam key set` y pégala cuando la pida")
		}
		fmt.Fprint(os.Stderr, "Pega tu clave de la API de Steam y pulsa Intro: ")
		line, err := bufio.NewReader(os.Stdin).ReadString('\n')
		if err != nil && line == "" {
			return errors.New("no llegó ninguna clave")
		}
		return say("Clave guardada: se busca en la API oficial del Workshop", steam.SetAPIKey(line))
	}
	return errors.New("uso: wlselector steam key [set|remove]")
}
