# Herramientas para los tests

## Criterios de búsqueda

Se han buscado herramientas para Go. Para cada nivel, biblioteca de aserciones, framework de tests y test runner, se ha buscado por separado, partiendo de lo que trae el propio lenguaje en su documentación oficial ([testing](https://pkg.go.dev/testing)). En el framework y el runner se han añadido las alternativas más conocidas del apartado de testing de [Awesome Go](https://github.com/avelino/awesome-go#testing), una lista revisada de herramientas de Go. En la biblioteca de aserciones, las más usadas según [pkg.go.dev](https://pkg.go.dev).

En cada nivel, los criterios están ordenados por importancia: se aplica el primero y, solo entre las opciones que empaten en él, el siguiente. El tiempo va siempre al final, porque solo importa entre opciones que hacen lo mismo.

## Biblioteca de aserciones

La biblioteca de aserciones es la que compara el resultado obtenido con el esperado y marca el test como fallido si no coinciden.

### Criterios

1. Que pueda comparar la nota con un margen sin tener que programarlo yo, y que valga también para el mapa con las notas de todos los destinos. La nota en cada destino es la nota media, que tiene tres decimales, más lo que suma el idioma, y en Go esa suma no siempre sale exacta. Por ejemplo, el estudiante 012 de la adjudicación tiene un 6,533 y le suman 2, así que su nota es 8,533, pero Go da 8.533000000000001. Si el test espera 8,533 falla, aunque el código esté bien.
2. Lo que tarda cada vez que hago `make test` (la F de FIRST). Si dos tardan casi lo mismo, miro si la diferencia es mayor que lo que varía la media de las 30 veces; si no, empatan.

### Opciones

He cogido las cinco más usadas según los módulos que las importan en [pkg.go.dev](https://pkg.go.dev): testify, go-cmp, gotest.tools, quicktest e is, y también he probado a no usar ninguna. Con todas he hecho el mismo test, el del 6,533 con un C2 que tiene que dar 8,533, con un margen de media milésima.

![Test de la nota con decimales con cada opción](../images/Captura_margen.png)

El tiempo lo he medido con [hyperfine](https://github.com/sharkdp/hyperfine) solo en las que pasan el test: 3 veces para calentar y luego 30.

![Tiempo de 30 ejecuciones de go test con cada opción](../images/Captura_aserciones.png)

- **Sin biblioteca ([testing](https://pkg.go.dev/testing)):** no tiene nada para comparar con margen. Tendría que hacerlo yo con math.Abs, y luego otra vez para recorrer el mapa, así que no cumple.
- **[is](https://github.com/matryer/is):** is.Equal solo mira si son exactamente iguales, por eso el test falla. No cumple.
- **[go-cmp](https://github.com/google/go-cmp):** cmp.Diff con cmpopts.EquateApprox, que también sirve para mapas. Cumple y tarda 278,7 ms.
- **[testify](https://github.com/stretchr/testify):** tiene assert.InDelta, y para mapas assert.InDeltaMapValues. Cumple, pero es la más lenta: 397,9 ms.
- **[gotest.tools](https://github.com/gotestyourself/gotest.tools):** assert.DeepEqual con el EquateApprox de go-cmp. Cumple, 299,1 ms.
- **[quicktest](https://github.com/frankban/quicktest):** qt.CmpEquals, también con el EquateApprox de go-cmp. Cumple, 294,2 ms.

### Decisión

Las que pueden comparar con margen sin programarlo yo son testify, go-cmp, gotest.tools y quicktest. De ellas, la más rápida es go-cmp, con 278,7 ms, 15 ms menos que la siguiente, quicktest. Como la media de 30 veces solo varía unos 3 ms, esa diferencia es real y no un empate. Me quedo con go-cmp.

## Framework de tests

El framework de tests es el que organiza los tests: los agrupa con un nombre, para saber cuál ha fallado, y permite preparar lo que comparten varios de ellos.

### Criterios

1. Si deja lanzar los casos de un test en paralelo, siguiendo la I de FIRST: así se comprueba que ningún caso depende de otro.
2. Lo que añade al tiempo de cada ejecución de `make test`, siguiendo la F de FIRST.

### Opciones

Cada opción se ha probado con el mismo test, el de la nota media fuera de rango, con varios casos como subtests, lanzado en paralelo. Las comprobaciones se hacen con is en las tres. El tiempo se ha medido con [hyperfine](https://github.com/sharkdp/hyperfine), que lanza `go test -count=1` con ese test 3 veces para calentar y después 30 veces, y da la media.

![Tiempo de 30 ejecuciones de go test con cada framework](../images/Captura_frameworks.png)

- **Paquete estándar [testing](https://pkg.go.dev/testing):** cada caso va en un t.Run, que se lanza en paralelo con t.Parallel(). Tarda 182 ms.
- **[Ginkgo](https://github.com/onsi/ginkgo):** lanza los casos en paralelo con `ginkgo -p`. Tarda 374 ms.
- **[GoConvey](https://github.com/smartystreets/goconvey):** no lo permite: si se intenta lanzar los casos en paralelo, el test falla. Tarda 200 ms.

### Decisión

testing y Ginkgo permiten lanzar los casos en paralelo y GoConvey no, así que decide el tiempo: testing tarda 182 ms frente a los 374 ms de Ginkgo. Usamos el paquete estándar testing.

Dentro de cada `t.Run`, las comprobaciones se hacen con is, la biblioteca de aserciones elegida, creándola con el `t` del subtest: `is.New(t).Equal(obtenido, esperado)`.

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

Usamos `go test ./...`, lanzado con `make test`, porque es el que menos tarda: 277 ms frente a los 294 ms de ginkgo.
