package erasmus

import "maps"

type ListadoDestinos struct {
	destinos map[int]Destino
}

func NewListadoDestinos(destinos map[int]Destino, adjudicaciones Adjudicaciones) ListadoDestinos {
	return ListadoDestinos{destinos: repartirNotas(destinos, adjudicaciones.notasPorDestino())}
}

func repartirNotas(destinos map[int]Destino, notas map[int][]float64) map[int]Destino {
	destinosConNotas := map[int]Destino{}
	for numeroOrden, destino := range destinos {
		destino.notasTotales = notas[numeroOrden]
		destinosConNotas[numeroOrden] = destino
	}
	return destinosConNotas
}

func (listado ListadoDestinos) DestinosViables(estudiante Estudiante) (map[int]Destino, error) {
	if !notaEnRango(estudiante.NotaMedia, notaExpedienteMaxima) {
		return nil, &NotaMediaFueraDeRangoError{Nota: estudiante.NotaMedia}
	}
	viables := maps.Clone(listado.destinos)
	maps.DeleteFunc(viables, func(_ int, destino Destino) bool { return !destino.esViable(estudiante.NotaMedia, estudiante.Niveles) })
	return viables, nil
}
