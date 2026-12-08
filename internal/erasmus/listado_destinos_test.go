package erasmus

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	rutaListado         = "../../datos/destinos.txt"
	numeroOrdenAachen   = 6
	numeroOrdenBari     = 23
	numeroOrdenLausanne = 44
	numeroOrdenLyon     = 70
)

func TestListadoDestinos(t *testing.T) {
	t.Parallel()
	listado, err := NewListadoDestinos(rutaListado)
	require.NoError(t, err)
	pruebas := map[string]func(*testing.T, ListadoDestinos){
		"idiomas que pide cada destino": probarIdiomasQuePideCadaDestino,
		"nota en cada destino":          probarNotaEnCadaDestino,
		"nota media fuera de rango":     probarNotaMediaFueraDeRango,
	}
	for nombre, probar := range pruebas {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			probar(t, listado)
		})
	}
}

func probarIdiomasQuePideCadaDestino(t *testing.T, listado ListadoDestinos) {
	casos := map[string]struct {
		numeroOrden int
		pedidos     NivelesIdioma
	}{
		"Aachen pide alemán e inglés":     {numeroOrdenAachen, NivelesIdioma{Aleman: NivelB1, Ingles: NivelB1}},
		"Bari no pide nivel en ninguno":   {numeroOrdenBari, NivelesIdioma{}},
		"Lausanne pide francés e inglés":  {numeroOrdenLausanne, NivelesIdioma{Frances: NivelB1, Ingles: NivelB2}},
		"Lyon solo pide nivel en francés": {numeroOrdenLyon, NivelesIdioma{Frances: NivelB1}},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, caso.pedidos, listado.destinos[caso.numeroOrden].idiomas)
		})
	}
}

func probarNotaEnCadaDestino(t *testing.T, listado ListadoDestinos) {
	const notaMedia = 7.5
	notas, err := listado.NotaEnCadaDestino(notaMedia, NivelesIdioma{Ingles: NivelB2})
	require.NoError(t, err)
	casos := map[string]struct {
		numeroOrden int
		esperada    float64
	}{
		"en Aachen supero el inglés que pide y me suma":     {numeroOrdenAachen, notaMedia + bonificacionDeNivel[NivelB2]},
		"en Lausanne tengo justo el inglés y no me suma":    {numeroOrdenLausanne, notaMedia},
		"en Lyon, que solo pide francés, el inglés me suma": {numeroOrdenLyon, notaMedia + bonificacionDeNivel[NivelB2]},
		"en Bari no piden ninguno y me suma":                {numeroOrdenBari, notaMedia + bonificacionDeNivel[NivelB2]},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, caso.esperada, notas[caso.numeroOrden])
		})
	}
}

func probarNotaMediaFueraDeRango(t *testing.T, listado ListadoDestinos) {
	casos := map[string]float64{
		"negativa": -notaExpedienteMaxima,
		"por encima del máximo, como la nota con bonificación": notaConBonificacionMaxima,
	}
	for nombre, notaMedia := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			_, err := listado.NotaEnCadaDestino(notaMedia, NivelesIdioma{})
			var fueraDeRango *NotaMediaFueraDeRangoError
			assert.ErrorAs(t, err, &fueraDeRango)
		})
	}
}
