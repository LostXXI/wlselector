// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"sync"
)

// El «LOG» de las escenas Pixels (y sus copias): una ventana que va apuntando tareas de Windows («Service Host: DNS
// Client», «Runtime Broker»…) con números al azar, sacados de dos listas fijas de su script. En Linux no pinta nada
// (issue #30): WLSelector cambia esas listas por los programas que corren en el equipo y sus números de proceso, así
// el registro simula el de este sistema (runit o systemd, Wayfire o Plasma…). Se mira una vez, al cargar la escena.

// windowsLog es lo que solo trae ese script: su lista de tareas empieza por estas.
const windowsLog = `"Service Host: DNS Client"`

// logLists son las dos listas del script: «let id = […];» y «let task = […];».
var logLists = regexp.MustCompile(`(?s)let (id|task) = \[.*?\];`)

// logSize es cuántos programas van en la lista (las del script traen 20).
const logSize = 20

var (
	logOnce  sync.Once
	logNames []string
	logPIDs  []string
)

// linuxLog da el código del script con las listas de Linux, si es el del LOG; si no, tal cual.
func linuxLog(src string) string {
	if !strings.Contains(src, windowsLog) {
		return src
	}
	logOnce.Do(func() { logNames, logPIDs = processes("/proc", logSize) })
	return withLists(src, logNames, logPIDs)
}

// withLists cambia las dos listas por estas. Con pocos programas (no se pudo leer /proc), se queda como está.
func withLists(src string, names, pids []string) string {
	if len(names) < 5 || len(names) != len(pids) || len(logLists.FindAllString(src, -1)) != 2 {
		return src
	}
	return logLists.ReplaceAllStringFunc(src, func(m string) string {
		which := logLists.FindStringSubmatch(m)[1]
		list := pids
		if which == "task" {
			list = names
		}
		js, _ := json.Marshal(list) // un literal de JavaScript válido (con sus comillas escapadas)
		return "let " + which + " = " + string(js) + ";"
	})
}

// processes son hasta n programas distintos que corren en el equipo (no los hilos del núcleo, que no tienen línea de
// órdenes) y el número de proceso de cada uno, repartidos entre todos (no solo los primeros que arrancaron).
func processes(root string, n int) (names, pids []string) {
	dirs, _ := filepath.Glob(filepath.Join(root, "[0-9]*"))
	type proc struct {
		pid  int
		name string
	}
	var all []proc
	seen := map[string]bool{}
	for _, d := range dirs {
		pid, err := strconv.Atoi(filepath.Base(d))
		if err != nil {
			continue
		}
		if cmd, err := os.ReadFile(filepath.Join(d, "cmdline")); err != nil || len(cmd) == 0 {
			continue
		}
		comm, err := os.ReadFile(filepath.Join(d, "comm"))
		name := strings.TrimSpace(string(comm))
		if err != nil || name == "" || seen[name] {
			continue
		}
		seen[name] = true
		all = append(all, proc{pid, name})
	}
	sort.Slice(all, func(i, j int) bool { return all[i].pid < all[j].pid })
	if len(all) > n {
		picked := make([]proc, 0, n)
		for i := 0; i < n; i++ {
			picked = append(picked, all[i*len(all)/n])
		}
		all = picked
	}
	for _, p := range all {
		names = append(names, p.name)
		pids = append(pids, strconv.Itoa(p.pid))
	}
	return names, pids
}
