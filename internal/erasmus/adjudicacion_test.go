package erasmus

import (
	"path/filepath"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func rutasAdjudicacionesReales(t *testing.T) []string {
	rutas, err := filepath.Glob("../../datos/adjudicacion*.txt")
	assert.Equal(t, nil, err)
	return rutas
}

func TestAdjudicaciones(t *testing.T) {
	adjudicaciones, err := leerAdjudicaciones(rutasAdjudicacionesReales(t)...)
	assert.Equal(t, nil, err)
	pruebas := []struct {
		nombre string
		probar func(*testing.T, Adjudicaciones)
	}{
		{"lee la nota total y el destino de cada estudiante", probarNotaYDestinoDeCadaEstudiante},
		{"lee todas las adjudicaciones", probarTodasLasAdjudicaciones},
		{"cada estudiante se queda con su última plaza", probarUltimaPlazaDeCadaEstudiante},
		{"junta las notas de cada destino", probarNotasPorDestino},
	}
	for _, prueba := range pruebas {
		t.Run(prueba.nombre, func(t *testing.T) { prueba.probar(t, adjudicaciones) })
	}
}

func probarNotaYDestinoDeCadaEstudiante(t *testing.T, adjudicaciones Adjudicaciones) {
	tercera := adjudicaciones[2]
	assert.Equal(t, numeroOrdenMunichInformatica, tercera["ESTUDIANTE 166"].numeroOrden)
	assert.Equal(t, 8.221, tercera["ESTUDIANTE 166"].notaTotal)
	assert.Equal(t, numeroOrdenStipInformatica, tercera["ESTUDIANTE 021"].numeroOrden)
	assert.Equal(t, 5.992, tercera["ESTUDIANTE 021"].notaTotal)
}

func probarTodasLasAdjudicaciones(t *testing.T, adjudicaciones Adjudicaciones) {
	primera, segunda, tercera := adjudicaciones[0], adjudicaciones[1], adjudicaciones[2]
	estudiantesEnLaPrimera, estudiantesEnLaSegunda, estudiantesEnLaTercera := 156, 69, 9
	assert.Equal(t, estudiantesEnLaPrimera, len(primera))
	assert.Equal(t, estudiantesEnLaSegunda, len(segunda))
	assert.Equal(t, estudiantesEnLaTercera, len(tercera))
}

func probarUltimaPlazaDeCadaEstudiante(t *testing.T, adjudicaciones Adjudicaciones) {
	plazas := adjudicaciones.ultimaPlazaDeCadaEstudiante()
	estudiantesDistintos := 172
	assert.Equal(t, estudiantesDistintos, len(plazas))
	assert.Equal(t, numeroOrdenAachenInformatica, plazas["ESTUDIANTE 020"].numeroOrden)
	assert.Equal(t, 8.13, plazas["ESTUDIANTE 020"].notaTotal)
}

func probarNotasPorDestino(t *testing.T, adjudicaciones Adjudicaciones) {
	notas := adjudicaciones.notasPorDestino()
	destinosConAdjudicados := 84
	assert.Equal(t, destinosConAdjudicados, len(notas))
	assert.Equal(t, []float64{8.13, 8.978, 9.019}, slices.Sorted(slices.Values(notas[numeroOrdenAachenInformatica])))
}
