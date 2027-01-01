// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package update busca versiones nuevas del AppImage en las publicaciones de GitHub y las descarga.
//
//   - Solo lee la lista pública de publicaciones (api.github.com, sin cuenta): no envía nada del usuario.
//   - Cada publicación trae «WLSelector-<versión>-x86_64.AppImage» y su «.sha256». La descarga se comprueba con esa
//     suma antes de ponerla en su sitio; si no coincide, no se toca nada.
//   - Se descarga a un archivo oculto junto al de destino y al final se renombra encima: el AppImage que está en marcha
//     sigue funcionando con el suyo hasta que se cierra.
//   - Solo desde github.com y los servidores de descargas de GitHub (también tras las redirecciones).
package update

import (
	"bufio"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/LostXXI/wlselector/internal/jsonv"
)

// Repo es el repositorio de las publicaciones.
const Repo = "LostXXI/wlselector"

// api se cambia en las pruebas.
var api = "https://api.github.com"

// Release es una versión publicada con su AppImage.
type Release struct {
	Version    string // 0.3.7
	Prerelease bool
	Notes      string // las notas, en Markdown
	Page       string // la página de la publicación en GitHub
	AppImage   string // dirección del AppImage
	Sum        string // dirección de su .sha256
	Size       int64
}

// Newer dice si la versión a es más nueva que b («0.3.10» > «0.3.9»). Lo que no es un número cuenta como 0.
func Newer(a, b string) bool {
	pa, pb := parts(a), parts(b)
	for i := 0; i < 3; i++ {
		if pa[i] != pb[i] {
			return pa[i] > pb[i]
		}
	}
	return false
}

func parts(v string) [3]int {
	var out [3]int
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 { // 0.3.6+5edc2e3.modificado, 0.3.6-5edc2e3 → 0.3.6
		v = v[:i]
	}
	for i, p := range strings.SplitN(v, ".", 3) {
		out[i], _ = strconv.Atoi(p)
	}
	return out
}

// Latest es la versión más nueva que current, o nil si no la hay. Con prerelease, cuentan también las de prueba.
func Latest(current string, prerelease bool) (*Release, error) {
	data, err := get(api+"/repos/"+Repo+"/releases?per_page=30", 2<<20)
	if err != nil {
		return nil, err
	}
	list, ok := jsonv.Parse(data)
	if !ok {
		return nil, errors.New("GitHub respondió algo que no se entiende")
	}
	var best *Release
	for _, r := range list.List() {
		if r.Get("draft").BoolOr(false) || r.Get("prerelease").BoolOr(false) && !prerelease {
			continue
		}
		version := strings.TrimPrefix(r.Get("tag_name").StrOr(""), "v")
		if !Newer(version, current) || best != nil && !Newer(version, best.Version) {
			continue
		}
		rel := &Release{Version: version, Prerelease: r.Get("prerelease").BoolOr(false), Notes: r.Get("body").StrOr(""),
			Page: r.Get("html_url").StrOr("")}
		name := "WLSelector-" + version + "-x86_64.AppImage"
		for _, a := range r.Get("assets").List() {
			switch a.Get("name").StrOr("") {
			case name:
				rel.AppImage, rel.Size = a.Get("browser_download_url").StrOr(""), int64(a.Get("size").NumOr(0))
			case name + ".sha256":
				rel.Sum = a.Get("browser_download_url").StrOr("")
			}
		}
		if rel.AppImage != "" && rel.Sum != "" { // sin su suma no se ofrece
			best = rel
		}
	}
	return best, nil
}

// Download descarga el AppImage de r, lo comprueba con su suma y lo deja en dest (con permiso de ejecución).
func Download(r *Release, dest string, progress func(pct int)) error {
	sumText, err := get(r.Sum, 4096)
	if err != nil {
		return err
	}
	want, _, _ := strings.Cut(strings.TrimSpace(string(sumText)), " ")
	if len(want) != 64 {
		return errors.New("la suma de comprobación de GitHub no es válida")
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0o755); err != nil {
		return err
	}
	part := filepath.Join(filepath.Dir(dest), "."+filepath.Base(dest)+".nueva")
	defer os.Remove(part) // si llegó a su sitio, ya no existe
	f, err := os.OpenFile(part, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return fmt.Errorf("no se puede escribir en %s", filepath.Dir(dest))
	}
	h := sha256.New()
	err = fetch(r.AppImage, io.MultiWriter(f, h), r.Size, progress)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if !strings.EqualFold(hex.EncodeToString(h.Sum(nil)), want) {
		return errors.New("el archivo descargado no coincide con su suma de comprobación: no se ha cambiado nada")
	}
	if err := os.Chmod(part, 0o755); err != nil {
		return err
	}
	return os.Rename(part, dest)
}

