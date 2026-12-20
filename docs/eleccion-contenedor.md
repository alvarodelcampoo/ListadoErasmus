# Contenedor para los tests

## Imagen base

Busco imágenes que ya traigan Go y sistemas operativos donde lo instalo yo.

### Requisitos

Solo son candidatas las que cumplen los tres:

1. Tener Go 1.26.10 o superior, que es la versión mínima que pone el `go.mod`. Con una más vieja, los tests no pasan o Go tiene que descargar otra versión cada vez. En los sistemas operativos instalo yo la última.
2. Tener una etiqueta que siga las versiones nuevas sin cambiar el `Dockerfile` (como `latest`), para recoger parches y actualizaciones en cada construcción.
3. Tener soporte activo, es decir, no haber llegado a su fin de vida (EOL) según el soporte oficial o [endoflife.date](https://endoflife.date/), para seguir recibiendo arreglos de seguridad.

### Criterios

1. Lo que tardan en pasar los tests, porque la imagen se construye una vez pero se usa muchas. Lo mido con hyperfine lanzando la imagen ya descargada y como se va a usar (arranque incluido).
2. El tamaño comprimido de la imagen terminada, que es lo que se descarga. Solo lo uso para desempatar con la más rápida; considero empate cuando se solapan los intervalos `media ± desviación` que da hyperfine.

### Candidatas

He buscado en Docker Hub el 13 de diciembre. Al buscar go también salen programas hechos en Go, como caddy, krakend o gotenberg, pero no traen la orden `go`, así que no sirven para pasar los tests y no los cuento.

![Búsqueda de golang en Docker Hub](../images/Captura_busqueda_golang.png)

![Búsqueda de go en Docker Hub](../images/Captura_busqueda_go.png)

Solo cuento las que salen en la primera página de resultados, que es lo que se ve en las capturas.

De las que traen Go y se han actualizado el último mes, quedan estas:

- **Oficial:** golang. Al buscar "golang" sale también la versión Docker Hardened Image de golang, que es otro tipo de imagen de confianza de Docker, así que también la pruebo.
- **Empresas verificadas:** okteto/golang, cimg/go de CircleCI, ubuntu/go de Canonical y cleanstart/go. Se quedan fuera circleci/golang y rancher/golang, que no se actualizan desde hace 5 años, y rootpublic/golang, desde hace 1 año.
- **Proyectos de software libre:** alpinelinux/golang, de los propios de Alpine, antrea/golang, openeuler/go, lehighlts/go y paketobuildpacks/go. Se quedan fuera corpusops/golang y goharbor/golang, que no se actualizan desde hace 2 años, y stagex/go, también desde hace 2 años.
- **De cualquier usuario:** solo jitesoft/go se ha actualizado este mes. Se quedan fuera jetbrainsinfra/golang (8 años), pivotalcfreleng/golang (4 años, y además dice que está obsoleta), iron/go (1 año), nmiyake/go (8 años) y appsvc/go (9 años).
- **Sistemas operativos donde instalo Go yo:** alpine, debian y ubuntu. Fedora se queda fuera porque su última actualización es del 2 de noviembre.

### Criterio 1: la última versión de Go

El 13 de diciembre la última versión de Go es la 1.27.5. Lo he comprobado lanzando `go version` en cada imagen con `docker run --rm --entrypoint go <imagen> version`.

La tienen golang, openeuler/go, jitesoft/go y la Docker Hardened Image de golang, con su etiqueta `1`, que sigue a la última versión de Go. Se quedan fuera: 

- alpinelinux/golang, que trae la 1.27.4; lehighlts/go, que trae la 1.26.6, y okteto/golang, que trae la 1.26.5
- cimg/go, ubuntu/go y antrea/golang, porque solo tienen etiquetas con el número de versión.
- cleanstart/go y paketobuildpacks/go, porque no tienen la orden `go`.

En alpine, debian y ubuntu instalo yo la última versión de Go, así que pasan el criterio.

### Pruebas

Para cada candidata que pasa el criterio 1 he hecho un Dockerfile que pasa los tests con `docker run -u 1001 -t -v $(pwd):/app/test`, como se van a lanzar:

- alpine: [d1d92dc](https://github.com/alvarodelcampoo/ListadoErasmus/commit/d1d92dc), con las dependencias en su propia carpeta desde [aa47601](https://github.com/alvarodelcampoo/ListadoErasmus/commit/aa47601).
- debian: [7169c0d](https://github.com/alvarodelcampoo/ListadoErasmus/commit/7169c0d).
- ubuntu: [a397a11](https://github.com/alvarodelcampoo/ListadoErasmus/commit/a397a11).
- golang: [fe382a2](https://github.com/alvarodelcampoo/ListadoErasmus/commit/fe382a2).
- openeuler/go: [dd1124d](https://github.com/alvarodelcampoo/ListadoErasmus/commit/dd1124d).
- jitesoft/go: [2e4355f](https://github.com/alvarodelcampoo/ListadoErasmus/commit/2e4355f).
- Docker Hardened Image: [7a428a5](https://github.com/alvarodelcampoo/ListadoErasmus/commit/7a428a5). Su etiqueta `1` no trae make ni forma de instalarlo, así que uso `1-dev`, que también sigue a la última versión de Go y sí lo trae.

### Criterio 2: el tamaño

Mido el tamaño comprimido, que es lo que se baja de Docker Hub. La columna `CONTENT SIZE` de `docker images` sale a 0 en las imágenes que construyo yo, así que construyo cada una con el Dockerfile de su commit y la mido comprimida con `docker save <imagen> | gzip | wc -c`, porque las capas se guardan con gzip en Docker Hub.

![Tamaño comprimido de cada imagen](../images/Captura_tamanos.png)

### Elección

Me quedo con alpine, instalando yo Go y make, porque es la que menos ocupa. La siguiente, jitesoft/go, ocupa 14,8 MB más.