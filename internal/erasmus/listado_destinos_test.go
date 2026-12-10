package erasmus

import (
	"errors"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"
)

const (
	rutaListado         = "../../datos/destinos.txt"
	numeroOrdenAachen   = 6
	numeroOrdenBari     = 23
	numeroOrdenLausanne = 44
	numeroOrdenLyon     = 70
	margenNota          = 0.0005
	miNotaMedia         = 7.5
)

var aproximado = cmpopts.EquateApprox(0, margenNota)

func TestListadoDestinos(t *testing.T) {
	t.Parallel()
	listado, err := NewListadoDestinos(rutaListado)
	if err != nil {
		t.Fatal(err)
	}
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
			if diff := cmp.Diff(caso.pedidos, listado.destinos[caso.numeroOrden].idiomas); diff != "" {
				t.Errorf("idiomas (-esperados +obtenidos):\n%s", diff)
			}
		})
	}
}

func probarNotaEnCadaDestino(t *testing.T, listado ListadoDestinos) {
	notas, err := listado.NotaEnCadaDestino(miNotaMedia, NivelesIdioma{Ingles: NivelB2})
	if err != nil {
		t.Fatal(err)
	}
	casos := map[string]struct {
		numeroOrden int
		esperada    float64
	}{
		"en Aachen supero el inglés que pide y me suma":     {numeroOrdenAachen, miNotaMedia + bonificacionDeNivel[NivelB2]},
		"en Lausanne tengo justo el inglés y no me suma":    {numeroOrdenLausanne, miNotaMedia},
		"en Lyon, que solo pide francés, el inglés me suma": {numeroOrdenLyon, miNotaMedia + bonificacionDeNivel[NivelB2]},
		"en Bari no piden ninguno y me suma":                {numeroOrdenBari, miNotaMedia + bonificacionDeNivel[NivelB2]},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			if diff := cmp.Diff(caso.esperada, notas[caso.numeroOrden], aproximado); diff != "" {
				t.Errorf("nota (-esperada +obtenida):\n%s", diff)
			}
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
			if !errors.As(err, &fueraDeRango) {
				t.Errorf("esperaba NotaMediaFueraDeRangoError y ha dado %v", err)
			}
		})
	}
}

func probarBonificacionVariosIdiomas(t *testing.T, listado ListadoDestinos) {
	casos := map[string]struct {
		mios         NivelesIdioma
		numeroOrden  int
		bonificacion float64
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
			notas, err := listado.NotaEnCadaDestino(miNotaMedia, caso.mios)
			if err != nil {
				t.Fatal(err)
			}
			if diff := cmp.Diff(miNotaMedia+caso.bonificacion, notas[caso.numeroOrden], aproximado); diff != "" {
				t.Errorf("nota (-esperada +obtenida):\n%s", diff)
			}
		})
	}
}
