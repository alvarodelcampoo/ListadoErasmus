package erasmus

type NivelIdioma int

const (
	NivelB1 NivelIdioma = iota + 1
	NivelB2
	NivelC1
	NivelC2
)

const sinBonificacion = 0.0

var bonificacionDeNivel = map[NivelIdioma]float64{
	NivelB1: 0.5,
	NivelB2: 1,
	NivelC1: 1.5,
	NivelC2: 2,
}
