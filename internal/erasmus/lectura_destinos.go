package erasmus

import (
	"errors"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	separadorDestinos        = "\n 015-"
	mesesMaximosCuatrimestre = 6
	sinNotaMinima            = 0.0
)

var (
	lineaDestino    = regexp.MustCompile(`(?m)\A(?P<numeroOrden>\d+) +\S+ +\S+ +(?P<institucion>.+?) {2,}(?P<plazas>\d+) +(?P<meses>\d+)\b(?:.* {3,}(?P<notaMinima>\d+) *$|.*$)`)
	filaCursos      = regexp.MustCompile(`(?m)^ +(?P<cursos>\d[\d,. ]*?) {2,}\S+/\d+`)
	digito          = regexp.MustCompile(`\d`)
	lineaIdiomas    = regexp.MustCompile(`Idiomas *\n.*`)
	idiomaConNivel  = regexp.MustCompile(`(?P<idioma>\p{Lu}+) \((?P<nivel>B1|B2|C1|C2)\)`)
	idiomaPorNombre = map[string]Idioma{"ALEMAN": Aleman, "FRANCES": Frances, "GRIEGO": Griego, "INGLES": Ingles, "ITALIANO": Italiano, "PORTUGUES": Portugues}
	nivelPorNombre  = map[string]NivelIdioma{"B1": NivelB1, "B2": NivelB2, "C1": NivelC1, "C2": NivelC2}
)

type DestinoIlegibleError struct {
	Texto string
}

func (e *DestinoIlegibleError) Error() string {
	return fmt.Sprintf("no se puede leer el destino que empieza por %q", e.Texto)
}

func leerDestinos(ruta string) (map[int]Destino, error) {
	contenido, err := os.ReadFile(ruta)
	destinos := map[int]Destino{}
	errores := []error{err}
	for _, bloque := range strings.Split(string(contenido), separadorDestinos)[1:] {
		numeroOrden, destino, errDestino := leerDestino(bloque)
		destinos[numeroOrden] = destino
		errores = append(errores, errDestino)
	}
	return destinos, errors.Join(errores...)
}

func leerDestino(bloque string) (int, Destino, error) {
	linea := lineaDestino.FindStringSubmatch(bloque)
	if linea == nil {
		return 0, Destino{}, &DestinoIlegibleError{Texto: strings.SplitN(bloque, "\n", 2)[0]}
	}
	dato := func(nombre string) string { return linea[lineaDestino.SubexpIndex(nombre)] }
	numeroOrden, errNumeroOrden := leerNumeroOrden(dato("numeroOrden"))
	plazas, errPlazas := strconv.Atoi(dato("plazas"))
	meses, errMeses := strconv.Atoi(dato("meses"))
	notaMinima, errNotaMinima := leerNotaMinima(dato("notaMinima"))
	cursos, errCursos := leerCursos(bloque)
	destino, errDestino := newDestino(dato("institucion"), plazas, duracionDe(meses), cursos, notaMinima, leerIdiomas(bloque), nil)
	return numeroOrden, destino, errors.Join(errNumeroOrden, errPlazas, errMeses, errNotaMinima, errCursos, errDestino)
}

func leerNumeroOrden(texto string) (int, error) {
	numeroOrden, err := strconv.Atoi(texto)
	if numeroOrden <= 0 {
		return numeroOrden, &NumeroOrdenNoPositivoError{NumeroOrden: numeroOrden}
	}
	return numeroOrden, err
}

func leerNotaMinima(texto string) (float64, error) {
	if texto == "" {
		return sinNotaMinima, nil
	}
	return strconv.ParseFloat(texto, 64)
}

func duracionDe(meses int) Duracion {
	if meses <= mesesMaximosCuatrimestre {
		return Cuatrimestre
	}
	return CursoCompleto
}

func leerCursos(bloque string) ([]int, error) {
	var cursos []int
	var errores []error
	for _, fila := range filaCursos.FindAllStringSubmatch(bloque, -1) {
		for _, texto := range digito.FindAllString(fila[filaCursos.SubexpIndex("cursos")], -1) {
			curso, err := strconv.Atoi(texto)
			cursos = append(cursos, curso)
			errores = append(errores, err)
		}
	}
	slices.Sort(cursos)
	return slices.Compact(cursos), errors.Join(errores...)
}

func leerIdiomas(bloque string) NivelesIdioma {
	idiomas := NivelesIdioma{}
	for _, idioma := range idiomaConNivel.FindAllStringSubmatch(lineaIdiomas.FindString(bloque), -1) {
		idiomas[idiomaPorNombre[idioma[idiomaConNivel.SubexpIndex("idioma")]]] = nivelPorNombre[idioma[idiomaConNivel.SubexpIndex("nivel")]]
	}
	return idiomas
}
