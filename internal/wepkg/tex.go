// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package wepkg

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/gif" // imágenes incrustadas en las texturas
	_ "image/jpeg"
	_ "image/png"
	"strings"
)

// Format es cómo están guardados los píxeles de una textura.
type Format int32

const (
	RGBA8888 Format = 0 // 4 bytes por píxel
	DXT5     Format = 4 // comprimidas por bloques de 4×4
	DXT3     Format = 6
	DXT1     Format = 7
	RG88     Format = 8 // 2 canales (máscaras de dos valores)
	R8       Format = 9 // 1 canal (máscaras)
)

// Banderas de una textura.
const (
	NoInterpolation = 1  // píxeles nítidos (sin suavizar)
	ClampUVs        = 2  // no se repite en los bordes
	IsGIF           = 4  // hoja de sprites con fotogramas
	IsVideo         = 32 // trae un MP4
)

// Texture es una textura .tex.
type Texture struct {
	Format                  Format
	Flags                   int32
	TexWidth, TexHeight     int // tamaño de la textura (potencia de dos, a veces)
	ImageWidth, ImageHeight int // parte que ocupa la imagen
	Container               string
	FileFormat              int32 // si las imágenes son archivos (FreeImage: 2 JPG, 13 PNG…); -1 si son píxeles
	Images                  [][]Mip
	Frames                  []Frame // si es una hoja de sprites (GIF)
	SheetWidth, SheetHeight int     // tamaño de cada fotograma en TEXS0003
}

// Mip es un nivel de detalle de una imagen, ya descomprimido de LZ4.
type Mip struct {
	Width, Height int
	Data          []byte
}

// Frame es un fotograma de una hoja de sprites: qué imagen, cuánto dura y qué rectángulo ocupa.
type Frame struct {
	Image                                int
	Seconds                              float32
	X, Y, Width, WidthY, HeightX, Height float32
}

// Interpolate dice si se suaviza al ampliar. Clamp, si los bordes no se repiten.
func (t *Texture) Interpolate() bool { return t.Flags&NoInterpolation == 0 }
func (t *Texture) Clamp() bool       { return t.Flags&ClampUVs != 0 }
func (t *Texture) Video() bool       { return t.Flags&IsVideo != 0 }

// DecodeTex lee una textura .tex.
func DecodeTex(data []byte) (*Texture, error) {
	r := &reader{r: bytes.NewReader(data)}
	if m := r.cstring(16); m != "TEXV0005" {
		return nil, fmt.Errorf("no es una textura de Wallpaper Engine (%q)", m)
	}
	if m := r.cstring(16); m != "TEXI0001" {
		return nil, fmt.Errorf("textura de una versión desconocida (%q)", m)
	}
	t := &Texture{FileFormat: -1}
	t.Format, t.Flags = Format(r.int32()), r.int32()
	t.TexWidth, t.TexHeight = int(r.int32()), int(r.int32())
	t.ImageWidth, t.ImageHeight = int(r.int32()), int(r.int32())
	r.int32() // desconocido
	t.Container = r.cstring(16)
	count := r.int32()
	if r.err != nil {
		return nil, errors.New("textura dañada (cabecera)")
	}
	version := 0
	switch t.Container {
	case "TEXB0001":
		version = 1
	case "TEXB0002":
		version = 2
	case "TEXB0003":
		version = 3
		t.FileFormat = r.int32()
	case "TEXB0004":
		version = 4
		t.FileFormat = r.int32()
		if r.int32() == 0 { // no es un MP4: se lee como la versión 3
			version = 3
		}
	default:
		return nil, fmt.Errorf("contenedor de textura desconocido (%q)", t.Container)
	}
	if count < 0 || count > 4096 || t.TexWidth < 0 || t.TexHeight < 0 || t.TexWidth > maxSide || t.TexHeight > maxSide {
		return nil, errors.New("textura dañada (tamaños)")
	}
	for range count {
		mips := r.int32()
		if mips < 0 || mips > 32 {
			return nil, errors.New("textura dañada (mipmaps)")
		}
		var list []Mip
		for range mips {
			m, err := readMip(r, version)
			if err != nil {
				return nil, err
			}
			list = append(list, m)
		}
		t.Images = append(t.Images, list)
	}
	if r.err != nil {
		return nil, errors.New("textura dañada (imágenes)")
	}
	if t.Flags&IsGIF != 0 {
		if err := readFrames(r, t); err != nil {
			return nil, err
		}
	}
	return t, nil
}

