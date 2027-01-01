// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import "testing"

func TestLightVideoName(t *testing.T) {
	if got := lightVideo("/c/abc.mp4", 1920, 1080, 30); got != "/c/abc-1920x1080-30.mp4" {
		t.Fatalf("lightVideo = %q", got)
	}
	if yuvSize(1920, 1080) != 1920*1080*3/2 || yuvSize(6, 4) != 24+2*3*2 {
		t.Fatal("yuvSize")
	}
}
