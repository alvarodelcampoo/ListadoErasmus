package erasmus

import (
	"errors"
	"maps"
	"slices"
)

type Destino struct {
	notasTotales []float64
	idiomas      map[string]NivelIdioma
	duracion     int
	institucion  string
	plazas       int
	cursos       map[Titulacion][]int
	notaMinima   float64
}

func errorSi(incumple bool, err error) error {
	if incumple {
		return err
	}
	return nil
}

func errorDeCada[T any](valores []T, comprobar func(int, T) error) error {
	errores := make([]error, len(valores))
	for i, valor := range valores {
		errores[i] = comprobar(i, valor)
	}
	return errors.Join(errores...)
}

func (d Destino) cumpleIdiomas(niveles map[string]NivelIdioma) bool {
	return !slices.ContainsFunc(slices.Collect(maps.Keys(d.idiomas)), func(idioma string) bool {
		return niveles[idioma] < d.idiomas[idioma]
	})
}

func (d Destino) alcanzaNotaMinima(notaMedia float64) bool {
	return notaMedia >= d.notaMinima
}

func (d Destino) bonificaIdioma(idioma string, nivel NivelIdioma) bool {
	_, exigido := d.idiomas[idioma]
	return (exigido || len(d.idiomas) == 0) && nivel > d.idiomas[idioma]
}

func (d Destino) notaPonderada(notaMedia float64, niveles map[string]NivelIdioma) float64 {
	bonificables := maps.Clone(niveles)
	maps.DeleteFunc(bonificables, func(idioma string, nivel NivelIdioma) bool { return !d.bonificaIdioma(idioma, nivel) })
	return notaMedia + slices.Max(append(slices.Collect(maps.Values(bonificables)), 0)).bonificacion()
}

func (d Destino) EsNuevo() bool {
	return len(d.notasTotales) == 0
}

func (d Destino) superaNotaDeCorte(notaPonderada float64) bool {
	return d.EsNuevo() || slices.ContainsFunc(d.notasTotales, func(nota float64) bool { return nota <= notaPonderada })
}

func (d Destino) esViable(notaMedia float64, niveles map[string]NivelIdioma) bool {
	return d.cumpleIdiomas(niveles) && d.alcanzaNotaMinima(notaMedia) && d.superaNotaDeCorte(d.notaPonderada(notaMedia, niveles))
}
