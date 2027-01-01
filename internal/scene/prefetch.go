// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Copyright © 2026 Lost (LostXXI) — WLSelector — https://github.com/LostXXI/wlselector

package scene

import (
	"fmt"
	"runtime"
	"strings"
	"sync"

	"github.com/LostXXI/wlselector/internal/wepkg"
)

// Al abrir una escena, casi todo el tiempo hasta el primer fotograma se va en leer y descomprimir sus texturas (muchas
// son PNG dentro del .tex), una tras otra. prefetch las descomprime antes, a la vez en todos los núcleos, mientras el
// primer fotograma se va dibujando: texture() solo tiene que subirlas a la gráfica. Es a ciegas (una capa oculta
// también cuenta), así que gasta como mucho prefetchBudget de memoria a la vez: lo que no cabe se lee como siempre,
// cuando hace falta. Lo que no se usa en el primer fotograma se suelta después.

// prefetchBudget son los bytes de píxeles descomprimidos que pueden esperar a la vez a subirse.
var prefetchBudget = 768 << 20

// decoded es una textura leída y descomprimida fuera del hilo de la gráfica.
type decoded struct {
	done    chan struct{}
	skipped bool // no cupo en la memoria de la espera: se lee al usarla
	tx      *wepkg.Texture
	pix     []byte
	w, h    int
	ch      int
	err     error
	size    int
}

type prefetcher struct {
	mu     sync.Mutex
	used   int // bytes de lo descomprimido que aún no se subió
	budget int
	items  map[string]*decoded // solo lo toca el hilo de la gráfica (los que descomprimen reciben su *decoded)
}

// prefetchJob es una textura para descomprimir y dónde dejarla.
type prefetchJob struct {
	n texName
	d *decoded
}

// texName es una textura que pide la escena y el efecto en cuya carpeta buscarla.
type texName struct{ name, effect string }

// textureNames son las texturas que la escena puede pedir, en el orden en que se dibujan.
func (s *Scene) textureNames() []texName {
	var out []texName
	add := func(name, effect string) {
		if name != "" && name != "util/white" {
			out = append(out, texName{name, effect})
		}
	}
	for _, o := range s.objects {
		add(authorTexture(o.textureName), "")
		if o.material != nil {
			for _, t := range o.material.Textures {
				if t != nil {
					add(authorTexture(*t), "")
				}
			}
		}
		if p := o.particles; p != nil {
			add(p.texture, "")
			add(p.normal, "")
		}
		for _, e := range o.effects {
			if e.def == nil {
				continue
			}
			for i, mat := range e.def.materials {
				if mat == nil {
					continue
				}
				var vals passValues
				if i < len(e.passes) {
					vals = e.passes[i]
				}
				for _, n := range slotTextures(mat, vals) {
					if n != "previous" && !strings.HasPrefix(n, "_rt_") {
						add(n, e.name)
					}
				}
			}
		}
	}
	return out
}

// startPrefetch empieza a descomprimir las texturas de la escena.
func (r *renderer) startPrefetch() {
	names := r.s.textureNames()
	if len(names) == 0 {
		return
	}
	p := &prefetcher{items: map[string]*decoded{}, budget: prefetchBudget}
	var queue []prefetchJob
	for _, n := range names {
		key := n.effect + "|" + n.name
		if _, ok := p.items[key]; ok {
			continue
		}
		d := &decoded{done: make(chan struct{})}
		p.items[key] = d
		queue = append(queue, prefetchJob{n, d})
	}
	jobs := make(chan prefetchJob)
	workers := max(1, min(runtime.NumCPU(), 8, len(queue)))
	a := r.s.assets
	for range workers {
		go func() {
			for j := range jobs {
				p.decode(a, j.n, j.d)
			}
		}()
	}
	go func() {
		for _, j := range queue {
			jobs <- j
		}
		close(jobs)
	}()
	r.prefetch = p
}

func (p *prefetcher) decode(a *assets, n texName, d *decoded) {
	defer close(d.done)
	// Va en su propio hilo: una caída aquí cerraría el programa entero sin que nadie pusiera la vista previa (el fondo
	// se quedaba en negro). Así es un error de esa textura, como si no se pudiera leer.
	defer func() {
		if r := recover(); r != nil {
			d.tx, d.err = nil, fmt.Errorf("no se pudo descomprimir %s: %v", n.name, r)
		}
	}()
	data, err := a.read("materials/"+n.name+".tex", n.effect)
	if err != nil {
		d.err = err
		return
	}
	tx, err := wepkg.DecodeTex(data)
	if err != nil {
		d.err = err
		return
	}
	d.tx = tx
	if tx.Video() {
		return // los vídeos los abre texture() (ffmpeg)
	}
	size := max(tx.TexWidth, tx.ImageWidth, 1) * max(tx.TexHeight, tx.ImageHeight, 1) * 4
	p.mu.Lock()
	fits := p.used+size <= p.budget
	if fits {
		p.used += size
	}
	p.mu.Unlock()
	if !fits {
		d.skipped = true
		return
	}
	d.size = size
	d.pix, d.w, d.h, d.ch, d.err = tx.RGBA(0)
}

// take da la textura ya descomprimida (esperándola si aún se está descomprimiendo), o nil si hay que leerla.
func (p *prefetcher) take(key string) *decoded {
	if p == nil {
		return nil
	}
	d := p.items[key]
	if d == nil {
		return nil
	}
	<-d.done
	delete(p.items, key)
	p.mu.Lock()
	p.used -= d.size
	p.mu.Unlock()
	if d.skipped || d.err != nil || d.tx == nil {
		return nil
	}
	return d
}
