// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package games

import (
	"sync"

	"github.com/godbus/dbus/v5"
)

// GameMode pregunta a GameMode (Feral) cuántos programas tiene apuntados: los juegos que lo usan se apuntan al
// empezar. 0 si no está o no contesta. Se conecta al bus de la sesión la primera vez.
func GameMode() func() int {
	var (
		once sync.Once
		conn *dbus.Conn
	)
	return func() int {
		once.Do(func() { conn, _ = dbus.ConnectSessionBus() })
		if conn == nil {
			return 0
		}
		var has bool
		if conn.BusObject().Call("org.freedesktop.DBus.NameHasOwner", 0, "com.feralinteractive.GameMode").Store(&has) != nil || !has {
			return 0
		}
		v, err := conn.Object("com.feralinteractive.GameMode", "/com/feralinteractive/GameMode").
			GetProperty("com.feralinteractive.GameMode.ClientCount")
		if err != nil {
			return 0
		}
		n, _ := v.Value().(int32)
		return int(n)
	}
}
