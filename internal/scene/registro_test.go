// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/dop251/goja"
)

// El script del LOG de las escenas Pixels, recortado (las listas y cómo las usa, tal cual).
const pixelsLog = `'use strict'

let lastToggleTime = Date.now();
let id = [
    "338213", "287798", "971321"
    ];

let task = [
    "Service Host: DNS Client",
    "Application Frame Host",
    "Runtime Broker"
    ];

export function update(value) {
    return id[id.length * Math.random() | 0] + " " + task[task.length * Math.random() | 0];
}`

// TestLinuxLog: las tareas de Windows se cambian por programas de verdad (leídos de un /proc falso), con sus números,
// y el script sigue siendo JavaScript válido aunque un nombre traiga comillas.
func TestLinuxLog(t *testing.T) {
	root := t.TempDir()
	add := func(pid int, comm, cmdline string) {
		d := filepath.Join(root, strconv.Itoa(pid))
		os.MkdirAll(d, 0o755)
		os.WriteFile(filepath.Join(d, "comm"), []byte(comm+"\n"), 0o644)
		os.WriteFile(filepath.Join(d, "cmdline"), []byte(cmdline), 0o644)
	}
	add(1, "runit", "runit\x00")
	add(2, "kthreadd", "") // hilo del núcleo: no cuenta
	add(310, "wayfire", "wayfire\x00")
	add(311, "waybar", "waybar\x00")
	add(312, "waybar", "waybar\x00") // repetido: una vez
	add(400, `pipe"wire`, "pipewire\x00")
	add(401, "dbus-daemon", "dbus-daemon\x00")
	add(402, "foot", "foot\x00")
	names, pids := processes(root, 20)
	if strings.Join(names, ",") != `runit,wayfire,waybar,pipe"wire,dbus-daemon,foot` || strings.Join(pids, ",") != "1,310,311,400,401,402" {
		t.Fatalf("programas: %v %v", names, pids)
	}
	if few, _ := processes(root, 3); strings.Join(few, ",") != "runit,waybar,dbus-daemon" {
		t.Fatalf("repartidos: %v", few)
	}
	got := withLists(pixelsLog, names, pids)
	if strings.Contains(got, "Service Host") || !strings.Contains(got, `"wayfire"`) || !strings.Contains(got, `"310"`) {
		t.Fatalf("no cambió las listas:\n%s", got)
	}
	vm := goja.New()
	if _, err := vm.RunString(strings.Replace(strings.Replace(got, "export function", "function", 1), "'use strict'", "", 1) +
		"\n;update('')"); err != nil {
		t.Fatalf("el script ya no es válido: %v\n%s", err, got)
	}
	// otro script, o sin programas: tal cual
	if withLists("let x = 1;", names, pids) != "let x = 1;" || withLists(pixelsLog, nil, nil) != pixelsLog {
		t.Fatal("cambió lo que no debía")
	}
}
