package erasmus

import (
	"errors"
	"maps"
)

type ListadoDestinos struct {
	destinos map[int]Destino
}

func NewListadoDestinos(rutaListado string, rutasAdjudicaciones ...string) (ListadoDestinos, error) {
	destinos, errDestinos := leerDestinos(rutaListado)
	adjudicaciones, errAdjudicaciones := leerAdjudicaciones(rutasAdjudicaciones...)
	return ListadoDestinos{destinos: repartirNotas(destinos, adjudicaciones.notasPorDestino())}, errors.Join(errDestinos, errAdjudicaciones)
}

func repartirNotas(destinos map[int]Destino, notas map[int][]float64) map[int]Destino {
	destinosConNotas := map[int]Destino{}
	for numeroOrden, destino := range destinos {
		destino.notasTotales = notas[numeroOrden]
		destinosConNotas[numeroOrden] = destino
	}
	return destinosConNotas
}

func (listado ListadoDestinos) DestinosViables(estudiante Estudiante) map[int]Destino {
	viables := maps.Clone(listado.destinos)
	maps.DeleteFunc(viables, func(_ int, destino Destino) bool { return !destino.esViable(estudiante.notaMedia, estudiante.niveles) })
	return viables
}
