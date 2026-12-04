package erasmus

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const rutaListadoReal = "../../datos/destinos.txt"

func TestLeerDestinos(t *testing.T) {
	listado, err := NewListadoDestinos(rutaListadoReal)
	assert.Equal(t, nil, err)
	destinos := listado.destinos
	pruebas := []struct {
		nombre string
		probar func(*testing.T, map[int]Destino)
	}{
		{"lee los datos de cada destino", probarDatosDeCadaDestino},
		{"lee los cursos de cada titulación", probarCursosDeCadaTitulacion},
		{"lee todo el listado", probarTodoElListado},
	}
	for _, prueba := range pruebas {
		t.Run(prueba.nombre, func(t *testing.T) { prueba.probar(t, destinos) })
	}
}

func probarDatosDeCadaDestino(t *testing.T, destinos map[int]Destino) {
	hesSo, oporto := destinos[numeroOrdenHesSoTelecomunicaciones], destinos[numeroOrdenOportoInformatica]
	assert.Equal(t, "HES-SO HAUTE ÉCOLE SPÉCIALISÉE DE SUISSE OCCIDENTALE", hesSo.institucion)
	assert.Equal(t, 2, hesSo.plazas)
	assert.Equal(t, 9, hesSo.duracion)
	assert.Equal(t, map[Titulacion][]int{Telecomunicaciones: {3, 4}}, hesSo.cursos)
	assert.Equal(t, 7.0, hesSo.notaMinima)
	assert.Equal(t, map[Idioma]NivelIdioma{Frances: NivelB1}, hesSo.idiomas)
	assert.Equal(t, "UNIVERSIDADE DO PORTO", oporto.institucion)
	assert.Equal(t, 2, oporto.plazas)
	assert.Equal(t, 9, oporto.duracion)
	assert.Equal(t, map[Titulacion][]int{InformaticaYADE: {3, 4}, IngenieriaInformatica: {3, 4}, InformaticaYMatematicas: {3, 4}}, oporto.cursos)
	assert.Equal(t, 0.0, oporto.notaMinima)
	assert.Equal(t, map[Idioma]NivelIdioma{Ingles: NivelB1, Portugues: NivelB1}, oporto.idiomas)
}

func probarCursosDeCadaTitulacion(t *testing.T, destinos map[int]Destino) {
	assert.Equal(t, map[Titulacion][]int{
		IngenieriaInformatica:   {2, 3},
		InformaticaYADE:         {3, 4},
		InformaticaYMatematicas: {3, 4},
	}, destinos[numeroOrdenYildizInformatica].cursos)
}

func probarTodoElListado(t *testing.T, destinos map[int]Destino) {
	destinosEnElPdf := 133
	assert.Equal(t, destinosEnElPdf, len(destinos))
}
