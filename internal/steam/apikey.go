// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/LostXXI/wlselector/internal/sys"
)

// La clave de la API de Steam de cada usuario (opcional). Sin ella, el Workshop se busca en su página pública (Browse,
// como siempre). Con ella, en la API oficial (IPublishedFileService/QueryFiles): no depende de cómo dibuje Valve su
// página. WLSelector no trae ninguna clave: cada uno crea la suya en steamcommunity.com/dev/apikey (las condiciones de
// Steam no dejan compartirla). Se guarda solo en el equipo, en un archivo que solo lee el usuario, y nunca se escribe
// en mensajes ni registros: ni siquiera en los errores de red (que traen la dirección entera, con la clave).

var (
	// ErrKeyFormat: no tiene la forma de una clave (32 letras y números).
	ErrKeyFormat = errors.New("Eso no parece una clave de la API de Steam: son 32 letras y números")
	// ErrBadKey: Steam no la acepta (mal copiada, anulada…).
	ErrBadKey = errors.New("Steam no acepta esa clave: revisa que la copiaste entera o crea otra")
	// ErrKeyBusy: demasiadas búsquedas con la clave; Steam pide esperar.
	ErrKeyBusy = errors.New("Steam pide esperar un poco: demasiadas búsquedas con esa clave")

	keyRe    = regexp.MustCompile(`^[0-9A-Fa-f]{32}$`)
	queryURL = "https://api.steampowered.com/IPublishedFileService/QueryFiles/v1/"
)

// perPage es cuántos fondos trae cada página (los mismos que la página del Workshop).
const perPage = 30

func apiKeyFile() string { return filepath.Join(sys.ConfigDir(), "steam-api-key") }

// APIKey es la clave guardada, o "" si no hay (o el archivo no trae una clave).
func APIKey() string {
	b, err := os.ReadFile(apiKeyFile())
	if k := strings.TrimSpace(string(b)); err == nil && keyRe.MatchString(k) {
		return k
	}
	return ""
}

// MaskedAPIKey es la clave para enseñarla: solo sus 4 últimas letras («••••1A2B»), o "" si no hay.
func MaskedAPIKey() string {
	if k := APIKey(); k != "" {
		return "••••" + k[len(k)-4:]
	}
	return ""
}

// SetAPIKey prueba la clave con una búsqueda de verdad y, si Steam la acepta, la guarda.
func SetAPIKey(key string) error {
	key = strings.TrimSpace(key)
	if !keyRe.MatchString(key) {
		return ErrKeyFormat
	}
	if _, err := queryFiles(Query{Sort: "trend", Type: "video", Page: 1}, key, false, 1); err != nil {
		return err
	}
	return writePrivate(apiKeyFile(), key+"\n")
}

// RemoveAPIKey la borra: se vuelve a buscar en la página pública.
func RemoveAPIKey() error {
	if err := os.Remove(apiKeyFile()); err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}
	return nil
}

// writePrivate escribe un archivo que solo lee el usuario (ya así desde que se crea) y lo pone en su sitio de una vez.
func writePrivate(p, text string) error {
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		return err
	}
	tmp := p + ".tmp"
	os.Remove(tmp)
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(text); err != nil {
		f.Close()
		os.Remove(tmp)
		return err
	}
	if err := f.Close(); err != nil {
		os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, p)
}

// queryType es el orden de la API para cada orden de la página del Workshop.
func queryType(q Query) (typ int, days bool) {
	if q.Text != "" && (q.Sort == "" || q.Sort == "trend") {
		return 12, false // por parecido al texto
	}
	switch q.Sort {
	case "mostrecent":
		return 1, false
	case "totaluniquesubscribers":
		return 9, false
	case "toprated":
		return 0, false
	}
	return 3, true // populares de la semana
}

