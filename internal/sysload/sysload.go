// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

// Package sysload mide lo que trabaja el equipo (procesador, RAM y gráfica), para los paneles de las escenas que lo
// muestran. Wallpaper Engine no se lo da a los scripts; WLSelector sí (ver scene.parches).
package sysload

import (
	"bytes"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/LostXXI/wlselector/internal/gpu"
	"github.com/LostXXI/wlselector/internal/sys"
	"github.com/ebitengine/purego"
)

// Every es cada cuánto se mide.
const Every = 2 * time.Second

// Sampler mide en otro hilo, cada Every. Values se puede llamar desde cualquiera.
type Sampler struct {
	cpu, gpu, ram atomic.Int32 // en %; −1: no se sabe (aún, o el equipo no lo dice)
	stop          chan struct{}
	once          sync.Once
}

// Start empieza a medir. node es el nodo de dibujo de la gráfica que cuenta (/dev/dri/renderD129); "" = la que
// encendió la pantalla.
func Start(node string) *Sampler {
	s := &Sampler{stop: make(chan struct{})}
	for _, v := range []*atomic.Int32{&s.cpu, &s.gpu, &s.ram} {
		v.Store(-1)
	}
	go s.run(node)
	return s
}

// Values son el procesador, la gráfica y la RAM, en % (−1: no se sabe).
func (s *Sampler) Values() (cpu, gpu, ram int) {
	if s == nil {
		return -1, -1, -1
	}
	return int(s.cpu.Load()), int(s.gpu.Load()), int(s.ram.Load())
}

// Stop deja de medir.
func (s *Sampler) Stop() {
	if s != nil {
		s.once.Do(func() { close(s.stop) })
	}
}

func (s *Sampler) run(node string) {
	busy := gpuMeter(node)
	var cpuWas cpuTimes
	tick := time.NewTicker(Every)
	defer tick.Stop()
	for {
		if c, ok := readCPU(); ok {
			if cpuWas.total > 0 && c.total > cpuWas.total {
				s.cpu.Store(int32(pct(float64(c.busy-cpuWas.busy) / float64(c.total-cpuWas.total))))
			}
			cpuWas = c
		}
		if r, ok := readRAM(); ok {
			s.ram.Store(int32(pct(r)))
		}
		if busy != nil {
			if g, ok := busy(); ok {
				s.gpu.Store(int32(pct(g)))
			}
		}
		select {
		case <-s.stop:
			return
		case <-tick.C:
		}
	}
}

func pct(f float64) int { return int(max(0, min(100, f*100+0.5))) }

type cpuTimes struct{ busy, total uint64 }

// readCPU lee lo que lleva trabajado el procesador (la primera línea de /proc/stat).
func readCPU() (cpuTimes, bool) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuTimes{}, false
	}
	line, _, _ := bytes.Cut(b, []byte("\n"))
	f := strings.Fields(string(line))
	if len(f) < 5 || f[0] != "cpu" {
		return cpuTimes{}, false
	}
	var t cpuTimes
	for i, v := range f[1:] {
		n, _ := strconv.ParseUint(v, 10, 64)
		t.total += n
		if i != 3 && i != 4 { // idle e iowait: esperando
			t.busy += n
		}
	}
	return t, true
}

// readRAM es la parte de la memoria en uso (lo que no está disponible), de 0 a 1.
func readRAM() (float64, bool) {
	b, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return 0, false
	}
	var total, avail float64
	for l := range strings.SplitSeq(string(b), "\n") {
		f := strings.Fields(l)
		if len(f) < 2 {
			continue
		}
		n, _ := strconv.ParseFloat(f[1], 64)
		switch f[0] {
		case "MemTotal:":
			total = n
		case "MemAvailable:":
			avail = n
		}
	}
	if total <= 0 {
		return 0, false
	}
	return (total - avail) / total, true
}

// gpuMeter da cómo medir la gráfica: lo que dice ella (AMD), NVML (NVIDIA) o el tiempo de dibujo de los programas
// (Intel y las demás). nil si no hay gráfica.
func gpuMeter(node string) func() (float64, bool) {
	ds := gpu.Devices()
	var d gpu.Device
	for _, c := range ds {
		if (node != "" && c.Render == node) || (node == "" && c.Boot) {
			d = c
		}
	}
	if d.Render == "" && len(ds) > 0 {
		d = ds[0]
	}
	switch {
	case d.Render == "":
		return nil
	case d.Driver == "amdgpu":
		file := filepath.Join("/sys/class/drm", filepath.Base(d.Render), "device", "gpu_busy_percent")
		return func() (float64, bool) {
			n, err := strconv.ParseFloat(strings.TrimSpace(sys.ReadText(file)), 64)
			return n / 100, err == nil
		}
	case d.Driver == "nvidia":
		return nvidiaMeter(d.PCI)
	}
	var was uint64
	var at time.Time
	return func() (float64, bool) {
		ns, ok := gpu.DeviceTime(d.PCI)
		now := time.Now()
		defer func() { was, at = ns, now }()
		if !ok || at.IsZero() || ns < was {
			return 0, false
		}
		return float64(ns-was) / float64(now.Sub(at).Nanoseconds()), true
	}
}

// nvidiaMeter pregunta a NVML (la biblioteca del controlador de NVIDIA) lo que trabaja la gráfica pci.
func nvidiaMeter(pci string) func() (float64, bool) {
	lib, err := purego.Dlopen("libnvidia-ml.so.1", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return nil
	}
	var initNVML func() int32
	var byPCI func(string, *uintptr) int32
	var rates func(uintptr, *[2]uint32) int32
	for name, fn := range map[string]any{"nvmlInit_v2": &initNVML, "nvmlDeviceGetHandleByPciBusId_v2": &byPCI,
		"nvmlDeviceGetUtilizationRates": &rates} {
		if _, err := purego.Dlsym(lib, name); err != nil {
			return nil
		}
		purego.RegisterLibFunc(fn, lib, name)
	}
	var dev uintptr
	if initNVML() != 0 || byPCI(pci, &dev) != 0 {
		return nil
	}
	return func() (float64, bool) {
		var u [2]uint32 // gpu, memoria
		if rates(dev, &u) != 0 {
			return 0, false
		}
		return float64(u[0]) / 100, true
	}
}
