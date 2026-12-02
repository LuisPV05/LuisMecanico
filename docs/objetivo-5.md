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

Los criterios se escribieron en el commit [54efae1](https://github.com/LuisPV05/LuisMecanico/commit/54efae1), antes de mirar ninguna imagen.

### Candidatas

Búsqueda del 1 de diciembre de 2026: `docker search golang` (quince imágenes), las tres imágenes oficiales de sistema operativo y las etiquetas sin número de versión de la imagen oficial `golang`. La última versión estable de Go ese día es la 1.27.4.

Eliminadas:
- Por mantenimiento, con el último push anterior a diciembre de 2025: `rootpublic/golang`, `goharbor/golang`, `corpusops/golang`, `pivotalcfreleng/golang`, `rancher/golang`, `circleci/golang` y `jetbrainsinfra/golang`.
- Por versión, porque no tienen etiqueta `latest` y solo se pueden usar con etiquetas de versión: `okteto/golang`, `antrea/golang`, `jelastic/golang` e `idoall/golang`. En `golang`, las etiquetas `tip*` no son la versión estable y `windowsservercore` y `nanoserver` no son Linux.

`golang:trixie` y `golang:bookworm` son Debian completo como `latest` (1,31 y 1,25 GB), así que `latest` las representa.

Pasan los dos criterios: `golang`, `golang:alpine`, `alpinelinux/golang`, `bitnami/golang` y `webhippie/golang`, que traen go1.27.4, y `debian` (con su variante `stable-slim`), `ubuntu` y `alpine`, a las que instalo Go.

### Usuario y solo lectura

Cada candidata se preparó como root con `curl` y certificados, el binario oficial de `just` 1.59.0 y, en las de sistema operativo, Go con `curl -fsSL https://go.dev/dl/go1.27.4.linux-amd64.tar.gz | tar -xz -C /usr/local`. Además, `GOCACHE` y `GOMODCACHE` en `/tmp`, `GOTOOLCHAIN=local`, `WORKDIR /app/test` y `CMD ["just", "test"]`. Y se ejecutó desde la raíz del repositorio:

```
docker run --rm -u 1001 -t -v "$(pwd)":/app/test:ro <imagen>
```

Las nueve pasan los tests de los cinco paquetes. La prueba se hizo con Docker Desktop en Windows, que no hace respetar los permisos por usuario en las carpetas montadas, aunque sí el modo solo lectura.

### Tamaño y tiempo de descarga

Medidos el 2 de diciembre de 2026 en un runner de GitHub Actions, con el workflow del commit [c9427e3](https://github.com/LuisPV05/LuisMecanico/commit/c9427e3) (ya no está en la rama, se ve con `git show c9427e3:.github/workflows/medir-descarga.yml`) y [esta ejecución](https://github.com/LuisPV05/LuisMecanico/actions/runs/46972518929). Antes de medir se borran las imágenes preinstaladas del runner, y cada imagen, ya con Go y `just` dentro, se descarga con `docker pull` y se mide con `docker image inspect`. De menor a mayor tiempo:
- `golang:alpine`: 4,18 s, 80 MB
- `alpine`: 5,86 s, 80 MB
- `debian:stable-slim`: 5,95 s, 110 MB
- `ubuntu`: 5,99 s, 122 MB
- `debian`: 6,19 s, 132 MB
- `bitnami/golang`: 7,89 s, 255 MB
- `alpinelinux/golang`: 8,11 s, 165 MB
- `golang`: 8,76 s, 319 MB
- `webhippie/golang`: 11,42 s, 262 MB

Dos ejecuciones anteriores, con los commits [da91450](https://github.com/LuisPV05/LuisMecanico/commit/da91450) y [ef005d7](https://github.com/LuisPV05/LuisMecanico/commit/ef005d7), dieron tiempos distintos: `alpine` tardó entre 2,5 y 5,9 s. El tiempo depende de la red del runner y el tamaño no cambia, así que una diferencia de menos de un segundo no es concluyente.

### Elección

Elijo `golang:alpine`. Cumple los cuatro eliminatorios, pesa 80 MB, de las más pequeñas, y es la más rápida de esta medición. Empata en tamaño con `alpine` instalándole Go yo, y el desempate es el mantenimiento: la imagen oficial publica cada versión nueva de Go y el Dockerfile no lleva descarga ni número de versión. El resto pesa entre 110 y 319 MB.

La imagen final, con el `Dockerfile` del commit [d3656d4](https://github.com/LuisPV05/LuisMecanico/commit/d3656d4), pesa 77 MB y se descarga en 4,24 s en la misma ejecución.

Alpine usa musl: los tests no usan cgo y pasan. `go test -race` necesitaría cgo y un compilador de C, que la imagen no trae.

## Dockerfile

Está en la raíz del repositorio, en la versión del commit [d3656d4](https://github.com/LuisPV05/LuisMecanico/commit/d3656d4). Línea a línea:
- `FROM golang:alpine`: la imagen base elegida, que ya trae Go.
- `RUN apk add --no-cache just`: instala `just` desde el repositorio de Alpine, sin versión fija. `--no-cache` no deja el índice de paquetes en la imagen.
- `RUN adduser -D -u 1001 prueba`: crea un usuario sin permisos de administrador con el UID 1001, el de la orden de ejecución.
- `ENV GOCACHE=/tmp/go-cache`: la caché de Go va a `/tmp`, que cualquier usuario puede escribir y que está fuera de `/app/test`, donde el repositorio se monta sin permiso de escritura.
- `WORKDIR /app/test`: la carpeta donde se monta el repositorio y desde la que se lanza `just test`.
- `USER 1001`: la imagen arranca sin permisos de administrador aunque no se pase `-u`.
- `CMD ["just", "test"]`: la orden que se ejecuta al arrancar.

No se copia nada del repositorio a la imagen: el código llega montado, y `go.mod` no tiene dependencias externas, así que no hay nada que descargar.

## Publicación en Docker Hub

La imagen es [luispv05/luismecanico](https://hub.docker.com/r/luispv05/luismecanico), con el nombre del proyecto. Docker exige minúsculas, y el usuario está también en el fichero `DOCKER_USER`.

El workflow `.github/workflows/docker-publish.yml`, creado en el commit [2680a76](https://github.com/LuisPV05/LuisMecanico/commit/2680a76), construye la imagen, ejecuta dentro los tests con `-u 1001` y el repositorio montado, comprueba con `git status --porcelain --ignored` que no se ha creado ningún fichero y solo entonces la publica, con las etiquetas `latest` y `sha-<commit>`, que enlaza la imagen con su commit. Se ejecuta solo al subir a `main` un cambio en el `Dockerfile` o en el propio workflow: el código, los tests y la documentación no la reconstruyen, porque la imagen no los contiene. El usuario y el token de Docker Hub son secretos del repositorio.

## Producto mínimo viable

Incluye la imagen de Docker Hub que ejecuta `just test` sobre el repositorio montado en `/app/test`, con el usuario sin permisos UID 1001 y sin ningún fichero del repositorio dentro, el workflow que la publica y, en el README, la orden para ejecutarla y el enlace a este documento.

Está terminado cuando se cumplen tres comprobaciones:
- `docker run --rm -u 1001 -t -v "$(pwd)":/app/test luispv05/luismecanico` ejecuta los tests y los cinco paquetes dan `ok`.
- Después, `git status --short --ignored` sale vacío.
- La imagen de Docker Hub se actualiza con las condiciones definidas: al cambiar el `Dockerfile` o el workflow en `main`, y no al cambiar el código, los tests ni la documentación.

Resultado a 2 de diciembre de 2026: las dos primeras se cumplen con la imagen construida con este `Dockerfile` y con la descargada de Docker Hub, que se regenera al llegar a `main`. La tercera se comprobó en Actions: la publicación solo se ejecutó con el commit del workflow ([2680a76](https://github.com/LuisPV05/LuisMecanico/commit/2680a76)) y no con los de documentación ni README. En Linux lo comprueba el propio workflow en cada publicación.

Fuera del PMV:
- Ejecutar `just calidad` dentro del contenedor, porque exige golangci-lint, que la imagen no lleva.
- Publicar la imagen para varias arquitecturas: solo se publica para la del runner, `amd64`.
