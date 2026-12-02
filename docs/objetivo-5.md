# Objetivo 5: Contenedor para pruebas

## Imagen base

### Criterios

Búsqueda: imágenes de Docker Hub en las que se puede ejecutar `go test`: la imagen oficial de Go, las imágenes oficiales de sistema operativo (Debian, Ubuntu y Alpine) sobre las que instalo Go con el método oficial de go.dev, y alternativas menos conocidas que aparezcan al buscar Go en Docker Hub.

Aceptación, eliminatorios:
- Mantenimiento: ha publicado versión en el último año.
- Versión: trae la última versión estable de Go publicada en go.dev, o permite instalarla, sin etiquetas de versión arbitrarias.
- Usuario: funciona como usuario no privilegiado, con `-u 1001`.
- Solo lectura: `just test` pasa con el repositorio montado sin permiso de escritura.

Ordenación de las que pasen: tamaño de la imagen y tiempo de `docker pull` en un runner de GitHub Actions, porque la imagen se construye una vez y se descarga muchas. El tiempo de construcción no es criterio.

### Candidatas

Búsqueda hecha el 1 de diciembre de 2026 con `docker search golang`, que devolvió quince imágenes, más las tres imágenes oficiales de sistema operativo. La última versión estable de Go en go.dev ese día es la 1.27.4.

Mantenimiento, fecha de la última publicación en Docker Hub.

Pasan:
- golang (oficial): 2026-12-01
- debian: 2026-11-24
- ubuntu: 2026-11-16
- alpine: 2026-11-08
- alpinelinux/golang: 2026-11-29
- bitnami/golang: 2026-11-29
- okteto/golang: 2026-11-23
- antrea/golang: 2026-11-24
- webhippie/golang: 2026-12-01
- jelastic/golang: 2026-11-11
- idoall/golang: 2026-06-11

Eliminadas por mantenimiento:
- rootpublic/golang: 2025-09-08
- goharbor/golang: 2025-01-17
- corpusops/golang: 2024-12-15
- pivotalcfreleng/golang: 2022-03-16
- rancher/golang: 2022-02-23
- circleci/golang: 2021-12-18
- jetbrainsinfra/golang: 2019-02-11

### Versión

Comprobado con `docker run --rm --entrypoint go <imagen> version`, usando la etiqueta por defecto.

Pasan:
- golang (oficial): go1.27.4
- alpinelinux/golang: go1.27.4
- bitnami/golang: go1.27.4
- webhippie/golang: go1.27.4
- debian, ubuntu y alpine: no traen Go, se instala con el método oficial de go.dev

Eliminadas por versión, sin etiqueta `latest` y por tanto solo se pueden usar con etiquetas de versión arbitrarias:
- okteto/golang
- antrea/golang
- jelastic/golang
- idoall/golang

### Variantes de la imagen oficial

La imagen oficial `golang` tiene más etiquetas sin número de versión, comprobadas con la API de Docker Hub: `latest`, `trixie`, `bookworm`, `alpine`, `tip`, `tip-trixie`, `tip-bookworm`, `tip-alpine`, `windowsservercore` y `nanoserver`.

- `tip`, `tip-trixie`, `tip-bookworm` y `tip-alpine`: compilaciones de desarrollo, no la versión estable de Go. Eliminadas por versión.
- `windowsservercore` y `nanoserver`: imágenes de Windows, y el contenedor se ejecuta en Linux con `-u 1001`. Eliminadas.
- `latest`, `trixie` y `bookworm`: Debian completo. `latest` y `trixie` pesan 1,31 GB y `bookworm` 1,25 GB, así que `latest` las representa.
- `alpine`: se prueba como candidata. Última publicación el 2026-11-16 y go1.27.4, con lo que pasa mantenimiento y versión. Con `just` instalado pesa 399 MB y pasa los tests con `-u 1001` y solo lectura.

### Instalación de just

Ninguna imagen candidata trae `just`, y `just test` es la orden del contenedor. Se instala el binario oficial de GitHub, versión 1.59.0 (la que uso en local), con la misma orden en todas las candidatas. Así la comparación no depende de la versión que ofrezca el gestor de paquetes de cada imagen. Requiere `curl` y certificados en la imagen.

