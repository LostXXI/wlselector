// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package workshop

// yande.re: ilustraciones de anime, con la API pública de Moebooru (post.xml y tag.json, sin clave).
//
//   - Solo «rating:s» y, además, sin las etiquetas de lo que en yande.re aún cuenta como apto pero no lo es para
//     todos (ropa interior, transparencias…): se quitan en la búsqueda y, por si acaso, otra vez al leerla.
//   - Se busca por etiquetas (hatsune_miku, landscape…). Lo que escribe el usuario se convierte en la etiqueta más
//     usada que lo contiene como palabra entera: «miku» → hatsune_miku (y «sky» no → skyfish). Varias, con comas.
//   - Sin «Aleatorio»: su order:random no devuelve nada en cuanto hay una etiqueta.
//   - post.xml y no post.json: el XML dice cuántos resultados hay en total.

import (
	"encoding/xml"
	"fmt"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/LostXXI/wlselector/internal/jsonv"
)

// NewYandere es el Workshop de yande.re.
func NewYandere(ui UI, post func(func())) *Workshop { return newWorkshop(ui, post, yandere) }

var yandere = &site{
	name: "yande.re", prefix: "yandere", api: "https://yande.re",
	url:     yandereURL,
	parse:   yandereParse,
	host:    func(u *url.URL) bool { return yandereHost(u) },
	resolve: yandereResolve,
}

const yanderePage = 24

// yandereHidden son las etiquetas que nunca se muestran.
var yandereHidden = []string{
	"pantsu", "see_through", "cameltoe", "nipples", "bikini", "swimsuits", "underwear", "lingerie", "bra", "no_bra",
	"nopan", "breast_hold", "cleavage", "topless", "bottomless", "naked_shirt", "undressing", "wet", "bondage",
	"loli", "shota", "feet", "pantyhose", "skirt_lift", "ass", "open_shirt", "shirt_lift", "naked", "towel", "bathing",
	"erect_nipples", "garter_belt", "censored",
}

var yandereHost = func(u *url.URL) bool {
	return u.Scheme == "https" && (u.Host == "yande.re" || strings.HasSuffix(u.Host, ".yande.re"))
}

// yandereURL: q.text ya son etiquetas (yandereResolve), separadas por espacios.
func yandereURL(q query, api string, page int) string {
	tags := []string{}
	if q.text != "" {
		tags = append(tags, strings.Fields(q.text)...)
	}
	tags = append(tags, "rating:s")
	switch q.sorting {
	case "recent":
	case "toplist":
		// lo mejor del último mes; el día entero, para que la búsqueda sea la misma (y se guarde) todo el día
		tags = append(tags, "order:score", "date:"+time.Now().AddDate(0, -1, 0).Format("2006-01-02")+"..")
	default: // popular (y random, que la página no ofrece aquí)
		tags = append(tags, "order:score")
	}
	if w, h, ok := strings.Cut(q.atLeast, "x"); ok {
		tags = append(tags, "width:"+w+"..", "height:"+h+"..")
	}
	for _, t := range yandereHidden {
		tags = append(tags, "-"+t)
	}
	v := url.Values{"tags": {strings.Join(tags, " ")}, "limit": {strconv.Itoa(yanderePage)}, "page": {strconv.Itoa(page)}}
	return api + "/post.xml?" + v.Encode()
}

type yanderePosts struct {
	Count int `xml:"count,attr"`
	Posts []struct {
		ID       string `xml:"id,attr"`
		Tags     string `xml:"tags,attr"`
		Author   string `xml:"author,attr"`
		Score    int    `xml:"score,attr"`
		Size     int64  `xml:"file_size,attr"`
		Ext      string `xml:"file_ext,attr"`
		File     string `xml:"file_url,attr"`
		Preview  string `xml:"preview_url,attr"`
		Sample   string `xml:"sample_url,attr"`
		Width    int    `xml:"width,attr"`
		Height   int    `xml:"height,attr"`
		Rating   string `xml:"rating,attr"`
		Status   string `xml:"status,attr"`
		Source   string `xml:"source,attr"`
		Children string `xml:"has_children,attr"`
	} `xml:"post"`
}

