package erasmus

import (
	"cmp"
	"errors"
	"os"
	"regexp"
	"strconv"
	"strings"
)

var (
	lineaDestino        = regexp.MustCompile(`^(?P<numeroOrden>\d{3}) +\S+ +\S+ +(?P<institucion>.+?) {2,}(?P<plazas>\d+) +(?P<duracion>\d+)\b.*?(?: {3,}(?P<notaMinima>\S+(?: \S+)?))? *\n`)
	filaCursos          = regexp.MustCompile(`(?m)^ +(?P<cursos>\d[\d, ]*?) {2,}(?P<titulaciones>\w+/\d{2}(?: \w+/\d{2})*)$`)
	codigoTitulacion    = regexp.MustCompile(`(?P<codigo>\w+)/\d{2}`)
	digito              = regexp.MustCompile(`\d`)
	lineaIdiomas        = regexp.MustCompile(`Idiomas *\n.*`)
	idiomaConNivel      = regexp.MustCompile(`(?P<idioma>\p{Lu}+) \((?P<nivel>B1|B2|C1|C2)\)`)
	nivelPorNombre      = map[string]NivelIdioma{"B1": NivelB1, "B2": NivelB2, "C1": NivelC1, "C2": NivelC2}
	idiomaPorNombre     = map[string]Idioma{"ALEMAN": Aleman, "FRANCES": Frances, "GRIEGO": Griego, "INGLES": Ingles, "ITALIANO": Italiano, "PORTUGUES": Portugues}
	titulacionPorCodigo = map[string]Titulacion{
		"296": IngenieriaInformatica,
		"216": InformaticaYADE,
		"297": InformaticaYMatematicas,
		"221": Telecomunicaciones,
	}
)

func leerDestinos(ruta string) (map[int]Destino, error) {
	contenido, err := os.ReadFile(ruta)
	destinos := map[int]Destino{}
	errores := []error{err}
	for _, bloque := range strings.Split(string(contenido), "\n 015-")[1:] {
		numeroOrden, destino, errDestino := leerDestino(bloque)
		destinos[numeroOrden] = destino
		errores = append(errores, errDestino)
	}
	return destinos, errors.Join(errores...)
}

func leerCursos(bloque string) (map[Titulacion][]int, error) {
	cursos := map[Titulacion][]int{}
	var errores []error
	for _, fila := range filaCursos.FindAllStringSubmatch(bloque, -1) {
		numeros, err := leerNumeros(digito.FindAllString(fila[filaCursos.SubexpIndex("cursos")], -1))
		for _, titulacion := range leerTitulaciones(fila[filaCursos.SubexpIndex("titulaciones")]) {
			cursos[titulacion] = numeros
		}
		errores = append(errores, err)
	}
	return cursos, errors.Join(errores...)
}

func leerTitulaciones(texto string) []Titulacion {
	var titulaciones []Titulacion
	for _, codigo := range codigoTitulacion.FindAllStringSubmatch(texto, -1) {
		titulacion, deGrado := titulacionPorCodigo[codigo[codigoTitulacion.SubexpIndex("codigo")]]
		if deGrado {
			titulaciones = append(titulaciones, titulacion)
		}
	}
	return titulaciones
}

func leerNumeros(textos []string) ([]int, error) {
	numeros := make([]int, len(textos))
	errores := make([]error, len(textos))
	for i, texto := range textos {
		numeros[i], errores[i] = strconv.Atoi(texto)
	}
	return numeros, errors.Join(errores...)
}

func leerIdiomas(bloque string) map[Idioma]NivelIdioma {
	idiomas := map[Idioma]NivelIdioma{}
	for _, idioma := range idiomaConNivel.FindAllStringSubmatch(lineaIdiomas.FindString(bloque), -1) {
		idiomas[idiomaPorNombre[idioma[idiomaConNivel.SubexpIndex("idioma")]]] = nivelPorNombre[idioma[idiomaConNivel.SubexpIndex("nivel")]]
	}
	return idiomas
}

func leerDestino(bloque string) (int, Destino, error) {
	numeroOrden, destino, errLinea := leerLineaDestino(bloque)
	cursos, errCursos := leerCursos(bloque)
	destino.cursos, destino.idiomas = cursos, leerIdiomas(bloque)
	return numeroOrden, destino, errors.Join(errLinea, errCursos)
}

func leerLineaDestino(bloque string) (int, Destino, error) {
	datos := lineaDestino.FindStringSubmatch(bloque)
	dato := func(nombre string) string { return datos[lineaDestino.SubexpIndex(nombre)] }
	numeroOrden, errNumeroOrden := strconv.Atoi(dato("numeroOrden"))
	plazas, errPlazas := strconv.Atoi(dato("plazas"))
	duracion, errDuracion := strconv.Atoi(dato("duracion"))
	notaMinima, errNotaMinima := strconv.ParseFloat(strings.Replace(cmp.Or(dato("notaMinima"), "0"), ",", ".", 1), 64)
	destino := Destino{institucion: dato("institucion"), plazas: plazas, duracion: duracion, notaMinima: notaMinima}
	return numeroOrden, destino, errors.Join(errNumeroOrden, errPlazas, errDuracion, errNotaMinima)
}
