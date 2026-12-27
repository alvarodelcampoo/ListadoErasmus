# Integración continua

## Requisitos

1. Publicar el resultado en GitHub con la [Checks API](https://docs.github.com/en/rest/checks).
2. Ser gratis para repositorios públicos, sin pedir una tarjeta y con máquinas Linux.

## Criterio

El tiempo desde que hago push hasta que sale el resultado en GitHub, que es lo que espero para saber si he roto algo. Lo mido 10 veces en cada sistema. Si se solapan los intervalos `media ± desviación`, elijo el que tenga menos desviación.

## Reparto

Elijo tres sistemas, dos de ellos aparte de GitHub, y cada uno prueba una versión de Go distinta. Go no tiene LTS, así que pruebo la anterior a la estable, que todavía tiene [soporte](https://go.dev/doc/devel/release#policy). El proyecto funciona desde la 1.22, pero no pido una tan antigua porque ya no recibe correcciones.

Los elijo por este orden: el de la versión estable, que va en la imagen del contenedor y tiene que poder usarla como entorno, el de la anterior y el de la de desarrollo.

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

## Elección

- **Versión estable: CircleCI.** Buildkite [no puede usar la imagen del contenedor](https://buildkite.com/docs/agent/buildkite-hosted/linux/custom-base-images), porque no arranca con el usuario root. De los otros dos, es el que menos tarda.
- **Versión anterior: Buildkite.** Tarda menos que GitHub Actions.
- **Versión de desarrollo: GitHub Actions.**
