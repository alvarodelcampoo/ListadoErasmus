package erasmus

import (
	"testing"

	"github.com/stretchr/testify/assert"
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
			assert.Equal(t, caso.esperada, caso.mio.bonificacionSobre(caso.pedido))
		})
	}
}

func TestBonificacionVariosIdiomas(t *testing.T) {
	t.Parallel()
	lausanne := NivelesIdioma{Frances: NivelB1, Ingles: NivelB2}
	lyon := NivelesIdioma{Frances: NivelB1}
	bari := NivelesIdioma{}
	casos := map[string]struct {
		mios, pedidos NivelesIdioma
		esperada      float64
	}{
		"si cumplo los dos y supero los dos suma los dos": {NivelesIdioma{Frances: NivelB2, Ingles: NivelC1}, lausanne, bonificacionDeNivel[NivelB2] + bonificacionDeNivel[NivelC1]},
		"si cumplo los dos y supero uno solo suma ese":    {NivelesIdioma{Frances: NivelB1, Ingles: NivelC1}, lausanne, bonificacionDeNivel[NivelC1]},
		"si supero uno y no llego al otro solo suma ese":  {NivelesIdioma{Frances: NivelB2, Ingles: NivelB1}, lausanne, bonificacionDeNivel[NivelB2]},
		"si cumplo los dos justos no suma":                {NivelesIdioma{Frances: NivelB1, Ingles: NivelB2}, lausanne, sinBonificacion},
		"sin idiomas no suma":                             {NivelesIdioma{}, lausanne, sinBonificacion},
		"un idioma que no piden también suma":             {NivelesIdioma{Frances: NivelC1, Ingles: NivelB2}, lyon, bonificacionDeNivel[NivelC1] + bonificacionDeNivel[NivelB2]},
		"si no piden ninguno suman todos los míos":        {NivelesIdioma{Frances: NivelB2, Ingles: NivelC1}, bari, bonificacionDeNivel[NivelB2] + bonificacionDeNivel[NivelC1]},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, caso.esperada, caso.mios.bonificacionTotalSobre(caso.pedidos))
		})
	}
}
