package erasmus

import (
	"maps"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

const institucionAachen = "RHEINISCH-WESTFÄLISCHE TECHNISCHE HOCHSCHULE AACHEN"

const (
	numeroOrdenAachenTelecomunicaciones = 6
	numeroOrdenAachenInformatica        = 49
)

func destinoCon(destino Destino, cambio func(*Destino)) Destino {
	cambio(&destino)
	return destino
}

func soloAachenTeleco(t *testing.T) map[int]Destino {
	pdf := leerListadoReal(t)
	numeroAachenTeleco, aachenTeleco := pdf.buscarDestino(t, institucionAachen, Telecomunicaciones)
	return map[int]Destino{numeroAachenTeleco: aachenTeleco}
}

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

type casoDestinosViables struct {
	nombre           string
	notaMedia        float64
	niveles          map[Idioma]NivelIdioma
	viablesEsperados map[int]Destino
}

func nivelesQueCumplen() map[Idioma]NivelIdioma {
	return map[Idioma]NivelIdioma{Aleman: NivelB1, Ingles: NivelB1}
}

func probarDestinosViables(t *testing.T, destinos map[int]Destino, casos []casoDestinosViables) {
	listado := ListadoDestinos{destinos: destinos}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			estudiante, _ := NewEstudiante(caso.notaMedia, caso.niveles)
			assert.Equal(t, caso.viablesEsperados, listado.DestinosViables(estudiante))
		})
	}
}

func TestRequisitoDeIdiomas(t *testing.T) {
	soloAachen := soloAachenTeleco(t)
	probarDestinosViables(t, soloAachen, []casoDestinosViables{
		{"nivel superior al exigido", 8, map[Idioma]NivelIdioma{Aleman: NivelC1, Ingles: NivelB2}, soloAachen},
		{"le falta uno de los idiomas exigidos", 8, map[Idioma]NivelIdioma{Aleman: NivelB1}, map[int]Destino{}},
	})
}

func TestNotaMinimaDelDestino(t *testing.T) {
	soloAachen := soloAachenTeleco(t)
	probarDestinosViables(t, soloAachen, []casoDestinosViables{
		{"nota media igual a la nota mínima", 7, nivelesQueCumplen(), soloAachen},
		{"nota media por debajo de la nota mínima", 6.9, nivelesQueCumplen(), map[int]Destino{}},
	})
}

func TestNotaPonderada(t *testing.T) {
	pdf := leerListadoReal(t)
	_, aachenTeleco := pdf.buscarDestino(t, institucionAachen, Telecomunicaciones)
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
		{"destino sin idiomas exigidos y cuenta su mejor idioma", destinoCon(aachenTeleco, func(destino *Destino) { destino.idiomas = nil }), 8, map[Idioma]NivelIdioma{Aleman: NivelB2, Ingles: NivelC1}, 9.5},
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

func TestNotaPonderadaEnDestinosReales(t *testing.T) {
	pdf := leerListadoReal(t)
	_, politecnicoDiBari := pdf.buscarDestino(t, "POLITECNICO DI BARI", Telecomunicaciones)
	_, uclouvain := pdf.buscarDestino(t, "Uclouvain", Telecomunicaciones)
	notaMedia := 7.0
	ingles := map[Idioma]NivelIdioma{Ingles: NivelB2}
	notaConBonificacionB2 := 8.0
	assert.Equal(t, notaConBonificacionB2, politecnicoDiBari.notaPonderada(notaMedia, ingles))
	assert.Equal(t, notaMedia, uclouvain.notaPonderada(notaMedia, ingles))
}

func TestDestinosViablesConDatosReales(t *testing.T) {
	pdf := leerListadoReal(t)
	listado := listadoReal(t)
	estudiante, _ := NewEstudiante(5, map[Idioma]NivelIdioma{Portugues: NivelB2})
	viables := listado.DestinosViables(estudiante)
	politecnicoDiMilano, _ := pdf.buscarDestino(t, "POLITECNICO DI MILANO", Telecomunicaciones)
	politecnicoDiBari, _ := pdf.buscarDestino(t, "POLITECNICO DI BARI", IngenieriaInformatica)
	yildiz, _ := pdf.buscarDestino(t, "YILDIZ TECHNICAL UNIVERSITY", IngenieriaInformatica)
	ankara, _ := pdf.buscarDestino(t, "ANKARA UNIVERSITY", IngenieriaInformatica)
	esperados := []int{politecnicoDiMilano, politecnicoDiBari, yildiz, ankara}
	assert.Equal(t, slices.Sorted(slices.Values(esperados)), slices.Sorted(maps.Keys(viables)))
	assert.Equal(t, false, viables[politecnicoDiMilano].EsNuevo())
	assert.Equal(t, true, viables[politecnicoDiBari].EsNuevo())
	assert.Equal(t, false, viables[yildiz].EsNuevo())
	assert.Equal(t, true, viables[ankara].EsNuevo())
}
