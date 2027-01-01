// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package sys

import (
	"os/exec"
	"strconv"
	"strings"
	"testing"
	"time"
)

// KillTree mata también a los nietos: un script que lanza un programa que a su vez lanza otro (como steamcmd.sh).
func TestKillTree(t *testing.T) {
	c := exec.Command("sh", "-c", `sh -c 'sleep 60 & echo $!; wait' & wait`)
	out, _ := c.StdoutPipe()
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 32)
	n, _ := out.Read(buf) // el pid del «sleep», el nieto
	grandchild, err := strconv.Atoi(strings.TrimSpace(string(buf[:n])))
	if err != nil {
		t.Fatal(string(buf[:n]))
	}
	if err := KillTree(c.Process.Pid); err != nil {
		t.Fatal(err)
	}
	c.Wait()
	// Un proceso muerto puede quedar un momento como zombi hasta que lo recoja su nuevo padre.
	gone := WaitFor(40, 50*time.Millisecond, func() bool {
		stat := ReadText("/proc/" + strconv.Itoa(grandchild) + "/stat")
		f := strings.Fields(stat[strings.LastIndexByte(stat, ')')+1:])
		return len(f) == 0 || f[0] == "Z"
	})
	if !gone {
		t.Fatal("el nieto sigue vivo")
	}
}
