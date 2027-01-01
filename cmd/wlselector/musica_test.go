// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import "testing"

func TestScenePlaySetting(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := loadSceneSettings()
	changed, err := s.readOptions(options{"--play", "on", "--play-volume", "30"})
	if err != nil || !changed {
		t.Fatalf("readOptions: %v, %v", changed, err)
	}
	if err := saveSceneSettings(s); err != nil {
		t.Fatal(err)
	}
	if on, v := loadSceneSettings().playing(); !on || v != 30 {
		t.Fatalf("playing = %v, %d; quiero true, 30", on, v)
	}
	s = loadSceneSettings()
	if _, err := s.readOptions(options{"--play", "off"}); err != nil {
		t.Fatal(err)
	}
	if on, v := s.playing(); on || v != 30 {
		t.Fatalf("playing = %v, %d; quiero false, 30", on, v)
	}
	if _, err := s.readOptions(options{"--play-volume", "150"}); err == nil {
		t.Fatal("un volumen de 150 debería fallar")
	}
}
