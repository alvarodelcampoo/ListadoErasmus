package erasmus

import "maps"

type Estudiante struct {
	notaMedia float64
	niveles   NivelesIdioma
}

func newEstudiante(notaMedia float64, niveles NivelesIdioma) (Estudiante, error) {
	if !notaEnRango(notaMedia, notaExpedienteMaxima) {
		return Estudiante{}, &NotaMediaFueraDeRangoError{Nota: notaMedia}
	}
	return Estudiante{notaMedia: notaMedia, niveles: maps.Clone(niveles)}, nil
}

func (e Estudiante) notaEn(destino Destino) float64 {
	return e.notaMedia + e.niveles.bonificacionTotalSobre(destino.idiomas)
}
