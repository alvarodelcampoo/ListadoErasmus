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

func TestIdiomasQuePideCadaDestino(t *testing.T) {
	t.Parallel()
	listado, err := NewListadoDestinos(rutaListado)
	require.NoError(t, err)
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
