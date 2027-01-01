// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package wepkg

import (
	"bytes"
	"encoding/binary"
	"hash/crc32"
	"testing"
)

// Una textura con un PNG dentro cuya cabecera dice 65000×65000: no se intenta descomprimir (pediría ~16 GB).
func TestHugeEmbeddedImageIsRefused(t *testing.T) {
	var png bytes.Buffer
	png.WriteString("\x89PNG\r\n\x1a\n")
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[0:], 65000)
	binary.BigEndian.PutUint32(ihdr[4:], 65000)
	ihdr[8], ihdr[9] = 8, 6 // 8 bits, RGBA
	binary.Write(&png, binary.BigEndian, uint32(len(ihdr)))
	chunk := append([]byte("IHDR"), ihdr...)
	png.Write(chunk)
	binary.Write(&png, binary.BigEndian, crc32.ChecksumIEEE(chunk))
	tex := &Texture{FileFormat: 0, Images: [][]Mip{{{Width: 65000, Height: 65000, Data: png.Bytes()}}}}
	if _, _, _, _, err := tex.RGBA(0); err == nil {
		t.Fatal("se aceptó una imagen de 65000×65000")
	}
}
