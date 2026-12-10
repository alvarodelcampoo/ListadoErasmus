package erasmus

type NivelIdioma int

const (
	SinNivel NivelIdioma = iota
	NivelB1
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

func (n NivelIdioma) bonificacionSobre(pedido NivelIdioma) float64 {
	if n <= pedido {
		return sinBonificacion
	}
	return bonificacionDeNivel[n]
}

type NivelesIdioma map[Idioma]NivelIdioma

func (n NivelesIdioma) bonificacionTotalSobre(pedidos NivelesIdioma) float64 {
	bonificacion := sinBonificacion
	for idioma, nivel := range n {
		bonificacion += nivel.bonificacionSobre(pedidos[idioma])
	}
	return bonificacion
}