### Usuario y solo lectura

Cada candidata se prueba con la misma preparación, hecha como root al construir:
- Instalar `curl` y certificados con el gestor de paquetes de la imagen (`apt-get` o `apk`).
- En las de sistema operativo, instalar Go con el método oficial: `curl -fsSL https://go.dev/dl/go1.27.4.linux-amd64.tar.gz | tar -xz -C /usr/local`, y añadir `/usr/local/go/bin` al `PATH`.
- Instalar `just`: `curl -fsSL https://github.com/casey/just/releases/download/1.59.0/just-1.59.0-x86_64-unknown-linux-musl.tar.gz | tar -xz -C /usr/local/bin just`.
- Variables `GOCACHE=/tmp/gocache`, `GOMODCACHE=/tmp/gomod` y `GOTOOLCHAIN=local`, para que Go no escriba en el repositorio montado ni descargue otra versión.
- `WORKDIR /app/test`, `ENTRYPOINT []` y `CMD ["just", "test"]`.

Y se ejecuta, desde la raíz del repositorio, con usuario no privilegiado y solo lectura:

```
docker run --rm -u 1001 -t -v "$(pwd)":/app/test:ro <imagen>
```

Resultado del 1 y 2 de diciembre de 2026: las nueve candidatas que pasaron mantenimiento y versión (golang, golang:alpine, alpinelinux/golang, bitnami/golang, webhippie/golang, debian:latest, debian:stable-slim, ubuntu:latest y alpine:latest) pasan los tests de los cinco paquetes. La prueba se hizo con Docker Desktop en Windows, que no hace respetar los permisos por usuario en las carpetas montadas, aunque sí el modo solo lectura. Se repetirá en Linux al comprobar la imagen final.

### Tamaño

Tamaño de la imagen con Go y `just` ya instalados, según `docker images`, de menor a mayor:
- alpine: 398 MB
- golang:alpine: 399 MB
- debian:stable-slim: 518 MB
- ubuntu: 560 MB
- debian: 591 MB
- alpinelinux/golang: 664 MB
- bitnami/golang: 1,09 GB
- webhippie/golang: 1,14 GB
- golang (oficial): 1,31 GB

### Tiempo de descarga

Medido en un runner de GitHub Actions (`ubuntu-latest`) con el workflow `.github/workflows/medir-descarga.yml`. Las imágenes estaban subidas a un repositorio temporal de Docker Hub. Antes de medir se borran las imágenes preinstaladas del runner, y tras cada medida se borra la imagen que se acaba de descargar. Una sola medición por imagen y ejecución.

El tamaño de esta sección es el que da `docker image inspect` en el runner, es decir, el comprimido que se descarga, y por eso es menor que el de la sección anterior.

