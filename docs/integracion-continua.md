# Integración continua

## Requisitos

1. Publicar el resultado en GitHub con la [Checks API](https://docs.github.com/en/rest/checks).
2. Ser gratis para repositorios públicos, sin pedir una tarjeta.

## Criterio

El tiempo desde que hago push hasta que sale el resultado en GitHub, que es lo que espero para saber si he roto algo. Lo mido 10 veces en cada sistema. Si se solapan los intervalos `media ± desviación`, elijo el que tenga menos desviación.

## Reparto

Elijo tres sistemas, dos de ellos aparte de GitHub, y cada uno prueba una versión de Go distinta.

Primero elijo el de la imagen del contenedor, entre los que pueden usarla como entorno, porque lleva la versión estable, que es la que usa casi todo el mundo.