func readMip(r *reader, version int) (Mip, error) {
	if version == 4 { // MP4: unos valores fijos y una condición en JSON antes del tamaño
		if r.int32() != 1 || r.int32() != 2 {
			return Mip{}, errors.New("textura de vídeo desconocida")
		}
		r.cstring(1 << 16)
		if r.int32() != 1 {
			return Mip{}, errors.New("textura de vídeo desconocida")
		}
	}
	m := Mip{Width: int(r.int32()), Height: int(r.int32())}
	if m.Width < 0 || m.Height < 0 || m.Width > maxSide || m.Height > maxSide {
		return Mip{}, errors.New("textura dañada (tamaño)")
	}
	lz4, size := false, int32(0)
	if version >= 2 {
		lz4, size = r.int32() == 1, r.int32()
	}
	n := r.int32()
	if n < 0 || n > 1<<30 {
		return Mip{}, errors.New("textura dañada (bytes)")
	}
	m.Data = r.bytes(int(n))
	if r.err != nil {
		return Mip{}, errors.New("textura dañada (datos)")
	}
	if lz4 {
		var err error
		if m.Data, err = lz4Block(m.Data, int(size)); err != nil {
			return Mip{}, err
		}
	}
	return m, nil
}

func readFrames(r *reader, t *Texture) error {
	magic := r.cstring(16)
	n := r.int32()
	if magic == "TEXS0003" {
		t.SheetWidth, t.SheetHeight = int(r.int32()), int(r.int32())
	}
	if r.err != nil || n < 0 || n > 100000 || !strings.HasPrefix(magic, "TEXS000") {
		return errors.New("textura animada dañada")
	}
	for range n {
		f := Frame{Image: int(r.int32()), Seconds: r.float32()}
		if magic == "TEXS0001" { // enteros
			f.X, f.Y, f.Width, f.WidthY = float32(r.int32()), float32(r.int32()), float32(r.int32()), float32(r.int32())
			f.HeightX, f.Height = float32(r.int32()), float32(r.int32())
		} else {
			f.X, f.Y, f.Width, f.WidthY = r.float32(), r.float32(), r.float32(), r.float32()
			f.HeightX, f.Height = r.float32(), r.float32()
		}
		t.Frames = append(t.Frames, f)
	}
	if r.err != nil {
		return errors.New("textura animada dañada")
	}
	return nil
}

