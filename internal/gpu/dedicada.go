// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package gpu

// La gráfica con la que se dibujan las escenas. En un equipo con dos (un portátil con la integrada de Intel o AMD y
// una NVIDIA o Radeon aparte), Mesa dibuja sin ventana en la primera que encuentra, que suele ser la integrada: va más
// lenta y, cuando no da abasto, Mesa ayuda con el procesador. Con la dedicada, la escena casi no gasta procesador.

import (
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/LostXXI/wlselector/internal/sys"
)

// Device es una gráfica del equipo.
type Device struct {
	Render    string // nodo de dibujo: /dev/dri/renderD129
	Card      string // nodo de la tarjeta: /dev/dri/card1
	PCI       string // 0000:01:00.0
	Vendor    uint64
	Model     uint64
	Driver    string // amdgpu, nvidia, i915, xe, nouveau…
	VRAM      uint64 // memoria propia en bytes (si el controlador lo dice: amdgpu)
	Boot      bool   // la que encendió la pantalla al arrancar
	Dedicated bool   // una tarjeta aparte, no la que va dentro del procesador
}

// Name es cómo se llama para el usuario: «NVIDIA (nvidia)», «AMD (amdgpu)», «Intel (i915)»…
func (d Device) Name() string {
	// En el idioma de la ventana (WLSELECTOR_LANG, que ella pone): integrada/dedicada y «Gráfica» si no se conoce la marca.
	words := map[string][3]string{"en": {"GPU", "integrated", "dedicated"}, "ja": {"GPU", "内蔵", "専用"}}[os.Getenv("WLSELECTOR_LANG")]
	if words[0] == "" {
		words = [3]string{"Gráfica", "integrada", "dedicada"}
	}
	v := map[uint64]string{0x10de: "NVIDIA", 0x1002: "AMD", 0x8086: "Intel"}[d.Vendor]
	if v == "" {
		v = words[0] + " " + strconv.FormatUint(d.Vendor, 16)
	}
	kind := words[1]
	if d.Dedicated {
		kind = words[2]
	}
	return v + " " + kind + " (" + d.Driver + ")"
}

// Devices son las gráficas del equipo, en el orden de sus nodos de dibujo.
func Devices() []Device { return devices("/sys/class/drm") }

func devices(root string) []Device {
	nodes, _ := filepath.Glob(filepath.Join(root, "renderD[0-9]*"))
	slices.Sort(nodes)
	var out []Device
	for _, n := range nodes {
		dev := filepath.Join(n, "device")
		id := func(name string) uint64 {
			v, _ := strconv.ParseUint(strings.TrimSpace(sys.ReadText(filepath.Join(dev, name))), 0, 64)
			return v
		}
		d := Device{Render: "/dev/dri/" + filepath.Base(n), Vendor: id("vendor"), Model: id("device"),
			VRAM: id("mem_info_vram_total"), Boot: id("boot_vga") == 1}
		if d.Vendor == 0 {
			continue
		}
		if l, err := os.Readlink(filepath.Join(dev, "driver")); err == nil {
			d.Driver = filepath.Base(l)
		}
		if p, err := filepath.EvalSymlinks(dev); err == nil {
			d.PCI = filepath.Base(p)
		}
		if cards, _ := filepath.Glob(filepath.Join(dev, "drm", "card[0-9]*")); len(cards) > 0 {
			d.Card = "/dev/dri/" + filepath.Base(cards[0])
		}
		out = append(out, d)
	}
	markDedicated(out)
	return out
}

// Intel Arc aparte (DG1, Alchemist y Battlemage); las demás de Intel van dentro del procesador.
func intelDiscrete(model uint64) bool {
	in := func(a, b uint64) bool { return model >= a && model <= b }
	return in(0x4905, 0x4909) || in(0x5690, 0x56cf) || in(0xe200, 0xe2ff)
}

// markDedicated decide cuáles son tarjetas aparte. NVIDIA y las Arc de Intel lo son siempre; una AMD lo es si convive
// con una de Intel (la integrada es la de Intel) o, entre dos AMD, la de más memoria propia (las integradas solo tienen
// la que les presta el sistema) o, a igualdad, la que no encendió la pantalla.
func markDedicated(ds []Device) {
	var amd []int
	intel := false
	for i := range ds {
		switch ds[i].Vendor {
		case 0x10de:
			ds[i].Dedicated = true
		case 0x8086:
			ds[i].Dedicated = intelDiscrete(ds[i].Model)
			intel = intel || !ds[i].Dedicated
		case 0x1002:
			amd = append(amd, i)
		}
	}
	nvidia := slices.ContainsFunc(ds, func(d Device) bool { return d.Vendor == 0x10de })
	switch {
	case len(amd) == 1:
		// Sola, o con una Intel integrada al lado: aparte. Con una NVIDIA y sin Intel: la integrada es la AMD.
		ds[amd[0]].Dedicated = intel || !nvidia
	case len(amd) > 1:
		best := amd[0]
		for _, i := range amd[1:] {
			if ds[i].VRAM > ds[best].VRAM || ds[i].VRAM == ds[best].VRAM && ds[best].Boot && !ds[i].Boot {
				best = i
			}
		}
		ds[best].Dedicated = true
	}
}

// Preferencias para las escenas (Ajustes → Wallpapers → Escenas → Gráfica).
const (
	PreferAuto       = "auto"      // la dedicada si el equipo tiene dos
	PreferIntegrated = "integrada" // la que elija Mesa (gasta menos batería)
)

// ForScenes es el nodo de dibujo con el que dibujar las escenas según la preferencia: el de la dedicada si el equipo
// tiene más de una gráfica y alguna lo es; "" = la que elija Mesa. WLSELECTOR_SCENE_GPU manda sobre la preferencia:
// «auto», «integrada» o un nodo (/dev/dri/renderD129).
func ForScenes(prefer string) string {
	if e := os.Getenv("WLSELECTOR_SCENE_GPU"); e != "" {
		prefer = e
	}
	if strings.HasPrefix(prefer, "/dev/dri/") {
		return prefer
	}
	if prefer == PreferIntegrated {
		return ""
	}
	d, ok := best(Devices())
	if !ok {
		return ""
	}
	return d.Render
}

// ScenesOnDedicated dice si las escenas se dibujan con una gráfica dedicada (según la preferencia, como ForScenes):
// la que se elige entre dos o, si solo hay una, que sea una tarjeta aparte. Una AMD sola puede ser la que va dentro
// del procesador (un APU): cuenta como dedicada solo con memoria propia de verdad (3 GiB o más).
func ScenesOnDedicated(prefer string) bool { return onDedicated(Devices(), ForScenes(prefer)) }

func onDedicated(ds []Device, node string) bool {
	if node != "" {
		return true
	}
	if len(ds) != 1 || !ds[0].Dedicated {
		return false
	}
	return ds[0].Vendor != 0x1002 || ds[0].VRAM >= 3<<30
}

// best es la dedicada con la que dibujar, si hay más de una gráfica. nouveau no: sin poder subir su velocidad, en
// las NVIDIA modernas va más lenta que la integrada.
func best(ds []Device) (Device, bool) {
	if len(ds) < 2 {
		return Device{}, false
	}
	var pick Device
	found := false
	for _, d := range ds {
		if !d.Dedicated || d.Driver == "nouveau" {
			continue
		}
		better := d.VRAM > pick.VRAM // entre dos, una NVIDIA; si no, la de más memoria
		if nv, pnv := d.Vendor == 0x10de, pick.Vendor == 0x10de; nv != pnv {
			better = nv
		}
		if !found || better {
			pick, found = d, true
		}
	}
	return pick, found
}
