package erasmus

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const rutaListadoReal = "../../datos/destinos.txt"

func TestLeerDestinos(t *testing.T) {
	destinos, err := leerDestinos(rutaListadoReal)
	assert.Equal(t, nil, err)
	t.Run("lee los datos de cada destino", func(t *testing.T) { probarDatosDeCadaDestino(t, destinos) })
	t.Run("lee los cursos de cada titulación", func(t *testing.T) { probarCursosDeCadaTitulacion(t, destinos) })
	t.Run("lee todo el listado", func(t *testing.T) { probarTodoElListado(t, destinos) })
}

func probarDatosDeCadaDestino(t *testing.T, destinos map[int]Destino) {
	assert.Equal(t, Destino{
		institucion: "HES-SO HAUTE ÉCOLE SPÉCIALISÉE DE SUISSE OCCIDENTALE",
		plazas:      2,
		duracion:    9,
		cursos:      map[Titulacion][]int{Telecomunicaciones: {3, 4}},
		notaMinima:  7,
		idiomas:     map[Idioma]NivelIdioma{Frances: NivelB1},
	}, destinos[numeroOrdenHesSoTelecomunicaciones])
	assert.Equal(t, Destino{
		institucion: "UNIVERSIDADE DO PORTO",
		plazas:      2,
		duracion:    9,
		cursos:      map[Titulacion][]int{InformaticaYADE: {3, 4}, IngenieriaInformatica: {3, 4}, InformaticaYMatematicas: {3, 4}},
		idiomas:     map[Idioma]NivelIdioma{Ingles: NivelB1, Portugues: NivelB1},
	}, destinos[numeroOrdenOportoInformatica])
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