func yandereParse(data []byte, page int) ([]map[string]any, int, int, int, string) {
	var r yanderePosts
	if xml.Unmarshal(data, &r) != nil {
		return nil, page, page, 0, ""
	}
	hidden := map[string]bool{}
	for _, t := range yandereHidden {
		hidden[t] = true
	}
	var rows []map[string]any
posts:
	for _, p := range r.Posts {
		ext := strings.ToLower(p.Ext)
		if p.Rating != "s" || p.Status == "deleted" || !validID.MatchString(p.ID) || ext != "jpg" && ext != "jpeg" && ext != "png" {
			continue // por si acaso: nunca mostrar otra cosa
		}
		tags := []any{}
		for _, t := range strings.Fields(p.Tags) {
			if hidden[t] {
				continue posts
			}
			tags = append(tags, t)
		}
		full := p.Sample // la grande del panel: la original puede pesar 30 MB
		if full == "" {
			full = p.File
		}
		rows = append(rows, map[string]any{"wp": map[string]any{
			"id": p.ID, "url": "https://yande.re/post/show/" + p.ID, "full": full, "file": p.File, "thumb": p.Preview,
			"width": p.Width, "height": p.Height, "resolution": fmt.Sprintf("%dx%d", p.Width, p.Height),
			"size": float64(p.Size), "type": ext, "category": "", "favorites": p.Score, "source": p.Source,
			"colors": []any{}, "tags": tags, "uploader": p.Author,
		}})
	}
	last := (r.Count + yanderePage - 1) / yanderePage
	if last < page {
		last = page
	}
	return rows, page, last, r.Count, ""
}

// yandereResolve convierte lo que escribe el usuario en etiquetas: cada parte separada por comas es una etiqueta
// («hatsune miku» → hatsune_miku). Si el nombre exacto no existe, la más usada que lo contiene; si ninguna lo contiene,
// cada palabra por separado. "" si alguna parte no es nada.
func yandereResolve(api, text string) (string, error) {
	var out []string
	for _, part := range strings.Split(text, ",") {
		part = strings.Join(strings.Fields(strings.ToLower(part)), "_")
		if part == "" {
			continue
		}
		tag, err := yandereTag(api, part)
		if err != nil {
			return "", err
		}
		if tag == "" && strings.Contains(part, "_") {
			for _, word := range strings.Split(part, "_") {
				if tag, err = yandereTag(api, word); err != nil || tag == "" {
					return "", err
				}
				out = append(out, tag)
			}
			continue
		}
		if tag == "" {
			return "", nil
		}
		out = append(out, tag)
	}
	return strings.Join(out, " "), nil
}

// yandereTag es la etiqueta con ese nombre o, si no existe, la más usada que lo contiene como palabra entera (y con
// al menos 20 ilustraciones, para no dar con una etiqueta suelta); "" si no hay ninguna.
func yandereTag(api, name string) (string, error) {
	if strings.ContainsAny(name, "*:") || strings.HasPrefix(name, "-") || strings.HasPrefix(name, "~") {
		return "", nil // comodines y metaetiquetas (rating:…) no: la búsqueda la pone WLSelector
	}
	v := url.Values{"name": {name}, "order": {"count"}, "limit": {"20"}}
	data, err := get(api+"/tag.json?"+v.Encode(), 5, 500*time.Millisecond)
	if err != nil {
		return "", err
	}
	list, _ := jsonv.Parse(data)
	best := ""
	for _, t := range list.List() {
		n := t.Get("name").StrOr("")
		if n == name {
			return n, nil
		}
		if best == "" && t.Get("count").Int() >= 20 && strings.Contains("_"+n+"_", "_"+name+"_") {
			best = n
		}
	}
	return best, nil
}
