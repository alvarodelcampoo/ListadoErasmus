package erasmus

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewEstudiante(t *testing.T) {
	casos := []struct {
		nombre        string
		notaMedia     float64
		errorEsperado error
	}{
		{"nota media válida", 8, nil},
		{"nota media máxima", 10, nil},
		{"nota media negativa", -1, &NotaMediaFueraDeRangoError{Nota: -1}},
		{"nota media por encima de 10", 10.5, &NotaMediaFueraDeRangoError{Nota: 10.5}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			_, err := NewEstudiante(caso.notaMedia, nil)
			assert.Equal(t, caso.errorEsperado, err)
		})
	}
}
