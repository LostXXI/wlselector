// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"os"
	"path/filepath"
	"testing"
)

// La gráfica elegida por su nodo (EGL_EXT_platform_device) se abre y dibuja. Sin gráfica (contenedores), se salta.
func TestChosenDevice(t *testing.T) {
	nodes, _ := filepath.Glob("/dev/dri/renderD*")
	if len(nodes) == 0 {
		t.Skip("sin gráfica")
	}
	if _, err := os.Stat(nodes[0]); err != nil {
		t.Skip(err)
	}
	if err := loadOnce(); err != nil {
		t.Skip(err)
	}
	if deviceDisplay(nodes[0]) == 0 {
		t.Fatalf("EGL no encuentra %s entre sus gráficas", nodes[0])
	}
	old := ChooseDevice
	defer func() { ChooseDevice = old }()
	ChooseDevice = func() string { return nodes[0] }
	c, err := newContext()
	if err != nil {
		t.Fatal(err)
	}
	defer c.close()
	t.Logf("%s → %s", nodes[0], c.Renderer)
}
