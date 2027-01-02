// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

const testKey = "0123456789ABCDEF0123456789ABCDEF"

// Respuesta de IPublishedFileService/QueryFiles recortada: un vídeo, uno de otra aplicación y un ajuste.
const queryJSON = `{"response":{"total":95,"publishedfiledetails":[
{"result":1,"publishedfileid":"11","consumer_appid":431960,"title":" Lluvia ","preview_url":"https://images.steamusercontent.com/ugc/11/",
 "file_size":"2048","banned":false,"lifetime_subscriptions":77,"tags":[{"tag":"Video"},{"tag":"Nature"},{"tag":"1920 x 1080"},{"tag":"Everyone"}],
 "vote_data":{"score":0.81,"votes_up":40,"votes_down":9}},
{"result":1,"publishedfileid":"12","consumer_appid":730,"title":"CS","file_size":"1","tags":[{"tag":"Video"},{"tag":"Everyone"}]},
{"result":1,"publishedfileid":"13","consumer_appid":431960,"title":"Ajuste","file_size":"1","tags":[{"tag":"Preset"},{"tag":"Everyone"}]}]}}`

// fakeSteam hace de API y de página del Workshop. status: lo que responde la API.
func fakeSteam(t *testing.T, status *int) (asked *[]string) {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", home+"/.config")
	t.Setenv("XDG_DATA_HOME", home+"/.local/share")
	t.Setenv("XDG_CACHE_HOME", home+"/.cache")
	t.Setenv("WLSELECTOR_PORTABLE", "")
	var seen []string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.URL.Path+"?"+r.URL.RawQuery)
		if strings.HasPrefix(r.URL.Path, "/api") {
			if r.URL.Query().Get("key") != testKey {
				w.WriteHeader(http.StatusForbidden)
				return
			}
			w.WriteHeader(*status)
			w.Write([]byte(queryJSON))
			return
		}
		w.Write(browsePage(browseResults))
	}))
	t.Cleanup(srv.Close)
	oldQ, oldB := queryURL, browseBase
	queryURL, browseBase = srv.URL+"/api/", srv.URL+"/browse/"
	t.Cleanup(func() { queryURL, browseBase = oldQ, oldB })
	return &seen
}

// Sin clave se busca en la página; una clave mal escrita o que Steam no acepta no se guarda; una buena sí, solo para
// el usuario, y desde entonces se busca con la API (lo que pide y lo que enseña).
func TestAPIKey(t *testing.T) {
	status := http.StatusOK
	asked := fakeSteam(t, &status)

	r, err := Browse(Query{Sort: "trend", Type: "video"})
	if err != nil || r.Source != "page" || r.KeyError != "" {
		t.Fatalf("sin clave, la página: %+v %v", r, err)
	}
	if err := SetAPIKey("hola"); !errors.Is(err, ErrKeyFormat) {
		t.Fatal(err)
	}
	if err := SetAPIKey(strings.Repeat("F", 32)); !errors.Is(err, ErrBadKey) {
		t.Fatal("Steam no la acepta:", err)
	}
	if APIKey() != "" {
		t.Fatal("una clave que no funciona no se guarda")
	}
	if err := SetAPIKey("  " + testKey + "\n"); err != nil {
		t.Fatal(err)
	}
	st, err := os.Stat(apiKeyFile())
	if err != nil || st.Mode().Perm() != 0o600 {
		t.Fatalf("la clave solo la lee el usuario: %v %v", st.Mode(), err)
	}
	if APIKey() != testKey || MaskedAPIKey() != "••••CDEF" {
		t.Fatal(APIKey(), MaskedAPIKey())
	}

	*asked = nil
	r, err = Browse(Query{Text: "lluvia", Type: "video", Genres: []string{"Nature"}, Page: 2})
	if err != nil || r.Source != "api" {
		t.Fatalf("%+v %v", r, err)
	}
	if len(r.Items) != 1 || r.Total != 95 || r.Pages != 4 || r.Page != 2 {
		t.Fatalf("%+v", r)
	}
	it := r.Items[0]
	if it.ID != "11" || it.Title != "Lluvia" || it.Size != 2048 || it.Subscriptions != 77 || it.Stars != 4 ||
		it.Width != 1920 || !it.Compatible || it.Type != "video" {
		t.Fatalf("%+v", it)
	}
	q := (*asked)[0]
	for _, want := range []string{"appid=431960", "query_type=12", "search_text=lluvia", "page=2", "numperpage=30",
		"requiredtags%5B0%5D=Video", "requiredtags%5B1%5D=Everyone", "requiredtags%5B2%5D=Nature", "match_all_tags=true"} {
		if !strings.Contains(q, want) {
			t.Errorf("falta %s en %s", want, q)
		}
	}

	if err := RemoveAPIKey(); err != nil || APIKey() != "" {
		t.Fatal(err)
	}
	if err := RemoveAPIKey(); err != nil {
		t.Fatal("quitarla dos veces no es un error:", err)
	}
}

// Si la clave deja de funcionar (anulada, demasiadas búsquedas), se busca en la página y se dice por qué.
func TestAPIKeyFallsBack(t *testing.T) {
	status := http.StatusOK
	fakeSteam(t, &status)
	if err := SetAPIKey(testKey); err != nil {
		t.Fatal(err)
	}
	for code, want := range map[int]error{http.StatusTooManyRequests: ErrKeyBusy, http.StatusForbidden: ErrBadKey} {
		status = code
		r, err := Browse(Query{Sort: "trend", Type: "video"})
		if err != nil || r.Source != "page" || r.KeyError != want.Error() || len(r.Items) != 1 {
			t.Fatalf("%d: %+v %v", code, r, err)
		}
	}
}

// Un error de red no enseña la clave (el de Go trae la dirección entera).
func TestAPIKeyNotInErrors(t *testing.T) {
	old := queryURL
	queryURL = "http://127.0.0.1:1/api/"
	defer func() { queryURL = old }()
	_, err := queryFiles(Query{}, testKey, false, 1)
	if err == nil || strings.Contains(err.Error(), testKey) {
		t.Fatal(err)
	}
}
