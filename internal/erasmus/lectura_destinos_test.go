package erasmus

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

const rutaListadoReal = "../../datos/destinos.txt"

func leerListadoReal(t *testing.T) map[int]Destino {
	destinos, err := leerDestinos(rutaListadoReal)
	assert.Equal(t, nil, err)
	return destinos
}

func TestLeerDestinos(t *testing.T) {
	destinos := leerListadoReal(t)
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

func TestLeerCursosDeCadaTitulacion(t *testing.T) {
	assert.Equal(t, map[Titulacion][]int{
		IngenieriaInformatica:   {2, 3},
		InformaticaYADE:         {3, 4},
		InformaticaYMatematicas: {3, 4},
	}, leerListadoReal(t)[numeroOrdenYildizInformatica].cursos)
}

func TestLeerTodoElListado(t *testing.T) {
	destinos := leerListadoReal(t)
	destinosEnElPdf := 133
	assert.Equal(t, destinosEnElPdf, len(destinos))
}