// RGBA da la imagen n (su mipmap más grande) como píxeles RGBA de 8 bits, tal como hay que subirla a la gráfica si no
// se usa la compresión DXT. Las máscaras de 1 y 2 canales se devuelven tal cual (R8 / RG88): channels dice cuántos.
func (t *Texture) RGBA(n int) (pix []byte, width, height, channels int, err error) {
	if n >= len(t.Images) || len(t.Images[n]) == 0 {
		return nil, 0, 0, 0, errors.New("la textura no tiene esa imagen")
	}
	m := t.Images[n][0]
	if t.FileFormat >= 0 { // un PNG, JPG… dentro
		// primero su tamaño: una cabecera que diga 65000×65000 pediría gigas de memoria (una trampa, no una imagen)
		if c, _, err := image.DecodeConfig(bytes.NewReader(m.Data)); err == nil && c.Width*c.Height > maxPixels {
			return nil, 0, 0, 0, fmt.Errorf("imagen de la textura demasiado grande (%d×%d)", c.Width, c.Height)
		}
		img, _, err := image.Decode(bytes.NewReader(m.Data))
		if err != nil {
			return nil, 0, 0, 0, fmt.Errorf("imagen de la textura: %w", err)
		}
		b := img.Bounds()
		return toNRGBA(img), b.Dx(), b.Dy(), 4, nil
	}
	switch t.Format {
	case RGBA8888:
		return m.Data, m.Width, m.Height, 4, checkSize(m, 4)
	case RG88:
		return m.Data, m.Width, m.Height, 2, checkSize(m, 2)
	case R8:
		return m.Data, m.Width, m.Height, 1, checkSize(m, 1)
	case DXT1, DXT3, DXT5:
		pix, err := decodeDXT(t.Format, m)
		return pix, m.Width, m.Height, 4, err
	}
	return nil, 0, 0, 0, fmt.Errorf("formato de textura desconocido (%d)", t.Format)
}

// toNRGBA da los píxeles RGBA sin premultiplicar de la imagen. Los tipos que dan PNG y JPG van sin image/draw, que
// para NRGBA pasa píxel a píxel por colores de 16 bits (era casi un tercio de lo que tarda en abrirse una escena).
func toNRGBA(img image.Image) []byte {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	switch m := img.(type) {
	case *image.NRGBA:
		if m.Stride == w*4 && len(m.Pix) == w*h*4 {
			return m.Pix
		}
		out := make([]byte, w*h*4)
		for y := range h {
			copy(out[y*w*4:(y+1)*w*4], m.Pix[m.PixOffset(b.Min.X, b.Min.Y+y):])
		}
		return out
	case *image.RGBA: // PNG sin transparencia (todo opaco: premultiplicar no cambia nada)
		opaque := true
		for y := b.Min.Y; y < b.Max.Y && opaque; y++ {
			row := m.Pix[m.PixOffset(b.Min.X, y):][:w*4]
			for i := 3; i < len(row); i += 4 {
				if row[i] != 255 {
					opaque = false
					break
				}
			}
		}
		if opaque {
			out := make([]byte, w*h*4)
			for y := range h {
				copy(out[y*w*4:(y+1)*w*4], m.Pix[m.PixOffset(b.Min.X, b.Min.Y+y):])
			}
			return out
		}
	case *image.YCbCr, *image.Gray: // JPG y PNG en grises: siempre opacos; image/draw los pasa rápido a RGBA
		rgba := image.NewRGBA(image.Rect(0, 0, w, h))
		draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
		return rgba.Pix
	case *image.Paletted: // PNG con paleta: cada color, una vez
		var lut [256][4]byte
		for i, c := range m.Palette {
			n := color.NRGBAModel.Convert(c).(color.NRGBA)
			lut[i] = [4]byte{n.R, n.G, n.B, n.A}
		}
		out := make([]byte, w*h*4)
		for y := range h {
			row := m.Pix[m.PixOffset(b.Min.X, b.Min.Y+y):][:w]
			for x, idx := range row {
				copy(out[(y*w+x)*4:], lut[idx][:])
			}
		}
		return out
	}
	rgba := image.NewNRGBA(image.Rect(0, 0, w, h))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	return rgba.Pix
}

// maxSide es el lado más grande que se acepta en una textura (el de las gráficas actuales).
const maxSide = 1 << 15

// maxPixels: los píxeles de la imagen más grande que se descomprime (8192×8192, unos 256 MB; un fondo 8K cabe).
const maxPixels = 1 << 26

func checkSize(m Mip, bpp int) error {
	if len(m.Data) < m.Width*m.Height*bpp {
		return errors.New("textura dañada (faltan píxeles)")
	}
	return nil
}

// ── DXT (S3TC) ──────────────────────────────────────────────────────────────

