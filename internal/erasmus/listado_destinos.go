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
