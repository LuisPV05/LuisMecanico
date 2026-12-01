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