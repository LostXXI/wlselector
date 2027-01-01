// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package update

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want bool
	}{
		{"0.3.7", "0.3.6", true}, {"0.3.10", "0.3.9", true}, {"1.0.0", "0.9.9", true}, {"v0.4.0", "0.3.9", true},
		{"0.3.6", "0.3.6", false}, {"0.3.5", "0.3.6", false}, {"0.3.6", "0.3.6-5edc2e3.modificado", false},
		{"0.3.7", "0.3.6+5edc2e3.modificado", true}, {"0.3.6", "0.3.6+5edc2e3", false},
	} {
		if Newer(c.a, c.b) != c.want {
			t.Errorf("Newer(%s, %s) = %v", c.a, c.b, !c.want)
		}
	}
}

// fake imita GitHub: la lista de publicaciones y los archivos. Un AppImage de mentira con su suma.
func fake(t *testing.T, body []byte, sum string) *httptest.Server {
	var ts *httptest.Server
	ts = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/repos/" + Repo + "/releases":
			asset := func(v, name string) string {
				return fmt.Sprintf(`{"name":%q,"size":%d,"browser_download_url":"%s/f/%s"}`, name, len(body), ts.URL, name)
			}
			rel := func(v string, pre, draft, sum bool) string {
				a := asset(v, "WLSelector-"+v+"-x86_64.AppImage")
				if sum {
					a += "," + asset(v, "WLSelector-"+v+"-x86_64.AppImage.sha256")
				}
				return fmt.Sprintf(`{"tag_name":"v%s","prerelease":%v,"draft":%v,"body":"notas %s","html_url":"https://github.com/x/%s","assets":[%s]}`,
					v, pre, draft, v, v, a)
			}
			fmt.Fprint(w, "["+strings.Join([]string{
				rel("0.9.0", false, true, true),   // borrador: no
				rel("0.5.0", false, false, false), // sin suma: no
				rel("0.4.1", true, false, true),   // de prueba
				rel("0.4.0", false, false, true),
				rel("0.3.0", false, false, true),
			}, ",")+"]")
		case "/f/WLSelector-0.4.1-x86_64.AppImage", "/f/WLSelector-0.4.0-x86_64.AppImage":
			w.Write(body)
		case "/f/WLSelector-0.4.1-x86_64.AppImage.sha256", "/f/WLSelector-0.4.0-x86_64.AppImage.sha256":
			fmt.Fprintf(w, "%s  WLSelector.AppImage\n", sum)
		case "/fuera":
			http.Redirect(w, r, "https://malo.example/x", http.StatusFound)
		default:
			w.WriteHeader(404)
		}
	}))
	t.Cleanup(ts.Close)
	old, oldAllowed := api, allowed
	api = ts.URL
	allowed = func(u *url.URL) bool { return u.Host == strings.TrimPrefix(ts.URL, "http://") }
	t.Cleanup(func() { api, allowed = old, oldAllowed })
	return ts
}

func TestLatest(t *testing.T) {
	fake(t, []byte("x"), "")
	r, err := Latest("0.3.6", false)
	if err != nil || r == nil || r.Version != "0.4.0" || r.Prerelease || r.Notes != "notas 0.4.0" || !strings.HasSuffix(r.Sum, ".sha256") {
		t.Fatal(r, err)
	}
	if r, _ = Latest("0.3.6", true); r == nil || r.Version != "0.4.1" || !r.Prerelease {
		t.Fatal("con las de prueba", r)
	}
	if r, err = Latest("0.4.1", true); r != nil || err != nil {
		t.Fatal("ya está al día", r, err)
	}
}

func TestDownload(t *testing.T) {
	body := []byte(strings.Repeat("WLSelector", 100000))
	h := sha256.Sum256(body)
	fake(t, body, hex.EncodeToString(h[:]))
	r, _ := Latest("0.3.6", false)
	dir := t.TempDir()
	dest := filepath.Join(dir, "WLSelector.AppImage")
	os.WriteFile(dest, []byte("la de antes"), 0o755)
	var seen []int
	if err := Download(r, dest, func(p int) { seen = append(seen, p) }); err != nil {
		t.Fatal(err)
	}
	got, _ := os.ReadFile(dest)
	st, _ := os.Stat(dest)
	if string(got) != string(body) || st.Mode().Perm()&0o100 == 0 || len(seen) == 0 || seen[len(seen)-1] != 100 {
		t.Fatal(len(got), st.Mode(), seen)
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Fatal("quedó un archivo a medias", files)
	}
}

func TestDownloadBadSumChangesNothing(t *testing.T) {
	fake(t, []byte("cambiado"), strings.Repeat("0", 64))
	r, _ := Latest("0.3.6", false)
	dir := t.TempDir()
	dest := filepath.Join(dir, "WLSelector.AppImage")
	os.WriteFile(dest, []byte("la de antes"), 0o755)
	err := Download(r, dest, nil)
	got, _ := os.ReadFile(dest)
	if err == nil || !strings.Contains(err.Error(), "no coincide") || string(got) != "la de antes" {
		t.Fatal(err, string(got))
	}
	if files, _ := os.ReadDir(dir); len(files) != 1 {
		t.Fatal("quedó un archivo a medias", files)
	}
}

func TestOnlyGitHub(t *testing.T) {
	for address, ok := range map[string]bool{
		"https://api.github.com/repos/x":                          true,
		"https://github.com/LostXXI/wlselector/releases/download": true,
		"https://objects.githubusercontent.com/x":                 true,
		"https://release-assets.githubusercontent.com/x":          true,
		"http://github.com/x":                                     false,
		"https://github.com.malo.example/x":                       false,
		"https://malgithubusercontent.com/x":                      false,
	} {
		if u, _ := url.Parse(address); allowed(u) != ok {
			t.Errorf("%s: %v", address, !ok)
		}
	}
	ts := fake(t, nil, "")
	if _, err := get(ts.URL+"/fuera", 100); err == nil || !strings.Contains(err.Error(), "no es suyo") {
		t.Fatal(err)
	}
}