// ── Red ─────────────────────────────────────────────────────────────────────

// allowed: solo GitHub. Las descargas de las publicaciones redirigen a *.githubusercontent.com.
var allowed = func(u *url.URL) bool {
	h := u.Hostname()
	return u.Scheme == "https" && (h == "api.github.com" || h == "github.com" || strings.HasSuffix(h, ".githubusercontent.com"))
}

var client = &http.Client{CheckRedirect: func(req *http.Request, via []*http.Request) error {
	if len(via) >= 5 || !allowed(req.URL) {
		return errors.New("GitHub redirigió a un sitio que no es suyo")
	}
	return nil
}}

const idle = 30 * time.Second

// open hace la petición; se corta si pasan 30 s sin recibir nada.
func open(address string) (*http.Response, func(), *time.Timer, error) {
	u, err := url.Parse(address)
	if err != nil || !allowed(u) {
		return nil, nil, nil, errors.New("dirección de descarga no válida")
	}
	ctx, cancel := context.WithCancel(context.Background())
	timer := time.AfterFunc(idle, cancel)
	req, _ := http.NewRequestWithContext(ctx, "GET", address, nil)
	req.Header.Set("User-Agent", "WLSelector")
	req.Header.Set("Accept", "application/vnd.github+json")
	res, err := client.Do(req)
	if err == nil && res.StatusCode != http.StatusOK {
		res.Body.Close()
		err = statusError(res.StatusCode)
	}
	if err != nil {
		timer.Stop()
		cancel()
		return nil, nil, nil, netError(err)
	}
	return res, func() { timer.Stop(); res.Body.Close(); cancel() }, timer, nil
}

func get(address string, limit int64) ([]byte, error) {
	res, done, timer, err := open(address)
	if err != nil {
		return nil, err
	}
	defer done()
	data, err := io.ReadAll(io.LimitReader(res.Body, limit))
	timer.Stop()
	return data, netError(err)
}

func fetch(address string, w io.Writer, size int64, progress func(int)) error {
	res, done, timer, err := open(address)
	if err != nil {
		return err
	}
	defer done()
	if res.ContentLength > 0 {
		size = res.ContentLength
	}
	r := bufio.NewReaderSize(res.Body, 256<<10)
	buf := make([]byte, 256<<10)
	var got int64
	last := -1
	for {
		n, rerr := r.Read(buf)
		if n > 0 {
			timer.Reset(idle)
			if _, err := w.Write(buf[:n]); err != nil {
				return err
			}
			got += int64(n)
			if pct := int(got * 100 / max(size, 1)); size > 0 && pct != last && progress != nil {
				last = min(pct, 100)
				progress(last)
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return netError(rerr)
		}
	}
	if got == 0 || size > 0 && got != size {
		return errors.New("la descarga quedó a medias")
	}
	return nil
}

type statusError int

func (e statusError) Error() string {
	switch {
	case e == 403 || e == 429:
		return "GitHub pide esperar un rato (demasiadas consultas desde tu red). Prueba más tarde."
	case e == 404:
		return "no encontré las publicaciones de WLSelector en GitHub"
	case e >= 500:
		return fmt.Sprintf("GitHub no responde ahora mismo (error %d). Prueba más tarde.", int(e))
	}
	return fmt.Sprintf("GitHub respondió con el error %d", int(e))
}

func netError(err error) error {
	if err == nil {
		return nil
	}
	var s statusError
	if errors.As(err, &s) {
		return err
	}
	if errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
		return errors.New("GitHub tardó demasiado en responder")
	}
	if strings.Contains(err.Error(), "no es suyo") {
		return errors.New("GitHub redirigió a un sitio que no es suyo: no se descarga")
	}
	return errors.New("sin conexión con GitHub. Revisa tu internet")
}
