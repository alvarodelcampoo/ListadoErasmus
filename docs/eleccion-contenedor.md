# Contenedor para los tests

## Imagen base

Busco imágenes que ya traigan Go y sistemas operativos donde lo instalo yo.

### Requisitos

Solo son candidatas las que cumplen los tres:

1. Tener Go 1.22 o superior, que es la versión mínima que pone el `go.mod`. Con una más vieja, los tests no pasan o Go tiene que descargar otra versión cada vez. En los sistemas operativos instalo yo la última.
2. Tener una etiqueta que siga las versiones nuevas sin cambiar el `Dockerfile` (como `latest`), para recoger parches y actualizaciones en cada construcción.
3. Tener soporte activo, es decir, no haber llegado a su fin de vida (EOL) según el soporte oficial o [endoflife.date](https://endoflife.date/), para seguir recibiendo arreglos de seguridad.

### Criterios

1. Lo que tardan en pasar los tests, porque la imagen se construye una vez pero se usa muchas. Lo mido con hyperfine lanzando la imagen ya descargada y como se va a usar (arranque incluido).
2. El tamaño comprimido de la imagen terminada, que es lo que se descarga. Solo lo uso para desempatar con la más rápida; considero empate cuando se solapan los intervalos `media ± desviación` que da hyperfine.

### Candidatas

He buscado el 20 de diciembre, cuando el `go.mod` pedía la 1.26.10, en Docker Hub, Quay y los registros de Red Hat, Microsoft y Chainguard. Estas son las que cumplen los tres requisitos.

Imágenes que ya traen Go. Todas tienen la 1.27.5, menos la de Microsoft, que tiene la 1.26.12:

- [golang](https://hub.docker.com/_/golang), la oficial de Docker Hub.
- [Docker Hardened Image de golang](https://hub.docker.com/hardened-images/catalog/dhi/golang), de Docker.
- [alpinelinux/golang](https://hub.docker.com/r/alpinelinux/golang), de Alpine.
- [openeuler/go](https://hub.docker.com/r/openeuler/go), de openEuler.
- [jitesoft/go](https://hub.docker.com/r/jitesoft/go), de Jitesoft.
- [ubi10/go-toolset](https://catalog.redhat.com/en/software/containers/ubi10/go-toolset/677d3db01d4db033edfda594), de Red Hat.
- [oss/go/microsoft/golang](https://mcr.microsoft.com/en-us/artifact/mar/oss/go/microsoft/golang), de Microsoft.
- [prometheus/golang-builder](https://quay.io/repository/prometheus/golang-builder), de Prometheus, en Quay.
- [chainguard/go](https://images.chainguard.dev/directory/image/go/overview), de Chainguard.

Sistemas operativos donde instalo yo la última versión de Go:

- [alpine](https://hub.docker.com/_/alpine)
- [debian](https://hub.docker.com/_/debian)
- [ubuntu](https://hub.docker.com/_/ubuntu)
- [fedora](https://hub.docker.com/_/fedora)

### Pruebas

Para cada candidata he hecho un Dockerfile que pasa los tests con `docker run -u 1001 -t -v $(pwd):/app/test`, como se van a lanzar:

- alpine: [d1d92dc](https://github.com/alvarodelcampoo/ListadoErasmus/commit/d1d92dc), con las dependencias en su propia carpeta desde [aa47601](https://github.com/alvarodelcampoo/ListadoErasmus/commit/aa47601).
- debian: [7169c0d](https://github.com/alvarodelcampoo/ListadoErasmus/commit/7169c0d).
- ubuntu: [a397a11](https://github.com/alvarodelcampoo/ListadoErasmus/commit/a397a11).
- golang: [fe382a2](https://github.com/alvarodelcampoo/ListadoErasmus/commit/fe382a2).
- openeuler/go: [dd1124d](https://github.com/alvarodelcampoo/ListadoErasmus/commit/dd1124d).
- jitesoft/go: [2e4355f](https://github.com/alvarodelcampoo/ListadoErasmus/commit/2e4355f).
- Docker Hardened Image: [7a428a5](https://github.com/alvarodelcampoo/ListadoErasmus/commit/7a428a5). Su etiqueta `1` no trae make ni forma de instalarlo, así que uso `1-dev`, que también sigue a la última versión de Go y sí lo trae.
- alpinelinux/golang: [7160687](https://github.com/alvarodelcampoo/ListadoErasmus/commit/7160687).
- ubi10/go-toolset: [3e5e78b](https://github.com/alvarodelcampoo/ListadoErasmus/commit/3e5e78b).
- oss/go/microsoft/golang: [04db053](https://github.com/alvarodelcampoo/ListadoErasmus/commit/04db053).
- prometheus/golang-builder: [7442277](https://github.com/alvarodelcampoo/ListadoErasmus/commit/7442277).
- chainguard/go: [2dcfc65](https://github.com/alvarodelcampoo/ListadoErasmus/commit/2dcfc65).
- fedora: [329e106](https://github.com/alvarodelcampoo/ListadoErasmus/commit/329e106).

### Medidas

He construido cada imagen desde su commit, con la imagen base actualizada, y he medido lo que tardan en pasar los tests con hyperfine, con una vuelta de calentamiento y 10 medidas, ordenadas de la más rápida a la más lenta:

`hyperfine -w 1 -r 10 'docker run --rm -u 1001 -t -v $(pwd):/app/test <imagen>'`

![Lo que tarda cada imagen en pasar los tests](../images/Captura_tiempos.png)

El tamaño lo mido comprimido con `docker save <imagen> | gzip | wc -c`, porque las capas se guardan con gzip en Docker Hub:

![Tamaño comprimido de cada imagen](../images/Captura_tamanos.png)

### Elección

La más rápida es openeuler/go, con 5,231 ± 0,062 s. Empatan con ella las que tienen el intervalo solapado: debian, fedora, golang, ubuntu, alpine, prometheus/golang-builder, chainguard/go y jitesoft/go. Las de Red Hat, Docker Hardened Image, alpinelinux/golang y Microsoft quedan fuera porque tardan más.

De las que empatan, la que menos ocupa es alpine, con 72,7 MB, pero jitesoft/go solo ocupa 17 MB más, que apenas se notan al descargarla, y ya trae Go. Por eso me quedo con jitesoft/go, donde solo instalo make.