// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package main

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"syscall"
	"testing"
	"time"

	"github.com/LostXXI/wlselector/internal/scene"
)

func TestSceneGameSettings(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	s := loadSceneSettings()
	if !s.gameMode() || s.FPS != 0 {
		t.Fatalf("de serie: modo juego %v, fps %d; quiero encendido y automático", s.gameMode(), s.FPS)
	}
	if f := s.fps(); f != 30 && f != 60 {
		t.Fatalf("fps automático = %d", f)
	}
	changed, err := s.readOptions(options{"--game-pause", "off", "--games", "Mi-Emulador, minecraft-launcher,, mi-emulador",
		"--not-games", "blender; obs\nkrita", "--fps", "120", "--gpu", "auto"})
	if err != nil || !changed {
		t.Fatalf("readOptions: %v, %v", changed, err)
	}
	if err := saveSceneSettings(s); err != nil {
		t.Fatal(err)
	}
	s = loadSceneSettings()
	if s.gameMode() || s.fps() != 120 || s.GPU != "auto" {
		t.Fatalf("guardado: modo juego %v, fps %d, gpu %s", s.gameMode(), s.fps(), s.GPU)
	}
	if !slices.Equal(s.Games, []string{"Mi-Emulador", "minecraft-launcher"}) ||
		!slices.Equal(s.NotGames, []string{"blender", "obs", "krita"}) {
		t.Fatalf("listas: %q / %q", s.Games, s.NotGames)
	}
	if _, err := s.readOptions(options{"--fps", "auto", "--game-pause", "on", "--games", ""}); err != nil {
		t.Fatal(err)
	}
	if s.FPS != 0 || !s.gameMode() || len(s.Games) != 0 {
		t.Fatalf("otra vez automático: fps %d, modo juego %v, juegos %q", s.FPS, s.gameMode(), s.Games)
	}
	if _, err := s.readOptions(options{"--fps", "300"}); err == nil {
		t.Fatal("300 fps debería fallar")
	}
}

// Los 30 fps que guardaba siempre la 0.3.13 pasan a automático; los que se eligen ahora se quedan.
func TestSceneFPSFromOldSettings(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	if err := os.MkdirAll(filepath.Dir(sceneSettingsFile()), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(sceneSettingsFile(), []byte(`{"live": true, "fps": 30, "quality": 1}`), 0o644); err != nil {
		t.Fatal(err)
	}
	if s := loadSceneSettings(); s.FPS != 0 {
		t.Fatalf("de la 0.3.13: fps %d, quiero automático", s.FPS)
	}
	old := []byte(`{"live": true, "fps": 60, "quality": 1}`)
	if err := os.WriteFile(sceneSettingsFile(), old, 0o644); err != nil {
		t.Fatal(err)
	}
	if s := loadSceneSettings(); s.FPS != 60 {
		t.Fatalf("60 elegidos en la 0.3.13: fps %d", s.FPS)
	}
	s := loadSceneSettings()
	s.FPS = 30
	if err := saveSceneSettings(s); err != nil {
		t.Fatal(err)
	}
	if s := loadSceneSettings(); s.FPS != 30 {
		t.Fatalf("30 elegidos ahora: fps %d", s.FPS)
	}
}

// La escena se da cuenta de que el programa se actualizó (el archivo se reemplazó por otro) cuando se ve igual dos veces
// seguidas, y no antes.
func TestSceneNoticesUpdate(t *testing.T) {
	old := sceneUpdateEvery
	sceneUpdateEvery = 20 * time.Millisecond
	defer func() { sceneUpdateEvery = old }()
	dir := t.TempDir()
	prog := filepath.Join(dir, "WLSelector.AppImage")
	if err := os.WriteFile(prog, []byte("viejo"), 0o755); err != nil {
		t.Fatal(err)
	}
	sc := &scene.Scene{}
	defer watchProgram(sc, prog)()
	if sc.Restart == nil {
		t.Fatal("tiene que vigilar el programa")
	}
	time.Sleep(100 * time.Millisecond)
	if sc.Restart() {
		t.Fatal("sin cambios no vuelve a arrancar")
	}
	next := prog + ".part"
	if err := os.WriteFile(next, []byte("la versión nueva"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(next, prog); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100 && !sc.Restart(); i++ {
		time.Sleep(10 * time.Millisecond)
	}
	if !sc.Restart() {
		t.Fatal("no vio la actualización")
	}

	plain := &scene.Scene{}
	watchProgram(plain, filepath.Join(dir, "no-existe"))()
	if plain.Restart != nil {
		t.Fatal("sin programa que vigilar, nada")
	}
}

// El proceso nuevo solo adopta la tubería que le pasan si es la de su pantalla.
func TestHandedFifo(t *testing.T) {
	dir := t.TempDir()
	fifo, other := filepath.Join(dir, "a.y4m"), filepath.Join(dir, "b.y4m")
	for _, p := range []string{fifo, other} {
		if err := syscall.Mkfifo(p, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	fd, err := syscall.Open(fifo, syscall.O_RDWR, 0) // (sin esperar a que la lea nadie)
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv(handoffEnv, strconv.Itoa(fd))
	if handedFifo(other) != nil {
		t.Fatal("no es la de esta pantalla")
	}
	if os.Getenv(handoffEnv) != "" {
		t.Fatal("la variable no pasa a los programas que se lancen")
	}
	if err := syscall.Fstat(fd, &syscall.Stat_t{}); err == nil {
		t.Fatal("la que no es suya se cierra")
	}
	if fd, err = syscall.Open(fifo, syscall.O_RDWR, 0); err != nil {
		t.Fatal(err)
	}
	t.Setenv(handoffEnv, strconv.Itoa(fd))
	f := handedFifo(fifo)
	if f == nil || int(f.Fd()) != fd {
		t.Fatal("la suya sí:", f)
	}
	f.Close()
	if handedFifo(fifo) != nil {
		t.Fatal("sin variable, nada")
	}
}

// El límite de gráfica: automático (35 % con la integrada), sin límite (off) o un porcentaje.
func TestSceneGPULimit(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("WLSELECTOR_SCENE_GPU", "integrada")
	s := sceneSettings{}
	if s.gpuLimit() != 0.35 {
		t.Fatal("automático con la integrada:", s.gpuLimit())
	}
	for _, c := range []struct {
		v    string
		want float64
	}{{"off", 0}, {"50", 0.5}, {"25%", 0.25}, {"auto", 0.35}} {
		if _, err := s.readOptions(options{"--gpu-limit", c.v}); err != nil || s.gpuLimit() != c.want {
			t.Fatalf("--gpu-limit %s: %v %v", c.v, s.gpuLimit(), err)
		}
	}
	for _, bad := range []string{"5", "95", "mucho"} {
		if _, err := s.readOptions(options{"--gpu-limit", bad}); err == nil {
			t.Fatal("tendría que rechazar", bad)
		}
	}
}