// values son los parámetros de la búsqueda, sin la clave.
func (q Query) values(adult bool, count int) url.Values {
	typ, days := queryType(q)
	v := url.Values{"appid": {AppID}, "query_type": {strconv.Itoa(typ)}, "page": {strconv.Itoa(max(1, min(q.Page, 1000)))},
		"numperpage": {strconv.Itoa(count)}, "match_all_tags": {"true"}, "return_tags": {"true"},
		"return_vote_data": {"true"}}
	if days {
		v.Set("days", "7")
	}
	if q.Text != "" {
		v.Set("search_text", q.Text)
	}
	tags := []string{map[string]string{"scene": "Scene"}[q.Type]}
	if tags[0] == "" {
		tags[0] = "Video"
	}
	if !adult {
		tags = append(tags, "Everyone")
	}
	for _, g := range q.Genres {
		if slices.Contains(Genres, g) {
			tags = append(tags, g)
		}
	}
	if q.Resolution != "" && resolutionTag.MatchString(q.Resolution) {
		tags = append(tags, q.Resolution)
	}
	for i, t := range tags {
		v.Set(fmt.Sprintf("requiredtags[%d]", i), t)
	}
	return v
}

// apiItem es un fondo tal como lo da la API (algunos números vienen como texto).
type apiItem struct {
	ID      string          `json:"publishedfileid"`
	Result  int             `json:"result"`
	App     json.RawMessage `json:"consumer_appid"`
	App2    json.RawMessage `json:"consumer_app_id"` // (otras respuestas de Steam lo escriben así)
	Title   string          `json:"title"`
	Preview string          `json:"preview_url"`
	Size    json.RawMessage `json:"file_size"`
	Banned  bool            `json:"banned"`
	Subs    json.RawMessage `json:"lifetime_subscriptions"`
	Tags    []struct {
		Tag string `json:"tag"`
	} `json:"tags"`
	Votes struct {
		Score float64 `json:"score"`
		Up    int     `json:"votes_up"`
		Down  int     `json:"votes_down"`
	} `json:"vote_data"`
}

// number lee un número que puede venir como número o como texto.
func number(raw json.RawMessage) int64 {
	s := strings.Trim(string(raw), `"`)
	n, _ := strconv.ParseInt(s, 10, 64)
	return n
}

// queryFiles busca en la API oficial del Workshop con la clave.
func queryFiles(q Query, key string, adult bool, count int) (Results, error) {
	v := q.values(adult, count)
	v.Set("key", key)
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, "GET", queryURL+"?"+v.Encode(), nil)
	if err != nil {
		return Results{}, errors.New("no se pudo preparar la búsqueda")
	}
	req.Header.Set("User-Agent", "WLSelector/0.1")
	res, err := http.DefaultClient.Do(req)
	if err != nil {
		var ue *url.Error
		if errors.As(err, &ue) { // su texto trae la dirección entera, con la clave
			err = ue.Err
		}
		return Results{}, fmt.Errorf("no se pudo contactar con Steam: %w", err)
	}
	defer res.Body.Close()
	switch {
	case res.StatusCode == http.StatusUnauthorized || res.StatusCode == http.StatusForbidden:
		return Results{}, ErrBadKey
	case res.StatusCode == http.StatusTooManyRequests:
		return Results{}, ErrKeyBusy
	case res.StatusCode != http.StatusOK:
		return Results{}, fmt.Errorf("Steam respondió con un error %d", res.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 8<<20))
	if err != nil {
		return Results{}, fmt.Errorf("no se pudo leer la respuesta de Steam: %w", err)
	}
	var data struct {
		Response *struct {
			Total   int       `json:"total"`
			Details []apiItem `json:"publishedfiledetails"`
		} `json:"response"`
	}
	if json.Unmarshal(body, &data) != nil || data.Response == nil {
		return Results{}, errors.New("Steam respondió algo que WLSelector no entiende")
	}
	r := Results{Page: max(1, q.Page), Total: data.Response.Total, Items: []Item{},
		Pages: min(1000, int(math.Ceil(float64(data.Response.Total)/float64(max(1, count)))))}
	for _, d := range data.Response.Details {
		app := number(d.App)
		if app == 0 {
			app = number(d.App2)
		}
		raw := rawItem{ID: d.ID, App: int(app), Title: d.Title, Preview: d.Preview,
			Size: strconv.FormatInt(number(d.Size), 10), Banned: d.Banned || d.Result > 1, Subs: int(number(d.Subs))}
		if d.Votes.Up+d.Votes.Down > 0 {
			raw.Stars = max(1, int(math.Round(d.Votes.Score*5)))
		}
		for _, t := range d.Tags {
			raw.Tags = append(raw.Tags, struct {
				Tag string `json:"tag"`
			}{t.Tag})
		}
		if it, ok := makeItem(raw, adult); ok {
			r.Items = append(r.Items, it)
		}
	}
	return r, nil
}
