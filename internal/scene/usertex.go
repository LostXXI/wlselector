// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"bytes"
	"image"
	"image/draw"
	"image/gif"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

// Imágenes propias del usuario: una propiedad «scenetexture» deja elegir la imagen de una capa (en «Pixels», las tres
// ventanas con GIF). El material la nombra en «usertextures» («customimageleft») y el valor de la propiedad es un
// archivo de la carpeta de la escena («files/gato.gif»): un preset del Workshop los trae en su carpeta «files». Sin
// archivo, se ve la imagen del autor. Vale una imagen (PNG, JPG…), un GIF animado o un vídeo (MP4, WebM…); los
// animados se reproducen en bucle con el mismo decodificador que los vídeos de las escenas.

// userPrefix marca una ranura de textura ligada a una propiedad: «$user:<propiedad>\n<imagen del autor>».
const userPrefix = "$user:"

// maxUserFile es el tamaño máximo de un archivo propio (un vídeo de fondo de una ventana no necesita más).
const maxUserFile = 256 << 20

// userFile da la ruta del archivo que eligió el usuario para esa propiedad, o "" si no hay (o no es válido). Solo vale un
// archivo dentro de la carpeta de la escena, también tras seguir los enlaces.
func (s *Scene) userFile(prop string) string {
	v, _ := s.Values[prop].(string)
	rel, ok := safe(strings.TrimSpace(v))
	if !ok || rel == "." || s.assets == nil || s.assets.dir == "" {
		return ""
	}
	dir, err := filepath.EvalSymlinks(s.assets.dir)
	if err != nil {
		return ""
	}
	file, err := filepath.EvalSymlinks(filepath.Join(dir, rel))
	if err != nil || !strings.HasPrefix(file, dir+string(filepath.Separator)) {
		return ""
	}
	st, err := os.Stat(file)
	if err != nil || !st.Mode().IsRegular() || st.Size() == 0 || st.Size() > maxUserFile {
		return ""
	}
	return file
}

// userTexture es la textura de una ranura ligada a una propiedad: el archivo del usuario o, sin él, la del autor.
func (r *renderer) userTexture(name, effect string) *texture {
	key := "|" + name
	if t, ok := r.textures[key]; ok {
		return t
	}
	r.textures[key] = nil
	prop, fallback, _ := strings.Cut(strings.TrimPrefix(name, userPrefix), "\n")
	var t *texture
	if file := r.s.userFile(prop); file != "" {
		t = r.fileTexture(file, key)
	}
	if t == nil && fallback != "" {
		t = r.texture(fallback, effect)
	}
	r.textures[key] = t
	return t
}

// fileTexture carga un archivo suelto: los animados (GIF de varios fotogramas, vídeos) como vídeo; las imágenes, tal
// cual. key es donde se guarda (los vídeos se ponen al día en cada fotograma, como los de dentro de la escena).
func (r *renderer) fileTexture(file, key string) *texture {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil
	}
	ext := strings.ToLower(filepath.Ext(file))
	var w, h float64
	animated := false
	switch ext {
	case ".gif":
		g, err := gif.DecodeAll(bytes.NewReader(data))
		if err != nil || len(g.Image) == 0 {
			return nil
		}
		w, h, animated = float64(g.Config.Width), float64(g.Config.Height), len(g.Image) > 1
	case ".mp4", ".webm", ".mkv", ".mov", ".m4v", ".avi":
		animated = true
		w, h = videoSize(file)
	}
	if animated {
		cached, err := videoFile(data) // la copia en la caché: la ligera se hace junto a ella, no en la carpeta del fondo
		if err != nil {
			return nil
		}
		v := r.openVideoFile(cached, w, h, true, true)
		if v == nil {
			r.s.missing("vídeos de las imágenes propias (falta ffmpeg)")
			return nil
		}
		r.videos[key] = v
		v.updateKeeping(r)
		return v.tex
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		img = decodeWithFFmpeg(file) // WebP, BMP…: formatos que Go no trae
	}
	if img == nil {
		return nil
	}
	b := img.Bounds()
	rgba := image.NewNRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(rgba, rgba.Bounds(), img, b.Min, draw.Src)
	iw, ih := b.Dx(), b.Dy()
	t := &texture{gl: upload(rgba.Pix, iw, ih, 4, true, true, true), channels: 4}
	t.res = [4]float32{float32(iw), float32(ih), float32(iw), float32(ih)}
	return t
}

// decodeWithFFmpeg lee el primer fotograma de una imagen con ffmpeg (nil si no puede).
func decodeWithFFmpeg(file string) image.Image {
	ff, err := exec.LookPath("ffmpeg")
	if err != nil {
		return nil
	}
	out, err := exec.Command(ff, "-nostdin", "-v", "error", "-i", file, "-frames:v", "1", "-f", "image2pipe", "-c:v", "png", "-").Output()
	if err != nil {
		return nil
	}
	img, _, err := image.Decode(bytes.NewReader(out))
	if err != nil {
		return nil
	}
	return img
}

// videoSize da el ancho y el alto de un vídeo (0 si no se sabe).
func videoSize(file string) (w, h float64) {
	probe, err := exec.LookPath("ffprobe")
	if err != nil {
		return 0, 0
	}
	out, _ := exec.Command(probe, "-v", "error", "-select_streams", "v:0", "-show_entries", "stream=width,height", "-of",
		"csv=p=0:s=x", file).Output()
	ws, hs, _ := strings.Cut(strings.TrimSpace(string(out)), "x")
	w, _ = strconv.ParseFloat(ws, 64)
	h, _ = strconv.ParseFloat(hs, 64)
	return w, h
}
