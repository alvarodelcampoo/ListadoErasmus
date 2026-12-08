package erasmus

import (
	"errors"
	"testing"

	"github.com/matryer/is"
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
	is.New(t).NoErr(err)
	pruebas := map[string]func(*testing.T, ListadoDestinos){
		"idiomas que pide cada destino":  probarIdiomasQuePideCadaDestino,
		"nota en cada destino":           probarNotaEnCadaDestino,
		"nota media fuera de rango":      probarNotaMediaFueraDeRango,
		"bonificación de varios idiomas": probarBonificacionVariosIdiomas,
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
			is.New(t).Equal(listado.destinos[caso.numeroOrden].idiomas, caso.pedidos)
		})
	}
}

func probarNotaEnCadaDestino(t *testing.T, listado ListadoDestinos) {
	const notaMedia = 7.5
	notas, err := listado.NotaEnCadaDestino(notaMedia, NivelesIdioma{Ingles: NivelB2})
	is.New(t).NoErr(err)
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
			is.New(t).Equal(notas[caso.numeroOrden], caso.esperada)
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
			is.New(t).True(errors.As(err, &fueraDeRango))
		})
	}
}

func probarBonificacionVariosIdiomas(t *testing.T, listado ListadoDestinos) {
	casos := map[string]struct {
		mios        NivelesIdioma
		numeroOrden int
		esperada    float64
	}{
		"si cumplo los dos y supero los dos suma los dos": {NivelesIdioma{Frances: NivelB2, Ingles: NivelC1}, numeroOrdenLausanne, bonificacionDeNivel[NivelB2] + bonificacionDeNivel[NivelC1]},
		"si cumplo los dos y supero uno solo suma ese":    {NivelesIdioma{Frances: NivelB1, Ingles: NivelC1}, numeroOrdenLausanne, bonificacionDeNivel[NivelC1]},
		"si supero uno y no llego al otro solo suma ese":  {NivelesIdioma{Frances: NivelB2, Ingles: NivelB1}, numeroOrdenLausanne, bonificacionDeNivel[NivelB2]},
		"si cumplo los dos justos no suma":                {NivelesIdioma{Frances: NivelB1, Ingles: NivelB2}, numeroOrdenLausanne, sinBonificacion},
		"sin idiomas no suma":                             {NivelesIdioma{}, numeroOrdenLausanne, sinBonificacion},
		"un idioma que no piden también suma":             {NivelesIdioma{Frances: NivelC1, Ingles: NivelB2}, numeroOrdenLyon, bonificacionDeNivel[NivelC1] + bonificacionDeNivel[NivelB2]},
		"si no piden ninguno suman todos los míos":        {NivelesIdioma{Frances: NivelB2, Ingles: NivelC1}, numeroOrdenBari, bonificacionDeNivel[NivelB2] + bonificacionDeNivel[NivelC1]},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			pedidos := listado.destinos[caso.numeroOrden].idiomas
			is.New(t).Equal(caso.mios.bonificacionTotalSobre(pedidos), caso.esperada)
		})
	}
}
