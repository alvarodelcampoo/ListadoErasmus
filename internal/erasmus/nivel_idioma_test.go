package erasmus

import (
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestBonificacionSobre(t *testing.T) {
	t.Parallel()
	casos := map[string]struct {
		mio, pedido NivelIdioma
		esperada    float64
	}{
		"con el mismo nivel que pide no suma":     {NivelB1, NivelB1, sinBonificacion},
		"con un B2 donde piden B1 suma lo del B2": {NivelB2, NivelB1, bonificacionDeNivel[NivelB2]},
		"con un C1 donde piden B2 suma lo del C1": {NivelC1, NivelB2, bonificacionDeNivel[NivelC1]},
		"con un C2 donde piden B1 suma lo del C2": {NivelC2, NivelB1, bonificacionDeNivel[NivelC2]},
		"con menos nivel del que pide no suma":    {NivelB1, NivelB2, sinBonificacion},
		"si no piden nivel suma lo de mi nivel":   {NivelB2, SinNivel, bonificacionDeNivel[NivelB2]},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(caso.esperada, caso.mio.bonificacionSobre(caso.pedido), aproximado); diff != "" {
				t.Errorf("bonificación (-esperada +obtenida):\n%s", diff)
			}
		})
	}
}

func TestBonificacionDeNivel(t *testing.T) {
	t.Parallel()
	bonificacionEsperada := map[NivelIdioma]float64{NivelB1: 0.5, NivelB2: 1, NivelC1: 1.5, NivelC2: 2}
	if diff := cmp.Diff(bonificacionEsperada, bonificacionDeNivel); diff != "" {
		t.Errorf("bonificación de cada nivel (-esperada +obtenida):\n%s", diff)
	}
}
