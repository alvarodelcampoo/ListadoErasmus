# Integración continua

## Requisitos

1. Publicar el resultado en GitHub con la [Checks API](https://docs.github.com/en/rest/checks).
2. Ser gratis para repositorios públicos, sin pedir una tarjeta y con máquinas Linux.

## Criterio

El tiempo desde que hago push hasta que sale el resultado en GitHub, que es lo que espero para saber si he roto algo. Lo mido 10 veces en cada sistema. Si se solapan los intervalos `media ± desviación`, elijo el que tenga menos desviación.

## Reparto

Elijo tres sistemas, dos de ellos aparte de GitHub, y cada uno prueba una versión de Go distinta.

Los elijo por este orden: el de la versión estable, que va en la imagen del contenedor y tiene que poder usarla como entorno, el de la anterior, que todavía tiene soporte, y el de la de desarrollo.

## Sistemas

Estos son los que cumplen los dos requisitos:

- [GitHub Actions](https://docs.github.com/en/actions)
- [CircleCI](https://circleci.com/docs/guides/plans-pricing/credits/)
- [Buildkite](https://buildkite.com/pricing/)
