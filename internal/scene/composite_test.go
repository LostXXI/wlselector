package scene

import (
	"math"
	"testing"
)

func TestCompositeID(t *testing.T) {
	for name, want := range map[string]int{"_rt_imageLayerComposite_27_a": 27, "_rt_imageLayerComposite_3_b": 3, "_rt_imageLayerComposite_81": 81} {
		if id, ok := compositeID(name); !ok || id != want {
			t.Fatalf("%s: %d %v", name, id, ok)
		}
	}
	if _, ok := compositeID("_rt_imageLayerComposite_x_a"); ok {
		t.Fatal("sin número no es una capa")
	}
}

// La matriz que lleva el ratón a la capa: una capa que ocupa justo la pantalla, la identidad; una el doble de alta
// (una escena vertical en una pantalla apaisada), el borde de arriba de la pantalla cae a un cuarto de la capa.
func TestEffectProjection(t *testing.T) {
	apply := func(m [16]float32, x, y float64) (float64, float64) { // como mul(vec4(x, y, 0, 1), m) en el shader
		return float64(m[0])*x + float64(m[4])*y + float64(m[12]), float64(m[1])*x + float64(m[5])*y + float64(m[13])
	}
	near := func(a, b float64) bool { return math.Abs(a-b) < 1e-6 }
	if m := effectProjection(affine{1, 0, 0, 0, 1, 0}, true); m != identity {
		t.Fatal("capa a pantalla completa:", m)
	}
	tall := affine{1, 0, 0, 0, 2, 0} // nuestro rectángulo (y hacia abajo) a la pantalla (y hacia abajo)
	if x, y := apply(effectProjection(tall, true), 0, 1); !near(x, 0) || !near(y, 0.5) {
		t.Fatalf("arriba de la pantalla: %v,%v (la capa, y hacia arriba, a 0,5)", x, y)
	}
	if x, y := apply(effectProjection(tall, false), 0, 0.5); !near(x, 0) || !near(y, 1) {
		t.Fatalf("y al revés: %v,%v", x, y)
	}
	if effectProjection(affine{}, true) != identity {
		t.Fatal("sin tamaño: la identidad")
	}
}
