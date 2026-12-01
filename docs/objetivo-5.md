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

### Instalación de just

Ninguna imagen candidata trae `just`, y `just test` es la orden del contenedor. Se instala el binario oficial de GitHub, versión 1.59.0 (la que uso en local), con la misma orden en todas las candidatas. Así la comparación no depende de la versión que ofrezca el gestor de paquetes de cada imagen. Requiere `curl` y certificados en la imagen.