Primera ejecución, el 2 de diciembre de 2026 ([ejecución](https://github.com/LuisPV05/LuisMecanico/actions/runs/46868169942)), de menor a mayor tiempo:
- alpine: 2,53 s, 80 MB
- debian:stable-slim: 2,57 s, 110 MB
- ubuntu: 2,97 s, 122 MB
- debian: 3,03 s, 132 MB
- alpinelinux/golang: 3,86 s, 165 MB
- golang (oficial): 5,28 s, 319 MB
- webhippie/golang: 5,51 s, 262 MB
- bitnami/golang: 6,41 s, 255 MB

Segunda ejecución, con `golang:alpine` añadida ([ejecución](https://github.com/LuisPV05/LuisMecanico/actions/runs/46869853392)):
- golang:alpine: 4,47 s, 80 MB
- alpinelinux/golang: 4,58 s, 165 MB
- alpine: 4,94 s, 80 MB
- debian:stable-slim: 5,26 s, 110 MB
- ubuntu: 5,46 s, 122 MB
- debian: 5,47 s, 132 MB
- bitnami/golang: 8,05 s, 255 MB
- webhippie/golang: 9,04 s, 262 MB
- golang (oficial): 9,32 s, 319 MB

Los tiempos cambian de una ejecución a otra, porque dependen de la red del runner. `alpine` pasó de 2,53 s a 4,94 s. El tamaño comprimido no cambia entre ejecuciones, así que diferencias de menos de un segundo entre imágenes no son concluyentes.

### Elección

Elijo `golang:alpine`, la variante Alpine de la imagen oficial de Go.

Cumple los cuatro criterios eliminatorios: última publicación el 2026-11-16, trae go1.27.4 (la última estable) sin etiqueta de versión, y pasa los tests con `-u 1001` y el repositorio en solo lectura.

En la ordenación empata con `alpine` instalándole Go yo mismo: las dos se descargan en 80 MB (80,37 y 80,36 MB) y la diferencia de tiempo está dentro del ruido entre ejecuciones. Frente al resto gana con claridad: `debian:stable-slim` son 110 MB, las de terceros con Go ya instalado van de 165 a 262 MB y la oficial sobre Debian son 319 MB.

El desempate es el mantenimiento. Con `alpine` instalando Go a mano, el Dockerfile lleva la descarga de Go con una versión fijada que tendría que subir yo cada vez que salga una nueva. Con `golang:alpine` el equipo de la imagen oficial publica la versión nueva, y el Dockerfile no lleva esa línea ni ese número.

Descartadas:
- `alpine` con Go instalado a mano: mismo tamaño que la elegida y más mantenimiento.
- `debian:stable-slim`, `ubuntu` y `debian` con Go instalado a mano: más grandes y con el mismo mantenimiento extra.
- `alpinelinux/golang`, `bitnami/golang` y `webhippie/golang`: de terceros y de 165 a 262 MB.
- `golang` sobre Debian (`latest`, `trixie` y `bookworm`): de 319 MB.

Cosas a tener en cuenta: Alpine usa musl en lugar de glibc, y los tests pasan porque no usan cgo. `go test -race` necesita cgo y un compilador de C, que esta imagen no trae, y `just test` no lo usa. La imagen final se volverá a medir con su Dockerfile definitivo, porque las medidas de arriba son de las imágenes de prueba.

## Dockerfile

El `Dockerfile` está en la raíz del repositorio. Línea a línea:
- `FROM golang:alpine`: la imagen base elegida, que ya trae Go.
- `ARG JUST_VERSION=1.59.0`: la versión de `just`, la misma que uso en local, escrita en un único sitio.
- `RUN wget ... | tar -xz -C /usr/local/bin just`: descarga el binario oficial de `just` desde GitHub. Uso `wget`, que Alpine ya trae, para no instalar `curl`. `$(uname -m)` elige `x86_64` o `aarch64`, así que sirve en las dos arquitecturas.
- `RUN adduser -D -u 1001 prueba`: crea un usuario sin permisos de administrador con el UID 1001, el que se usa al ejecutar.
- `ENV GOCACHE=/tmp/go-cache`: la caché de compilación de Go va a `/tmp`, que cualquier usuario puede escribir y que está fuera de `/app/test`, donde el repositorio se monta en solo lectura.
- `WORKDIR /app/test`: la carpeta donde se monta el repositorio y desde la que se ejecuta `just test`.
- `USER 1001`: la imagen arranca sin permisos de administrador aunque no se pase `-u`.
- `CMD ["just", "test"]`: la orden que se ejecuta al arrancar.

No se copia ningún fichero del repositorio a la imagen. El código llega montado desde fuera, y `go.mod` no tiene dependencias externas, así que no hay nada que descargar ni copiar. Por eso la imagen solo cambia si cambia el `Dockerfile`.

Construir y ejecutar en local:

```
docker build -t luismecanico-pruebas .
docker run --rm -u 1001 -t -v "$(pwd)":/app/test:ro luismecanico-pruebas
```
## Comprobación del contenedor

Hecha el 2 de diciembre de 2026, desde la raíz del repositorio, con la orden con la que se usará la imagen. El repositorio se monta con permiso de escritura, para comprobar que los tests no escriben en él:

```
docker run --rm -u 1001 -t -v "$(pwd)":/app/test luispv05/luismecanico
```

Resultado: los tests de los cinco paquetes dan `ok`, y después `git status --short --ignored` sale vacío, así que no se ha creado ningún fichero en el repositorio, ni siquiera uno ignorado. Con el repositorio montado en solo lectura (`:ro`) también pasan.

La prueba se hizo con Docker Desktop en Windows, que no hace respetar los permisos por usuario en las carpetas montadas. Se repite en Linux en el workflow que publica la imagen.

## Publicación en Docker Hub

La imagen está en Docker Hub como [luispv05/luismecanico](https://hub.docker.com/r/luispv05/luismecanico), con el mismo nombre que el proyecto. Docker exige minúsculas en los nombres de repositorio, por eso el usuario es `luispv05` y no `LuisPV05`.

El workflow `.github/workflows/docker-publish.yml` la construye y la publica.

Cuándo se actualiza: solo cuando se sube a `main` un cambio en el `Dockerfile` o en el propio workflow. Los cambios en el código, en los tests o en la documentación no la reconstruyen, porque la imagen no contiene el código del repositorio: se monta desde fuera al ejecutarla.

Qué hace, en orden:
- Construye la imagen.
- Ejecuta los tests dentro con `-u 1001` y el repositorio montado, y comprueba con `git status --porcelain --ignored` que no han creado ningún fichero.
- Solo si eso pasa, inicia sesión en Docker Hub y publica la imagen. Si algo falla antes, no se publica nada.

Etiquetas: `latest`, la que se descarga por defecto, y `sha-<commit>`, que enlaza cada imagen con el commit del `Dockerfile` que la construyó.

El usuario y el token de Docker Hub están guardados como secretos del repositorio de GitHub (`DOCKERHUB_USERNAME` y `DOCKERHUB_TOKEN`) y no aparecen en el código. El token solo tiene permisos de lectura y escritura sobre Docker Hub y se puede revocar sin cambiar la contraseña.

Comprobado el 2 de diciembre de 2026: tras borrar las etiquetas locales, `docker run --rm -u 1001 -t -v "$(pwd)":/app/test luispv05/luismecanico` descargó la imagen de Docker Hub, los tests de los cinco paquetes dieron `ok` y `git status --short --ignored` salió vacío.

## Producto mínimo viable del contenedor

Qué incluye:
- Una imagen en Docker Hub, [luispv05/luismecanico](https://hub.docker.com/r/luispv05/luismecanico), que ejecuta `just test` sobre el repositorio montado en `/app/test`.
- La imagen se construye sobre `golang:alpine` y lleva `just` 1.59.0. No contiene ningún fichero del repositorio.
- Funciona con un usuario sin permisos de administrador, el UID 1001.
- Un workflow que construye la imagen, la prueba y la publica cuando cambia el `Dockerfile` o el propio workflow.
- En el README, la orden para ejecutarla y el enlace a este documento.

Comprobaciones que debe pasar. El contenedor está terminado cuando se cumplen las tres:
- La orden `docker run --rm -u 1001 -t -v "$(pwd)":/app/test luispv05/luismecanico`, la del guion, ejecuta los tests y los cinco paquetes dan `ok`.
- Después de ejecutarla, `git status --short --ignored` sale vacío: el repositorio queda sin cambios.
- La imagen de Docker Hub se actualiza con las condiciones definidas: el workflow se ejecuta al cambiar el `Dockerfile` o el workflow en `main`, y publica las etiquetas `latest` y `sha-<commit>`. No se ejecuta al cambiar el código, los tests ni la documentación.

Resultado a 2 de diciembre de 2026: las tres se cumplen. Las dos primeras se comprobaron en local con la imagen descargada de Docker Hub y en el propio workflow en Linux. La tercera, con la ejecución del commit que añadió el workflow, y los commits posteriores de documentación y README no lo lanzaron.

Fuera del PMV:
- Ejecutar `just calidad` dentro del contenedor, porque exige golangci-lint, que la imagen no lleva.
- Publicar la imagen para varias arquitecturas: solo se publica para la del runner, `amd64`.
