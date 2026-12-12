# Objetivo 4: Tests

## Biblioteca de aserciones

### Opciones

- [testify](https://github.com/stretchr/testify): Biblioteca externa muy popular que proporciona aserciones sencillas y aserciones de estilo `require`. Es externa, por lo que no se puede utilizar.
- [gomega](https://github.com/onsi/gomega): Biblioteca de aserciones utilizada habitualmente junto con Ginkgo. Es externa, por lo que no se puede utilizar.
- [shoenig/test](https://github.com/shoenig/test): Alternativa moderna y ligera para aserciones en Go. Es externa, por lo que no se puede utilizar.
- [quicktest](https://github.com/frankban/quicktest): Proporciona aserciones informativas con una sintaxis limpia. Es externa, por lo que no se puede utilizar.
- [is](https://github.com/matryer/is): Una biblioteca de testing ligera y minimalista para Go. Es externa, por lo que no se puede utilizar.
- [gotest.tools](https://github.com/gotestyourself/gotest.tools): Conjunto de paquetes para aumentar la biblioteca estándar. Es externa, por lo que no se puede utilizar.
- [alecthomas/assert](https://github.com/alecthomas/assert): Proporciona aserciones sencillas con diferencias formateadas (`diff`). Es externa, por lo que no se puede utilizar.

La biblioteca estándar cubre el análisis y comparación de estos elementos mediante:
- `errors.Is` para la verificación de errores.
- `reflect.DeepEqual` para la comparación profunda de estructuras.
- El método `Equal` de `time.Time` para la validación precisa de fechas.

### Decisión

No uso biblioteca de aserciones. Comparo con `errors.Is`, `reflect.DeepEqual` y el método `Equal` de `time.Time`, que cumplen los dos criterios.

## Marco de test

### Opciones

- `testing`, de la biblioteca estándar: subtests con t.Run y funciones auxiliares para preparar los objetos de prueba. Cumple los dos criterios.
- testify/suite: `suite.Run` y `SetupTest`. Es externo.
- ginkgo: `Describe`, `It` y `BeforeEach`. Es externo.

### Decisión

Uso `testing`, el único que cumple los dos criterios. No tiene `BeforeEach` ni `SetupTest`, así que llamo yo a las funciones de preparación al principio de cada test.

## Test runner

### Opciones

Versiones y fechas de cada opción:

![Versiones y fechas de las opciones](../media/opciones-test-versiones.png)

Cumplen el mantenimiento: `go test` (incluido en Go), gotest v0.0.7 (10-01-2026) y ginkgo v2.34.0 (02-11-2026). No lo cumplen: gotestsum v1.13.0 (11-09-2025) y richgo v0.3.12 (26-02-2023).

### Comprobaciones

Un mismo test por opción, ejecutado con un usuario sin permisos de escritura en los fuentes.

![Comprobaciones de los test runners](../media/runner-medidas.png)

- Solo lectura: `go test` y gotest pasan. Ginkgo falla porque copia el binario de test al directorio del paquete (`permission denied`). Compilando el test fuera con `go test -c -o` pasa, pero con dos comandos.
- Informe: `go test -cover` y gotest muestran tests pasados, fallados y cobertura. En ginkgo no miré la cobertura, porque falló antes.

![Ginkgo con el binario compilado fuera de los fuentes](../media/ginkgo-solo-lectura.png)

### Decisión

Uso `go test` integrado de manera nativa junto con su opción de análisis `-cover`. Cumple plenamente los tres criterios de aceptación al ser la utilidad oficial del lenguaje, evitando dependencias e instalaciones adicionales en el entorno de desarrollo. gotest también cumple los tres criterios, pero es una herramienta más y no comprobé nada que go test no haga ya.

## Producto mínimo viable (PMV)

El PMV es el Milestone 1: apuntar una cita cumpliendo todas las reglas de HU001, detectando el conflicto al organizar la cita y no cuando empieza la reparación.

Ficheros del PMV, todos en `internal/taller`: `jornada.go` (horario y calendario), `catalogo.go` (carga de tipos de reparación), `cita.go` y `libreta.go`. Cada uno tiene sus tests: `jornada_test.go`, `catalogo_test.go` y `libreta_test.go`, que también prueba `cita.go` a través de `Apuntar`. La libreta guarda el catálogo del taller y las citas, y su punto de entrada es `Libreta.Apuntar`.

### Tests que debe pasar

El PMV está terminado cuando `just test` pasa y estos comportamientos tienen test:
- Apuntar en una libreta vacía añade la cita.
- Una cita con la matrícula vacía se rechaza (`ErrMatriculaVacia`).
- Una cita en domingo se rechaza (`ErrDomingo`).
- Una cita fuera de las 8:00 a 21:00 se rechaza (`ErrFueraDeHorario`).
- Un tipo que no está en el catálogo se rechaza (`ErrTipoDesconocido`).
- Un coche que ya tiene cita a esa hora se rechaza (`ErrCitaDuplicada`).
- Dos coches distintos con el mismo tipo y la misma hora se apuntan mientras queden elevadores.
- Con los tres elevadores ocupados a la vez, una cita que necesita elevador se rechaza (`ErrSinElevadorLibre`). Esto vale si las otras tres empezaron antes, empiezan a mitad de la nueva o vienen de la noche anterior.
- Con los tres elevadores ocupados, una cita que no usa elevador se apunta.
- Una cita que empieza justo cuando otra acaba, o acaba justo cuando otra empieza, no la molesta.
- Una reparación larga sigue en la siguiente jornada y se salta el domingo.
- Rechazar una cita no cambia la libreta.
- El catálogo rechaza las filas inválidas (minutos, `usa_elevador`, nombre vacío o repetido, columnas) e indica la línea del error.

### Niveles de test

- Unitarios: el cálculo del fin de una cita (`finDeCita`) y la conversión de las filas del catálogo (`tiposDesdeFilas`), con tablas de casos.
- Integración: `Libreta.Apuntar` junta las reglas del horario, el catálogo y los elevadores, y `Abrir` se prueba con el fichero real `tipos_reparacion.csv`.
- No hay tests de interfaz ni de extremo a extremo: el PMV no tiene interfaz.
