package erasmus

import (
	"maps"
	"slices"
)

type Destino struct {
	notasTotales []float64
	idiomas      map[Idioma]NivelIdioma
	duracion     int
	institucion  string
	plazas       int
	cursos       map[Titulacion][]int
	notaMinima   float64
}

func (d Destino) cumpleIdiomas(niveles map[Idioma]NivelIdioma) bool {
	return !slices.ContainsFunc(slices.Collect(maps.Keys(d.idiomas)), func(idioma Idioma) bool {
		return niveles[idioma] < d.idiomas[idioma]
	})
}

func (d Destino) alcanzaNotaMinima(notaMedia float64) bool {
	return notaMedia >= d.notaMinima
}

func (d Destino) bonificaIdioma(idioma Idioma, nivel NivelIdioma) bool {
	_, exigido := d.idiomas[idioma]
	return (exigido || len(d.idiomas) == 0) && nivel > d.idiomas[idioma]
}

func (d Destino) nivelesQueBonifican(niveles map[Idioma]NivelIdioma) []NivelIdioma {
	bonificables := maps.Clone(niveles)
	maps.DeleteFunc(bonificables, func(idioma Idioma, nivel NivelIdioma) bool { return !d.bonificaIdioma(idioma, nivel) })
	return slices.Collect(maps.Values(bonificables))
}

func (d Destino) notaPonderada(notaMedia float64, niveles map[Idioma]NivelIdioma) float64 {
	return notaMedia + slices.Max(append(d.nivelesQueBonifican(niveles), sinNivel)).bonificacion()
}

func (d Destino) EsNuevo() bool {
	return len(d.notasTotales) == 0
}

func (d Destino) superaNotaDeCorte(notaPonderada float64) bool {
	return d.EsNuevo() || slices.ContainsFunc(d.notasTotales, func(nota float64) bool { return nota <= notaPonderada })
}

func (d Destino) esViable(notaMedia float64, niveles map[Idioma]NivelIdioma) bool {
	return d.cumpleIdiomas(niveles) && d.alcanzaNotaMinima(notaMedia) && d.superaNotaDeCorte(d.notaPonderada(notaMedia, niveles))
}
