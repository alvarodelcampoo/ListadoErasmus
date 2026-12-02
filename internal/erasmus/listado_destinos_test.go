package erasmus

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

const (
	numeroOrdenHesSoTelecomunicaciones               = 2
	numeroOrdenAachenTelecomunicaciones              = 6
	numeroOrdenPolitecnicoDiBariTelecomunicaciones   = 23
	numeroOrdenPolitecnicoDiMilanoTelecomunicaciones = 27
	numeroOrdenAachenInformatica                     = 49
	numeroOrdenMunichInformatica                     = 61
	numeroOrdenPolitecnicoDiBariInformatica          = 82
	numeroOrdenStipInformatica                       = 97
	numeroOrdenOportoInformatica                     = 106
	numeroOrdenYildizInformatica                     = 120
	numeroOrdenAnkaraInformatica                     = 151
)

func TestListadoDestinos(t *testing.T) {
	listado, err := NewListadoDestinos(rutaListadoReal, rutasAdjudicacionesReales(t)...)
	assert.Equal(t, nil, err)
	t.Run("guarda las notas de cada destino", func(t *testing.T) { probarNotasDeCadaDestino(t, listado) })
	t.Run("requisito de idiomas", func(t *testing.T) { probarRequisitoDeIdiomas(t, listado) })
	t.Run("nota mínima del destino", func(t *testing.T) { probarNotaMinimaDelDestino(t, listado) })
	t.Run("nota ponderada", func(t *testing.T) { probarNotaPonderada(t, listado) })
	t.Run("nota de corte", func(t *testing.T) { probarNotaDeCorte(t, listado) })
	t.Run("destino nuevo", func(t *testing.T) { probarDestinoNuevo(t, listado) })
	t.Run("destinos viables con datos reales", func(t *testing.T) { probarDestinosViablesConDatosReales(t, listado) })
}

func probarNotasDeCadaDestino(t *testing.T, listado ListadoDestinos) {
	destinos := listado.destinos
	assert.Equal(t, []float64{8.13, 8.978, 9.019}, slices.Sorted(slices.Values(destinos[numeroOrdenAachenInformatica].notasTotales)))
}

type casoDestinoViable struct {
	nombre    string
	notaMedia float64
	niveles   map[Idioma]NivelIdioma
	viable    bool
}

func nivelesQueCumplen() map[Idioma]NivelIdioma {
	return map[Idioma]NivelIdioma{Aleman: NivelB1, Ingles: NivelB1}
}

func probarViabilidadAachenTelecomunicaciones(t *testing.T, listado ListadoDestinos, casos []casoDestinoViable) {
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			estudiante, err := NewEstudiante(caso.notaMedia, caso.niveles)
			assert.Equal(t, nil, err)
			_, viable := listado.DestinosViables(estudiante)[numeroOrdenAachenTelecomunicaciones]
			assert.Equal(t, caso.viable, viable)
		})
	}
}

func probarRequisitoDeIdiomas(t *testing.T, listado ListadoDestinos) {
	probarViabilidadAachenTelecomunicaciones(t, listado, []casoDestinoViable{
		{"nivel superior al exigido", 8, map[Idioma]NivelIdioma{Aleman: NivelC1, Ingles: NivelB2}, true},
		{"le falta uno de los idiomas exigidos", 8, map[Idioma]NivelIdioma{Aleman: NivelB1}, false},
	})
}

func probarNotaMinimaDelDestino(t *testing.T, listado ListadoDestinos) {
	probarViabilidadAachenTelecomunicaciones(t, listado, []casoDestinoViable{
		{"nota media igual a la nota mínima", 7, nivelesQueCumplen(), true},
		{"nota media por debajo de la nota mínima", 6.9, nivelesQueCumplen(), false},
	})
}

