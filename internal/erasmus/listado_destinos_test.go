package erasmus

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

const institucionAachen = "RHEINISCH-WESTFÄLISCHE TECHNISCHE HOCHSCHULE AACHEN"

const (
	numeroOrdenAachenTelecomunicaciones              = 6
	numeroOrdenPolitecnicoDiBariTelecomunicaciones   = 23
	numeroOrdenPolitecnicoDiMilanoTelecomunicaciones = 27
	numeroOrdenAachenInformatica                     = 49
	numeroOrdenPolitecnicoDiBariInformatica          = 82
	numeroOrdenYildizInformatica                     = 120
	numeroOrdenAnkaraInformatica                     = 151
)

func listadoReal(t *testing.T) ListadoDestinos {
	listado, err := NewListadoDestinos(rutaListadoReal, rutasAdjudicacionesReales()...)
	assert.Equal(t, nil, err)
	return listado
}

func TestListadoGuardaLasNotasDeCadaDestino(t *testing.T) {
	pdf := leerListadoReal(t)
	listado := listadoReal(t)
	aachenInformatica, _ := pdf.buscarDestino(t, institucionAachen, IngenieriaInformatica)
	politecnicoDiBari, _ := pdf.buscarDestino(t, "POLITECNICO DI BARI", IngenieriaInformatica)
	assert.Equal(t, []float64{8.13, 8.978, 9.019}, slices.Sorted(slices.Values(listado.destinos[aachenInformatica].notasTotales)))
	assert.Equal(t, true, listado.destinos[politecnicoDiBari].EsNuevo())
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

func probarDestinosViables(t *testing.T, numeroOrden int, casos []casoDestinoViable) {
	listado := listadoReal(t)
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			estudiante, _ := NewEstudiante(caso.notaMedia, caso.niveles)
			_, viable := listado.DestinosViables(estudiante)[numeroOrden]
			assert.Equal(t, caso.viable, viable)
		})
	}
}

func TestRequisitoDeIdiomas(t *testing.T) {
	probarDestinosViables(t, numeroOrdenAachenTelecomunicaciones, []casoDestinoViable{
		{"nivel superior al exigido", 8, map[Idioma]NivelIdioma{Aleman: NivelC1, Ingles: NivelB2}, true},
		{"le falta uno de los idiomas exigidos", 8, map[Idioma]NivelIdioma{Aleman: NivelB1}, false},
	})
}

func TestNotaMinimaDelDestino(t *testing.T) {
	probarDestinosViables(t, numeroOrdenAachenTelecomunicaciones, []casoDestinoViable{
		{"nota media igual a la nota mínima", 7, nivelesQueCumplen(), true},
		{"nota media por debajo de la nota mínima", 6.9, nivelesQueCumplen(), false},
	})
}

func TestNotaPonderada(t *testing.T) {
	destinos := listadoReal(t).destinos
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

func TestNotaDeCorte(t *testing.T) {
	destinos := listadoReal(t).destinos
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

func TestDestinoNuevo(t *testing.T) {
	destinos := listadoReal(t).destinos
	assert.Equal(t, true, destinos[numeroOrdenAachenTelecomunicaciones].EsNuevo())
	assert.Equal(t, false, destinos[numeroOrdenAachenInformatica].EsNuevo())
}

func TestDestinosViablesConDatosReales(t *testing.T) {
	estudiante, _ := NewEstudiante(5, map[Idioma]NivelIdioma{Portugues: NivelB2})
	viables := listadoReal(t).DestinosViables(estudiante)
	esperados := []int{numeroOrdenPolitecnicoDiMilanoTelecomunicaciones, numeroOrdenPolitecnicoDiBariInformatica, numeroOrdenYildizInformatica, numeroOrdenAnkaraInformatica}
	assert.Equal(t, esperados, slices.Sorted(maps.Keys(viables)))
	assert.Equal(t, false, viables[numeroOrdenPolitecnicoDiMilanoTelecomunicaciones].EsNuevo())
	assert.Equal(t, true, viables[numeroOrdenPolitecnicoDiBariInformatica].EsNuevo())
	assert.Equal(t, false, viables[numeroOrdenYildizInformatica].EsNuevo())
	assert.Equal(t, true, viables[numeroOrdenAnkaraInformatica].EsNuevo())
}
