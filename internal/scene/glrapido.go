// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"unsafe"

	"github.com/ebitengine/purego"
)

// fastGL cambia las funciones de OpenGL que se llaman en cada capa de cada fotograma por llamadas directas
// (purego.SyscallN): las de purego.RegisterFunc preparan los argumentos con reflexión en cada llamada, y en una
// escena con muchas capas eso era casi una quinta parte del procesador. Las que llevan números con decimales van por
// su variante con puntero (glUniform4fv…), con los valores en un búfer propio: OpenGL se usa desde un solo hilo (el
// que dibuja queda fijo). Si falta alguna, se queda la de siempre.
func fastGL(lib uintptr) {
	sym := func(name string) uintptr {
		p, err := purego.Dlsym(lib, name)
		if err != nil {
			return 0
		}
		return p
	}
	one := func(dst *func(uint32), name string) {
		if p := sym(name); p != 0 {
			*dst = func(a uint32) { purego.SyscallN(p, uintptr(a)) }
		}
	}
	two := func(dst *func(a, b uint32), name string) {
		if p := sym(name); p != 0 {
			*dst = func(a, b uint32) { purego.SyscallN(p, uintptr(a), uintptr(b)) }
		}
	}
	rect := func(dst *func(x, y, w, h int32), name string) {
		if p := sym(name); p != 0 {
			*dst = func(x, y, w, h int32) { purego.SyscallN(p, uintptr(x), uintptr(y), uintptr(w), uintptr(h)) }
		}
	}
	one(&gl.UseProgram, "glUseProgram")
	one(&gl.EnableVertexAttribArray, "glEnableVertexAttribArray")
	one(&gl.DisableVertexAttribArray, "glDisableVertexAttribArray")
	one(&gl.ActiveTexture, "glActiveTexture")
	one(&gl.Clear, "glClear")
	one(&gl.Enable, "glEnable")
	one(&gl.Disable, "glDisable")
	two(&gl.BindTexture, "glBindTexture")
	two(&gl.BindFramebuffer, "glBindFramebuffer")
	two(&gl.BindBuffer, "glBindBuffer")
	rect(&gl.Viewport, "glViewport")
	rect(&gl.Scissor, "glScissor")
	if p := sym("glBlendFuncSeparate"); p != 0 {
		gl.BlendFuncSeparate = func(a, b, c, d uint32) { purego.SyscallN(p, uintptr(a), uintptr(b), uintptr(c), uintptr(d)) }
	}
	if p := sym("glDrawArrays"); p != 0 {
		gl.DrawArrays = func(mode uint32, first, count int32) {
			purego.SyscallN(p, uintptr(mode), uintptr(first), uintptr(count))
		}
	}
	if p := sym("glDrawElements"); p != 0 {
		gl.DrawElements = func(mode uint32, count int32, typ uint32, offset uintptr) {
			purego.SyscallN(p, uintptr(mode), uintptr(count), uintptr(typ), offset)
		}
	}
	if p := sym("glVertexAttribPointer"); p != 0 {
		gl.VertexAttribPointer = func(i uint32, size int32, typ uint32, norm uint8, stride int32, ptr unsafe.Pointer) {
			purego.SyscallN(p, uintptr(i), uintptr(size), uintptr(typ), uintptr(norm), uintptr(stride), uintptr(ptr))
		}
	}
	if p := sym("glUniform1i"); p != 0 {
		gl.Uniform1i = func(l, v int32) { purego.SyscallN(p, uintptr(l), uintptr(v)) }
	}
	if p := sym("glUniform1fv"); p != 0 {
		gl.Uniform1fv = func(l, n int32, v *float32) { purego.SyscallN(p, uintptr(l), uintptr(n), uintptr(unsafe.Pointer(v))) }
		gl.Uniform1f = func(l int32, a float32) {
			uniformBuf[0] = a
			purego.SyscallN(p, uintptr(l), 1, uintptr(unsafe.Pointer(&uniformBuf[0])))
		}
	}
	if p := sym("glUniform2fv"); p != 0 {
		gl.Uniform2f = func(l int32, a, b float32) {
			uniformBuf[0], uniformBuf[1] = a, b
			purego.SyscallN(p, uintptr(l), 1, uintptr(unsafe.Pointer(&uniformBuf[0])))
		}
	}
	if p := sym("glUniform3fv"); p != 0 {
		gl.Uniform3f = func(l int32, a, b, c float32) {
			uniformBuf[0], uniformBuf[1], uniformBuf[2] = a, b, c
			purego.SyscallN(p, uintptr(l), 1, uintptr(unsafe.Pointer(&uniformBuf[0])))
		}
	}
	if p := sym("glUniform4fv"); p != 0 {
		gl.Uniform4f = func(l int32, a, b, c, d float32) {
			uniformBuf[0], uniformBuf[1], uniformBuf[2], uniformBuf[3] = a, b, c, d
			purego.SyscallN(p, uintptr(l), 1, uintptr(unsafe.Pointer(&uniformBuf[0])))
		}
	}
	if p := sym("glUniformMatrix4fv"); p != 0 {
		gl.UniformMatrix4fv = func(l, n int32, transpose uint8, v *float32) {
			purego.SyscallN(p, uintptr(l), uintptr(n), uintptr(transpose), uintptr(unsafe.Pointer(v)))
		}
	}
}

// uniformBuf son los valores de la variable que se está poniendo (ver fastGL): una variable global no se mueve.
var uniformBuf [4]float32
