# Integración continua

## Requisitos

1. Publicar el resultado en GitHub con la [Checks API](https://docs.github.com/en/rest/checks).
2. Ser gratis para repositorios públicos, sin pedir una tarjeta y con máquinas Linux.

## Criterio

El tiempo desde que hago push hasta que sale el resultado en GitHub, que es lo que espero para saber si he roto algo. Lo mido 10 veces en cada sistema. Si se solapan los intervalos `media ± desviación`, elijo el que tenga menos desviación. Después de medir lo compruebo también con la t de Student.

## Reparto

Elijo tres sistemas, dos de ellos aparte de GitHub, y cada uno prueba una versión de Go distinta: la estable, la mínima que pone el `go.mod` y la de desarrollo. Go no tiene LTS, por eso pruebo la mínima, que es la 1.22: con la 1.21 los subtests en paralelo comparten la variable del bucle y no prueban todos los casos.

Los elijo por este orden: el de la versión estable, que va en la imagen del contenedor y tiene que poder usarla como entorno, el de la mínima y el de la de desarrollo.

## Sistemas

Estos son los que cumplen los dos requisitos:

- [GitHub Actions](https://docs.github.com/en/actions)
- [CircleCI](https://circleci.com/docs/guides/plans-pricing/credits/)
- [Buildkite](https://buildkite.com/pricing/)

## Resultados

Los he medido en la rama [medir-ci](https://github.com/alvarodelcampoo/ListadoErasmus/commits/medir-ci), con la misma imagen y las mismas órdenes en los tres:

- Buildkite: 28,2 ± 2,7 s
- CircleCI: 29,8 ± 6,3 s
- GitHub Actions: 42,2 ± 3,5 s

![Lo que tarda cada sistema en las 10 medidas](../images/Grafica_tiempos_ci.png)

Con la [t de Student](../images/Captura_t_student.png), GitHub Actions tarda más que CircleCI (t = 5,43; p < 0,001) y que Buildkite (t = 10,03; p < 0,001), así que la diferencia no parece casualidad. De media, CircleCI solo tarda 1,6 s más que Buildkite, y esa diferencia sí puede ser casualidad (t = 0,73; p = 0,47).

## Elección

- **Versión estable: CircleCI.** Buildkite [no puede usar la imagen del contenedor](https://buildkite.com/docs/agent/buildkite-hosted/linux/custom-base-images), porque no arranca con el usuario root. De los otros dos, es el que menos tarda.
- **Versión mínima: Buildkite.** Tarda menos que GitHub Actions.
- **Versión de desarrollo: GitHub Actions.**