func probarNotaPonderada(t *testing.T, listado ListadoDestinos) {
	destinos := listado.destinos
	aachenTeleco, politecnicoDiBari := destinos[numeroOrdenAachenTelecomunicaciones], destinos[numeroOrdenPolitecnicoDiBariTelecomunicaciones]
	casos := []struct {
		nombre        string
		destino       Destino
		notaMedia     float64
		niveles       map[Idioma]NivelIdioma
		notaPonderada float64
	}{
		{"mismo nivel que el exigido", aachenTeleco, 7, nivelesQueCumplen(), 7},
		{"supera el nivel exigido en un idioma", aachenTeleco, 8, map[Idioma]NivelIdioma{Aleman: NivelB1, Ingles: NivelC1}, 9.5},
		{"supera el nivel en los dos idiomas y cuenta la mayor", aachenTeleco, 8, map[Idioma]NivelIdioma{Aleman: NivelB2, Ingles: NivelC1}, 9.5},
		{"un idioma que el destino no exige no bonifica", aachenTeleco, 8, map[Idioma]NivelIdioma{Aleman: NivelB1, Ingles: NivelB1, Frances: NivelC2}, 8},
		{"destino sin idiomas exigidos y cuenta su mejor idioma", politecnicoDiBari, 8, map[Idioma]NivelIdioma{Aleman: NivelB2, Ingles: NivelC1}, 9.5},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			assert.Equal(t, caso.notaPonderada, caso.destino.notaPonderada(caso.notaMedia, caso.niveles))
		})
	}
}

func probarNotaDeCorte(t *testing.T, listado ListadoDestinos) {
	destinos := listado.destinos
	aachenInformatica, aachenTelecomunicaciones := destinos[numeroOrdenAachenInformatica], destinos[numeroOrdenAachenTelecomunicaciones]
	notaDeCorteAachenInformatica := 8.13
	casos := []struct {
		nombre    string
		destino   Destino
		notaMedia float64
		niveles   map[Idioma]NivelIdioma
		viable    bool
	}{
		{"nota ponderada igual a la nota de corte", aachenInformatica, notaDeCorteAachenInformatica, nivelesQueCumplen(), true},
		{"nota ponderada por debajo de la nota de corte", aachenInformatica, 8.12, nivelesQueCumplen(), false},
		{"solo llega a la nota de corte con la bonificación", aachenInformatica, 7, map[Idioma]NivelIdioma{Aleman: NivelB1, Ingles: NivelC1}, true},
		{"destino nuevo sin adjudicados del año anterior", aachenTelecomunicaciones, 7, nivelesQueCumplen(), true},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			assert.Equal(t, caso.viable, caso.destino.esViable(caso.notaMedia, caso.niveles))
		})
	}
}

func probarDestinoNuevo(t *testing.T, listado ListadoDestinos) {
	destinos := listado.destinos
	assert.Equal(t, true, destinos[numeroOrdenAachenTelecomunicaciones].EsNuevo())
	assert.Equal(t, false, destinos[numeroOrdenAachenInformatica].EsNuevo())
}

func probarDestinosViablesConDatosReales(t *testing.T, listado ListadoDestinos) {
	estudiante, err := NewEstudiante(5, map[Idioma]NivelIdioma{Portugues: NivelB2})
	assert.Equal(t, nil, err)
	viables := listado.DestinosViables(estudiante)
	esperados := []int{numeroOrdenPolitecnicoDiMilanoTelecomunicaciones, numeroOrdenPolitecnicoDiBariInformatica, numeroOrdenYildizInformatica, numeroOrdenAnkaraInformatica}
	assert.Equal(t, esperados, slices.Sorted(maps.Keys(viables)))
	assert.Equal(t, false, viables[numeroOrdenPolitecnicoDiMilanoTelecomunicaciones].EsNuevo())
	assert.Equal(t, true, viables[numeroOrdenPolitecnicoDiBariInformatica].EsNuevo())
	assert.Equal(t, false, viables[numeroOrdenYildizInformatica].EsNuevo())
	assert.Equal(t, true, viables[numeroOrdenAnkaraInformatica].EsNuevo())
}
