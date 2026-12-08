# Herramientas para los tests

## Criterios de búsqueda

Se han buscado herramientas para Go. Para cada nivel, biblioteca de aserciones, framework de tests y test runner, se ha buscado por separado, partiendo de lo que trae el propio lenguaje en su documentación oficial ([testing](https://pkg.go.dev/testing)) y añadiendo las alternativas más conocidas del apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing), una lista revisada de herramientas de Go.

En cada nivel, los criterios están ordenados por importancia: se aplica el primero y, solo entre las opciones que empaten en él, el siguiente. El tiempo va siempre al final, porque solo importa entre opciones que hacen lo mismo.

## Biblioteca de aserciones

La biblioteca de aserciones es la que compara el resultado obtenido con el esperado y marca el test como fallido si no coinciden.

### Criterios

1. Si tiene una aserción propia para comprobar que una función devuelve el error que debe, porque los errores también hay que testearlos.
2. Lo que añade al tiempo de cada ejecución de `make test`, siguiendo la F de FIRST.

### Opciones

Cada opción se ha probado con el mismo test: crear un estudiante con una nota media de 11 y comprobar que NewEstudiante devuelve NotaMediaFueraDeRangoError. El tiempo se ha medido con [hyperfine](https://github.com/sharkdp/hyperfine), que lanza `go test -count=1` con esa misma comparación 3 veces para calentar y después 30 veces, y da la media.

![Tiempo de 30 ejecuciones de go test con cada opción](../images/Captura_aserciones.png)

- **Paquete estándar [testing](https://pkg.go.dev/testing):** no tiene aserciones, el error se comprueba con errors.As y el fallo se marca con t.Errorf, escribiendo el mensaje a mano. Tarda 178 ms.
- **[go-cmp](https://github.com/google/go-cmp):** compara valores, así que el error se compara con el esperado usando cmp.Diff y el fallo se marca con t.Errorf, escribiendo el mensaje a mano. Tarda 189 ms.
- **[testify](https://github.com/stretchr/testify):** tiene assert.ErrorAs, que comprueba el tipo de error en una sola llamada. Tarda 274 ms.
- **[is](https://github.com/matryer/is):** solo tiene is.NoErr, que comprueba que no hay error, pero no cuál es. Tarda 167 ms.

### Decisión

Usamos testify porque es la única opción que tiene una aserción propia para comprobar qué error se devuelve. Como no hay empate en el primer criterio, el tiempo no llega a decidir.

## Framework de tests

El framework de tests es el que organiza los tests: los agrupa con un nombre, para saber cuál ha fallado, y permite preparar lo que comparten varios de ellos.

### Criterios

1. Si deja lanzar los casos de un test en paralelo, siguiendo la I de FIRST, así se comprueba que ningún caso depende de otro.
2. Lo que añade al tiempo de cada ejecución de `make test`, siguiendo la F de FIRST.

### Opciones

Cada opción se ha probado con el mismo test, el de la nota media fuera de rango, con varios casos como subtests, lanzado en paralelo. Las comprobaciones se hacen con testify en las tres. Para el segundo, el tiempo se ha medido con [hyperfine](https://github.com/sharkdp/hyperfine), que lanza `go test -count=1` con ese test 3 veces para calentar y después 30 veces, y da la media.

![Tiempo de 30 ejecuciones de go test con cada framework](../images/Captura_frameworks.png)

- **Paquete estándar [testing](https://pkg.go.dev/testing):** cada caso va en un t.Run, que se lanza en paralelo con t.Parallel(). Tarda 267 ms.
- **[Ginkgo](https://github.com/onsi/ginkgo):** lanza los casos en paralelo con `ginkgo -p`. Tarda 377 ms.
- **[GoConvey](https://github.com/smartystreets/goconvey):** no lo permite: si se intenta lanzar los casos en paralelo, el test falla. Tarda 245 ms.

### Decisión

testing y Ginkgo permiten lanzar los casos en paralelo y GoConvey no, así que decide el tiempo: testing tarda 267 ms frente a los 377 ms de Ginkgo. Usamos el paquete estándar testing.

Dentro de cada `t.Run`, las comprobaciones se hacen con testify, la biblioteca de aserciones elegida, pasándole el `t` del subtest: `assert.Equal(t, esperado, obtenido)`.

## Test runner

El test runner es la orden que busca los tests del repositorio, los compila, los lanza e informa de cuáles pasan y cuáles fallan.

### Criterios

Lo que añade al tiempo de cada ejecución de `make test`, siguiendo la F de FIRST.

### Opciones

El tiempo se ha medido con [hyperfine](https://github.com/sharkdp/hyperfine), que lanza cada orden 3 veces para calentar y después 30 veces, y da la media. Además, cada opción se ha lanzado con los fuentes sin permiso de escritura (`chmod -R a-w`), porque en el objetivo 5 no se podrá escribir en el directorio de los fuentes.

![Tiempo de 30 ejecuciones de los tests con cada test runner](../images/Captura_runners.png)

- **[go test](https://pkg.go.dev/cmd/go#hdr-Test_packages):** la orden que trae Go. Con `go test ./...` busca los tests de todos los paquetes, los compila y los ejecuta. Lo que compila lo guarda en la caché de Go, fuera del repositorio, así que funciona con los fuentes sin permiso de escritura. Tarda 277 ms.
- **[ginkgo](https://github.com/onsi/ginkgo):** la orden de Ginkgo, que también lanza los tests escritos con `testing`. Deja el binario de los tests en el directorio del paquete, así que con los fuentes sin permiso de escritura solo funciona si se le indica otro sitio con `-o`. Tarda 294 ms.

### Decisión

Usamos `go test ./...`, lanzado con `make test`, porque es el que menos tarda: go test tarda 277 ms frente a los 294 ms de ginkgo.
