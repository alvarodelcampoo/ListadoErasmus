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

