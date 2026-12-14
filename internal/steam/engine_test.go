// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package steam

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestWatchLoginPhone(t *testing.T) {
	// Con el autenticador del móvil, SteamCMD no pide código: espera a que se apruebe en la app.
	r, w := io.Pipe()
	var steps []Step
	done := make(chan bool)
	go func() {
		ok, _ := watchLogin(r, func(s Step) { steps = append(steps, s) })
		done <- ok
	}()
	for _, part := range []string{"Logging in user 'x' to Steam Public...\npassword: ",
		"\nThis account is protected by a Steam Guard mobile authenticator.\nPlease confirm the login in the Steam Mob",
		"ile app on your phone.\n", "\nWaiting for confirmation...\nWaiting for confirmation...OK\n",
		"OK\nWaiting for client config...OK\nWaiting for user info...OK\n"} {
		w.Write([]byte(part))
	}
	w.Close()
	if !<-done || !slices.Equal(steps, []Step{NeedPassword, NeedPhoneOK}) {
		t.Fatal(steps)
	}
}

func TestParseUpdate(t *testing.T) {
	if _, ok := parseUpdate("Waiting for user info...OK\n"); ok {
		t.Fatal("sin avance")
	}
	st, ok := parseUpdate(" Update state (0x5) verifying install, progress: 3.10 (1 / 2)\n" +
		" Update state (0x61) downloading, progress: 45.23 (352321536 / 778956800)\n")
	if !ok || st.Phase != "downloading" || st.Pct != 45 || st.Done != 352321536 || st.Total != 778956800 {
		t.Fatal(st)
	}
	if st, _ := parseUpdate(" Update state (0x81) verifying update, progress: 99.10 (7 / 8)"); st.Phase != "verifying" {
		t.Fatal(st)
	}
	if st, _ := parseUpdate(" Update state (0x11) preallocating, progress: 10.00 (1 / 10)"); st.Phase != "preparing" {
		t.Fatal(st)
	}
}

func TestParseInstall(t *testing.T) {
	if err := parseInstall("Waiting for user info...OK\nSuccess! App '431960' fully installed.\n"); err != nil {
		t.Fatal(err)
	}
	if err := parseInstall("Success! App '431960' already up to date.\n"); err != nil {
		t.Fatal(err)
	}
	if err := parseInstall("ERROR! Failed to install app '431960' (No subscription)\n"); err == nil || !strings.Contains(err.Error(), "comprarlo") {
		t.Fatal(err)
	}
	if err := parseInstall("Cached credentials not found.\nFAILED (No cached credentials and @NoPromptForPassword is set)"); !errors.Is(err, ErrNeedLogin) {
		t.Fatal(err)
	}
	if err := parseInstall("Error! App '431960' state is 0x602 after update job.\n"); err == nil || !strings.Contains(err.Error(), "0x602") {
		t.Fatal(err)
	}
}

func TestTrim(t *testing.T) {
	data := t.TempDir()
	t.Setenv("XDG_DATA_HOME", data)
	full := engineDir()
	for _, f := range []string{"assets/shaders/genericimage2.frag", "assets/effects/shake/effect.json", "distribution/x.exe", "projects/a/b.json"} {
		os.MkdirAll(filepath.Dir(filepath.Join(full, f)), 0o755)
		os.WriteFile(filepath.Join(full, f), []byte("x"), 0o644)
	}
	os.WriteFile(engineManifest(), []byte("x"), 0o644)
	if !FullEngine() {
		t.Fatal("debería verse entero")
	}
	if err := Trim(); err != nil {
		t.Fatal(err)
	}
	if FullEngine() || exists(engineManifest()) || EngineAssets() != OwnAssets() ||
		!exists(filepath.Join(OwnAssets(), "effects/shake/effect.json")) {
		t.Fatal("no quedó solo assets", EngineAssets())
	}
	if err := Trim(); err != nil { // ya recortado: nada que hacer
		t.Fatal(err)
	}
	if err := RemoveEngine(); err != nil || EngineAssets() != "" {
		t.Fatal(err, EngineAssets())
	}
}

func exists(p string) bool { _, err := os.Stat(p); return err == nil }
