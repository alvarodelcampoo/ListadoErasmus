package erasmus

import "fmt"

type ListadoDestinos struct {
	destinos map[int]Destino
}

type NumeroOrdenNoPositivoError struct {
	NumeroOrden int
}

func (e *NumeroOrdenNoPositivoError) Error() string {
	return fmt.Sprintf("el nº de orden es %d y tiene que ser mayor que 0", e.NumeroOrden)
}

func NewListadoDestinos(ruta string) (ListadoDestinos, error) {
	destinos, err := leerDestinos(ruta)
	if err != nil {
		return ListadoDestinos{}, err
	}
	for numeroOrden := range destinos {
		if numeroOrden <= 0 {
			return ListadoDestinos{}, &NumeroOrdenNoPositivoError{NumeroOrden: numeroOrden}
		}
	}
	return ListadoDestinos{destinos: destinos}, nil
}

func (l ListadoDestinos) NotaEnCadaDestino(notaMedia float64, niveles NivelesIdioma) (map[int]float64, error) {
	estudiante, err := newEstudiante(notaMedia, niveles)
	if err != nil {
		return nil, err
	}
	notas := map[int]float64{}
	for numeroOrden, destino := range l.destinos {
		notas[numeroOrden] = estudiante.notaEn(destino)
	}
	return notas, nil
}
