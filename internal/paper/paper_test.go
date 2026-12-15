// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package paper

import (
	"os/exec"
	"testing"
	"time"

	"github.com/LostXXI/wlselector/internal/livefeed"
	"github.com/LostXXI/wlselector/internal/pause"
	"github.com/LostXXI/wlselector/internal/sys"
)

// fake lanza un proceso que se llama como name (un sh que duerme) con esos argumentos detrás.
func fake(t *testing.T, name string, args ...string) *exec.Cmd {
	t.Helper()
	c := exec.Command("/bin/sh", append([]string{"-c", "sleep 30", "x"}, args...)...)
	c.Args[0] = name
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { c.Process.Kill(); c.Wait() })
	return c
}

func gone(c *exec.Cmd) bool {
	done := make(chan struct{})
	go func() { c.Wait(); close(done) }()
	select {
	case <-done:
		return true
	case <-time.After(3 * time.Second):
		return false
	}
}

// Los mpvpaper y las escenas de una pantalla se cierran aunque su número no esté en el estado (se quedaban
// huérfanos, un vídeo encima de otro). Los de otra pantalla, no.
func TestStopVideoClosesStrays(t *testing.T) {
	t.Setenv("XDG_RUNTIME_DIR", t.TempDir())
	opts := "config=no loop-file=inf input-ipc-server=" + pause.PaperSocket("eDP-1") + " panscan=1.0"
	other := "config=no input-ipc-server=" + pause.PaperSocket("HDMI-A-1")
	video := fake(t, "mpvpaper", "-l", "background", "-o", opts, "eDP-1", "/v.mp4")
	keep := fake(t, "mpvpaper", "-l", "background", "-o", other, "HDMI-A-1", "/v.mp4")
	scene := fake(t, "wlselector", "_scene", "/s/project.json", "--fifo", livefeed.Fifo("eDP-1"), "--output", "eDP-1")
	keepScene := fake(t, "wlselector", "_scene", "/s/project.json", "--fifo", livefeed.Fifo("HDMI-A-1"))
	time.Sleep(100 * time.Millisecond)

	StopVideo("eDP-1", sys.State{})
	if !gone(video) || !gone(scene) {
		t.Fatal("el mpvpaper o la escena de eDP-1 siguen en marcha")
	}
	if !sys.Alive(keep.Process.Pid) || !sys.Alive(keepScene.Process.Pid) {
		t.Fatal("cerró los de otra pantalla")
	}
}
