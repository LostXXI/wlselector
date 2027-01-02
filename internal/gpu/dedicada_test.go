// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package gpu

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

// fakeGPU es una gráfica en un /sys/class/drm falso.
type fakeGPU struct {
	vendor, model uint64
	driver        string
	vram          uint64
	boot          bool
}

func fakeDRM(t *testing.T, gpus ...fakeGPU) string {
	t.Helper()
	root := t.TempDir()
	for i, g := range gpus {
		pci := filepath.Join(root, "pci", fmt.Sprintf("0000:%02x:00.0", i))
		os.MkdirAll(filepath.Join(pci, "drm", fmt.Sprint("card", i)), 0o755)
		os.MkdirAll(filepath.Join(root, "drivers", g.driver), 0o755)
		write := func(name, v string) { os.WriteFile(filepath.Join(pci, name), []byte(v+"\n"), 0o644) }
		write("vendor", fmt.Sprintf("0x%04x", g.vendor))
		write("device", fmt.Sprintf("0x%04x", g.model))
		write("boot_vga", map[bool]string{true: "1", false: "0"}[g.boot])
		if g.vram > 0 {
			write("mem_info_vram_total", fmt.Sprint(g.vram))
		}
		os.Symlink(filepath.Join(root, "drivers", g.driver), filepath.Join(pci, "driver"))
		node := filepath.Join(root, fmt.Sprint("renderD", 128+i))
		os.MkdirAll(node, 0o755)
		os.Symlink(pci, filepath.Join(node, "device"))
	}
	return root
}

const gib = 1 << 30

func TestDedicatedGPU(t *testing.T) {
	intel := fakeGPU{0x8086, 0x5917, "i915", 0, true}
	for _, c := range []struct {
		name string
		gpus []fakeGPU
		want string // nodo elegido ("" = el de Mesa)
	}{
		{"una sola Intel", []fakeGPU{intel}, ""},
		{"una sola NVIDIA", []fakeGPU{{0x10de, 0x2684, "nvidia", 0, true}}, ""},
		{"Intel + NVIDIA", []fakeGPU{intel, {0x10de, 0x25a2, "nvidia", 0, false}}, "/dev/dri/renderD129"},
		{"Intel + NVIDIA con nouveau", []fakeGPU{intel, {0x10de, 0x25a2, "nouveau", 0, false}}, ""},
		{"Intel + Radeon", []fakeGPU{intel, {0x1002, 0x73ef, "amdgpu", 8 * gib, false}}, "/dev/dri/renderD129"},
		{"Intel + Arc", []fakeGPU{intel, {0x8086, 0x5693, "i915", 0, false}}, "/dev/dri/renderD129"},
		{"AMD integrada + Radeon", []fakeGPU{{0x1002, 0x1681, "amdgpu", 512 << 20, true},
			{0x1002, 0x73ff, "amdgpu", 8 * gib, false}}, "/dev/dri/renderD129"},
		{"Radeon primero + AMD integrada", []fakeGPU{{0x1002, 0x73ff, "amdgpu", 8 * gib, true},
			{0x1002, 0x1681, "amdgpu", 512 << 20, false}}, "/dev/dri/renderD128"},
		{"AMD integrada + NVIDIA", []fakeGPU{{0x1002, 0x1681, "amdgpu", 512 << 20, true},
			{0x10de, 0x28a0, "nvidia", 0, false}}, "/dev/dri/renderD129"},
	} {
		ds := devices(fakeDRM(t, c.gpus...))
		if len(ds) != len(c.gpus) {
			t.Fatalf("%s: %d gráficas, deberían ser %d", c.name, len(ds), len(c.gpus))
		}
		got := ""
		if d, ok := best(ds); ok {
			got = d.Render
		}
		if got != c.want {
			t.Errorf("%s: elige %q, debería %q (%+v)", c.name, got, c.want, ds)
		}
	}
}

func TestDeviceDetails(t *testing.T) {
	ds := devices(fakeDRM(t, fakeGPU{0x8086, 0x5917, "i915", 0, true}, fakeGPU{0x10de, 0x25a2, "nvidia", 0, false}))
	n := ds[1]
	if n.Card != "/dev/dri/card1" || n.PCI != "0000:01:00.0" || n.Driver != "nvidia" || !n.Dedicated || n.Boot {
		t.Errorf("NVIDIA mal leída: %+v", n)
	}
	if ds[0].Dedicated || !ds[0].Boot || ds[0].Name() != "Intel integrada (i915)" {
		t.Errorf("Intel mal leída: %+v (%s)", ds[0], ds[0].Name())
	}
}

func TestForScenesPreference(t *testing.T) {
	t.Setenv("WLSELECTOR_SCENE_GPU", "")
	if got := ForScenes(PreferIntegrated); got != "" {
		t.Errorf("integrada: %q, debería ser \"\"", got)
	}
	t.Setenv("WLSELECTOR_SCENE_GPU", "/dev/dri/renderD130")
	if got := ForScenes(PreferIntegrated); got != "/dev/dri/renderD130" {
		t.Errorf("la variable debería mandar: %q", got)
	}
	t.Setenv("WLSELECTOR_SCENE_GPU", PreferIntegrated)
	if got := ForScenes(PreferAuto); got != "" {
		t.Errorf("la variable «integrada» debería mandar: %q", got)
	}
}

func TestOnDedicated(t *testing.T) {
	nvidia := Device{Vendor: 0x10de, Dedicated: true}
	apu := Device{Vendor: 0x1002, Dedicated: true, VRAM: 512 << 20}
	radeon := Device{Vendor: 0x1002, Dedicated: true, VRAM: 8 << 30}
	intel := Device{Vendor: 0x8086}
	for _, c := range []struct {
		name string
		ds   []Device
		node string
		want bool
	}{
		{"dos gráficas, se elige la dedicada", []Device{intel, nvidia}, "/dev/dri/renderD129", true},
		{"dos gráficas, la integrada", []Device{intel, nvidia}, "", false},
		{"solo una NVIDIA", []Device{nvidia}, "", true},
		{"solo una Radeon", []Device{radeon}, "", true},
		{"solo un APU de AMD", []Device{apu}, "", false},
		{"solo una Intel integrada", []Device{intel}, "", false},
	} {
		if got := onDedicated(c.ds, c.node); got != c.want {
			t.Errorf("%s: %v, quiero %v", c.name, got, c.want)
		}
	}
}