// decodeDXT descomprime DXT1/3/5 a RGBA. Las gráficas lo hacen solas; esto es por si alguna no puede.
func decodeDXT(f Format, m Mip) ([]byte, error) {
	block := 16
	if f == DXT1 {
		block = 8
	}
	bw, bh := (m.Width+3)/4, (m.Height+3)/4
	if len(m.Data) < bw*bh*block {
		return nil, errors.New("textura DXT dañada")
	}
	out := make([]byte, m.Width*m.Height*4)
	for by := range bh {
		for bx := range bw {
			px := dxtBlock(f, m.Data[(by*bw+bx)*block:])
			putBlock(out, m.Width, m.Height, bx, by, &px)
		}
	}
	return out, nil
}

// dxtBlock descomprime un bloque DXT: sus 4×4 píxeles en RGBA.
func dxtBlock(f Format, b []byte) (px [16][4]byte) {
	var alpha [16]byte
	colors := b
	switch f {
	case DXT3:
		for i := range 16 {
			alpha[i] = ((b[i/2] >> (4 * (i % 2))) & 15) * 17 // 4 bits por píxel
		}
		colors = b[8:]
	case DXT5:
		alpha = dxt5Alpha(b)
		colors = b[8:]
	}
	pal := dxtColors(colors, f == DXT1)
	bits := uint32(colors[4]) | uint32(colors[5])<<8 | uint32(colors[6])<<16 | uint32(colors[7])<<24
	for i := range 16 {
		px[i] = pal[(bits>>(2*i))&3]
		if f != DXT1 {
			px[i][3] = alpha[i]
		}
	}
	return px
}

// putBlock copia a la imagen (w×h, RGBA) los píxeles del bloque (bx, by), salvo los que se salen por el borde.
func putBlock(out []byte, w, h, bx, by int, px *[16][4]byte) {
	for i, c := range px {
		if x, y := bx*4+i%4, by*4+i/4; x < w && y < h {
			copy(out[(y*w+x)*4:], c[:])
		}
	}
}

func dxtColors(b []byte, dxt1 bool) [4][4]byte {
	c0, c1 := uint16(b[0])|uint16(b[1])<<8, uint16(b[2])|uint16(b[3])<<8
	rgb := func(c uint16) [4]int {
		return [4]int{int(c>>11&31) * 255 / 31, int(c>>5&63) * 255 / 63, int(c&31) * 255 / 31, 255}
	}
	a, b2 := rgb(c0), rgb(c1)
	var p [4][4]byte
	mix := func(x, y [4]int, wx, wy, d int) [4]byte {
		return [4]byte{byte((x[0]*wx + y[0]*wy) / d), byte((x[1]*wx + y[1]*wy) / d), byte((x[2]*wx + y[2]*wy) / d), 255}
	}
	p[0], p[1] = mix(a, b2, 1, 0, 1), mix(a, b2, 0, 1, 1)
	if c0 > c1 || !dxt1 {
		p[2], p[3] = mix(a, b2, 2, 1, 3), mix(a, b2, 1, 2, 3)
	} else {
		p[2], p[3] = mix(a, b2, 1, 1, 2), [4]byte{0, 0, 0, 0}
	}
	return p
}

func dxt5Alpha(b []byte) [16]byte {
	a0, a1 := int(b[0]), int(b[1])
	var pal [8]int
	pal[0], pal[1] = a0, a1
	if a0 > a1 {
		for i := 1; i <= 6; i++ {
			pal[i+1] = ((7-i)*a0 + i*a1) / 7
		}
	} else {
		for i := 1; i <= 4; i++ {
			pal[i+1] = ((5-i)*a0 + i*a1) / 5
		}
		pal[6], pal[7] = 0, 255
	}
	var bits uint64
	for i := range 6 {
		bits |= uint64(b[2+i]) << (8 * i)
	}
	var out [16]byte
	for i := range 16 {
		out[i] = byte(pal[(bits>>(3*i))&7])
	}
	return out
}
