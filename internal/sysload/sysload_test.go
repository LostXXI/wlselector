// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package sysload

import (
	"testing"
	"time"
)

func TestReadLoad(t *testing.T) {
	if c, ok := readCPU(); !ok || c.total == 0 || c.busy > c.total {
		t.Fatal("/proc/stat:", c, ok)
	}
	if r, ok := readRAM(); !ok || r <= 0 || r >= 1 {
		t.Fatal("/proc/meminfo:", r, ok)
	}
	if pct(1.7) != 100 || pct(-1) != 0 || pct(0.444) != 44 {
		t.Fatal("pct")
	}
	var s *Sampler
	if c, g, r := s.Values(); c != -1 || g != -1 || r != -1 {
		t.Fatal("sin medir: −1")
	}
	s = Start("")
	defer s.Stop()
	deadline := time.Now().Add(2*Every + time.Second)
	for time.Now().Before(deadline) {
		if c, _, r := s.Values(); c >= 0 && r > 0 {
			return
		}
		time.Sleep(100 * time.Millisecond)
	}
	t.Fatal("no llegó a medir el procesador y la RAM")
}
