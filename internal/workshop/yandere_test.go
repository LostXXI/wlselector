// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package workshop

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// yandereServer imita post.xml y tag.json de yande.re y guarda las búsquedas que le llegan.
type yandereServer struct {
	sync.Mutex
	searches []string
}

func (s *yandereServer) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	switch r.URL.Path {
	case "/tag.json":
		switch q.Get("name") {
		case "miku":
			fmt.Fprint(w, `[{"name":"hatsune_miku","count":12000},{"name":"nakano_miku","count":1500}]`)
		case "scenery":
			fmt.Fprint(w, `[{"name":"scenery_porn","count":5},{"name":"scenery","count":9000}]`)
		case "sky":
			fmt.Fprint(w, `[{"name":"skyfish","count":400},{"name":"blue_sky","count":30}]`)
		case "landscape":
			fmt.Fprint(w, `[{"name":"winter_landscape","count":3}]`)
		default:
			fmt.Fprint(w, `[]`)
		}
	case "/post.xml":
		s.Lock()
		s.searches = append(s.searches, q.Get("tags"))
		s.Unlock()
		fmt.Fprintf(w, `<?xml version="1.0" encoding="UTF-8"?><posts count="50" offset="0">
<post id="1%[1]s" tags="hatsune_miku vocaloid" author="ana" score="7" file_size="900" file_ext="png" file_url="https://files.yande.re/image/a/x.png" preview_url="p" sample_url="s" width="3840" height="2160" rating="s" status="active"/>
<post id="2%[1]s" tags="miku" rating="q" file_ext="jpg" status="active"/>
<post id="3%[1]s" tags="miku pantsu" rating="s" file_ext="jpg" status="active"/>
<post id="4%[1]s" tags="miku" rating="s" file_ext="gif" status="active"/>
<post id="../5" tags="miku" rating="s" file_ext="jpg" status="active"/>
<post id="6%[1]s" tags="miku" rating="s" file_ext="jpg" status="deleted"/>
</posts>`, q.Get("page"))
	default:
		w.Header().Set("Content-Length", "1000")
		w.Write(make([]byte, 1000))
	}
}

func setupYandere(t *testing.T) (*Workshop, *page, *yandereServer) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	s := &yandereServer{}
	ts := httptest.NewServer(s)
	t.Cleanup(ts.Close)
	p := &page{props: map[string]any{}, loop: make(chan func(), 100)}
	w := NewYandere(p, func(f func()) { p.loop <- f })
	w.api, w.retry = ts.URL, time.Millisecond
	t.Cleanup(w.fetching.Wait)
	return w, p, s
}

func TestYandereOnlySafe(t *testing.T) {
	w, p, s := setupYandere(t)
	w.Search(" Miku , sky", "toplist", "111", "1920x1080") // sky → blue_sky
	p.until(t, "página 1", func() bool { return p.ids() == "11" })
	if p.props["total"] != 50 || p.props["searched"] != true {
		t.Fatal(p.props)
	}
	wp := p.rows[0]["wp"].(map[string]any)
	if wp["file"] != "https://files.yande.re/image/a/x.png" || wp["full"] != "s" || wp["uploader"] != "ana" ||
		fmt.Sprint(wp["tags"]) != "[hatsune_miku vocaloid]" || wp["resolution"] != "3840x2160" {
		t.Fatal(wp)
	}
	s.Lock()
	tags := strings.Fields(s.searches[0])
	s.Unlock()
	has := func(x string) bool {
		for _, t := range tags {
			if t == x {
				return true
			}
		}
		return false
	}
	for _, want := range []string{"hatsune_miku", "blue_sky", "rating:s", "order:score", "width:1920..", "height:1080..", "-pantsu", "-loli"} {
		if !has(want) {
			t.Errorf("falta %q en %v", want, tags)
		}
	}
	// 50 resultados de 24 en 24: tres páginas.
	p.until(t, "página 2 por adelantado", func() bool { return w.ahead[2] != nil && w.ahead[2].done })
	w.LoadMore()
	if p.ids() != "11 12" || w.lastPage != 3 {
		t.Fatal(p.ids(), w.lastPage)
	}
}

func TestYandereNames(t *testing.T) {
	w, p, s := setupYandere(t)
	for text, want := range map[string]string{
		"miku":          "hatsune_miku", // la más usada que lo contiene
		"scenery":       "scenery",      // el nombre exacto, aunque no sea el primero
		"Miku, Scenery": "hatsune_miku scenery",
		"miku sky":      "hatsune_miku blue_sky", // no existe «miku_sky»: cada palabra
		"landscape":     "",                      // solo una suelta, con 3
		"sky":           "blue_sky",              // skyfish no: «sky» no es una palabra suya
		"rating:e":      "",                      // las metaetiquetas las pone WLSelector
		"nada":          "",
	} {
		got, err := yandereResolve(w.api, text)
		if err != nil || got != want {
			t.Errorf("%q → %q (%v), quería %q", text, got, err, want)
		}
	}
	w.Search("nada", "popular", "111", "")
	p.until(t, "sin resultados", func() bool { return p.props["searched"] == true && p.props["loading"] == false })
	s.Lock()
	n := len(s.searches)
	s.Unlock()
	if len(p.rows) != 0 || n != 0 {
		t.Fatal(p.rows, n)
	}
}

func TestYandereDownloads(t *testing.T) {
	w, p, _ := setupYandere(t)
	for address, ok := range map[string]bool{
		"https://files.yande.re/image/a/x.png": true,
		"https://yande.re/x.png":               true,
		"https://malyande.re/x.png":            false,
		"http://files.yande.re/x.png":          false,
		"https://w.wallhaven.cc/x.png":         false,
	} {
		if u, _ := url.Parse(address); yandereHost(u) != ok {
			t.Errorf("%s: %v", address, !ok)
		}
	}
	old := yandereHost
	defer func() { yandereHost = old }()
	yandereHost = func(*url.URL) bool { return true }
	dir := t.TempDir()
	w.SetFolder(dir)
	w.Download("1270914", w.api+"/image/x.png", false)
	p.until(t, "la descarga", func() bool { return len(p.emits) == 1 })
	dest := filepath.Join(dir, "yandere-1270914.png")
	if _, err := os.Stat(dest); err != nil || !strings.HasPrefix(p.emits[0], "downloadFinished") {
		t.Fatal(err, p.emits)
	}
	// Los de Wallhaven no cuentan como descargados de yande.re, ni al revés.
	w.SetLibraryPaths([]string{dest, filepath.Join(dir, "wallhaven-1270914.jpg")})
	if w.FileFor("1270914") != dest {
		t.Fatal(w.FileFor("1270914"))
	}
	wh := New(p, func(f func()) { p.loop <- f })
	wh.SetLibraryPaths([]string{dest})
	if wh.FileFor("1270914") != "" {
		t.Fatal("Wallhaven toma un fondo de yande.re")
	}
}
