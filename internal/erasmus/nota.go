package erasmus

import "fmt"

const (
	notaExpedienteMaxima     = 10
	bonificacionIdiomaMaxima = 2
)

type NotaMediaFueraDeRangoError struct {
	Nota float64
}

func (e *NotaMediaFueraDeRangoError) Error() string {
	return fmt.Sprintf("la nota media es %v y tiene que estar entre 0 y %v", e.Nota, notaExpedienteMaxima)
}

func notaEnRango(nota, maximo float64) bool {
	return nota >= 0 && nota <= maximo
}
