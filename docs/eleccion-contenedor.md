# Contenedor para los tests

El contenedor sirve para que cualquiera pueda pasar los tests sin tener que instalar Go ni make en su ordenador (#59). Se lanza con `docker run -u 1001 -t -v $(pwd):/app/test`, con un usuario que no es el mío y con la carpeta del proyecto sin permiso de escritura.

## Imagen base

### Cómo busco las imágenes

Busco en Docker Hub, porque es de donde se va a descargar la imagen para pasar los tests y donde la voy a publicar. Miro dos tipos de imagen:

1. Las que ya traen Go. Busco "golang" y "go" y miro las oficiales, las de empresas verificadas y las de proyectos de software libre. También miro las que ha subido cualquier usuario, ordenadas por descargas, porque alguna puede estar hecha solo para pasar tests de Go.
2. Las de un sistema operativo sin Go, donde lo instalo yo. Busco las oficiales de los sistemas operativos más usados como base: Alpine, Debian, Ubuntu y Fedora. Pruebo al menos una con glibc (Debian o Ubuntu) y una con musl (Alpine), porque son las dos bibliotecas del sistema que se usan en las imágenes.

De lo que sale, solo pruebo las que se han actualizado en el último mes, porque una imagen que no se actualiza no va a tener la última versión de Go ni los arreglos de seguridad.

### Criterios

1. Que tenga la última versión de Go, o que se pueda instalar sin escribir el número de versión a mano. La imagen es para comprobar que el proyecto funciona con la última versión del lenguaje. Además, el go.mod pide la 1.26.10, y si la imagen trae una más vieja, Go intenta descargar otra cada vez que pasan los tests. Lo compruebo con `go version` dentro del contenedor. Por lo mismo, uso la etiqueta de la última versión de la imagen base (por ejemplo `alpine:latest`), sin poner la versión.
2. El tamaño de la imagen ya terminada, con Go, make y las dependencias. La imagen se descarga cada vez que se pasan los tests en un sitio nuevo, así que cuanto menos ocupe, mejor. No mido la imagen base vacía, porque a unas tengo que instalarles Go y a otras no. Lo mido con `docker images`.
3. Si dos imágenes ocupan casi lo mismo, me quedo con la que pase antes `make test`, medido con hyperfine lanzando el contenedor.

No uso el tiempo que tarda en construirse, porque se construye una vez y se usa muchas.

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

Lo mido con la columna `DISK USAGE` de `docker images`, porque `CONTENT SIZE` sale a 0 en las imágenes que construyo yo.

![Tamaño de cada imagen](../images/Captura_tamanos.png)

- alpine: 254 MB
- jitesoft/go: 279 MB
- ubuntu: 366 MB
- debian: 392 MB
- Docker Hardened Image: 614 MB
- openeuler/go: 895 MB
- golang: 904 MB

### Elección

Me quedo con alpine, instalando yo Go y make, porque es la que menos ocupa. La siguiente, jitesoft/go, ocupa 25 MB más, así que no hay empate y no hace falta mirar el tiempo de los tests.