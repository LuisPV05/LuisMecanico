# Objetivo 4: Tests

## Biblioteca de aserciones

Una aserción compara el resultado obtenido con el esperado y da un mensaje cuando falla. La biblioteca estándar de Go no trae aserciones propias: se compara con `if` y `t.Errorf`.

### Criterios

Búsqueda: Investigar las herramientas de la biblioteca estándar de Go que permiten realizar aserciones en tests, especialmente para comparar errores, estructuras y fechas.

### Opciones

Encontré testify, gomega, shoenig/test, quicktest, is, gotest.tools y alecthomas/assert. Todas son externas, por lo que ninguna se puede utilizar en el proyecto.

La biblioteca estándar hace las tres comparaciones: `errors.Is` para errores, `reflect.DeepEqual` para estructuras y el método `Equal` de `time.Time` para fechas, con `t.Errorf` para el mensaje.

### Decisión

No uso biblioteca de aserciones. Comparo con `errors.Is`, `reflect.DeepEqual` y el método `Equal` de `time.Time`, que cumplen los dos criterios.

## Marco de test

Un marco de test permite organizar y ejecutar pruebas. Algunos también ofrecen mecanismos para preparar objetos compartidos entre tests, llamados fixtures. En Go lo trae la biblioteca estándar con `testing`, y hay marcos externos como testify/suite y ginkgo.

### Criterios

Búsqueda: marcos de test para Go, tanto los más usados como alternativas menos conocidas.

Aceptación, hay que cumplir los dos:
- No es una dependencia externa, por la misma razón que en las aserciones.
- Agrupa tests en subtests y permite preparar los objetos necesarios para las pruebas. Mis tests usan tablas de casos con `t.Run` y funciones que crean el catálogo y la libreta de prueba.

### Opciones

- `testing`, de la biblioteca estándar: subtests con t.Run y funciones auxiliares para preparar los objetos de prueba. Cumple los dos criterios.
- testify/suite: `suite.Run` y `SetupTest`. Es externo.
- ginkgo: `Describe`, `It` y `BeforeEach`. Es externo.

### Decisión

Uso `testing`, el único que cumple los dos criterios. No tiene `BeforeEach` ni `SetupTest`, así que llamo yo a las funciones de preparación al principio de cada test.

## Test runner

Un test runner es el comando que busca los tests, los ejecuta y muestra el informe. En Go es `go test`, y hay otros que lo envuelven, como gotest, gotestsum y richgo. Ginkgo es dos cosas: la biblioteca que vimos como marco de test y su propio comando `ginkgo`. Aquí miro el comando.

### Criterios

Búsqueda: programas de línea de comandos que ejecutan los tests de Go y muestran el informe, tanto los más usados como alternativas menos conocidas.

Aceptación, hay que cumplir los tres:
- Mantenimiento: ha publicado una versión en los 12 meses anteriores al 4-12-2026, el día de la consulta.
- Funciona con el directorio de fuentes en solo lectura, porque el objetivo 5 lo exige.
- Informa de tests pasados y fallados, y de cobertura.

Si más de uno cumple, elijo el que ya viene con Go, porque no añade ninguna herramienta que instalar ni mantener.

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

Uso `go test -cover`. Cumple los tres criterios y viene con Go. gotest también cumple los tres criterios, pero es una herramienta más y no comprobé nada que go test no haga ya.

## Calidad de los tests

El enunciado pide seguir los principios F.I.R.S.T. y documentar cómo. Cada uno tiene una comprobación que pasa o falla, y la ejecuté sobre `internal/taller` el 4-12-2026.

- Independientes: `go test -shuffle=on -count=10 ./...` pasa con los tests en orden aleatorio (`ok`, 0,048 s).
- Repetibles: `go test -count=2 ./...` pasa, `grep` no encuentra `time.Now` ni `net/http` en el código y `git status` queda vacío.
- Rápidos: el paquete tarda menos de 1 s con `go test -count=1 ./...`. Tarda 0,016 s.
- Autovalidables: romper una regla a propósito hace fallar un test. Al cambiar `>=` por `>` en `libreta.go` (la regla de los tres elevadores) fallan cuatro casos de `TestApuntar` («tres citas a la vez», «tres citas empezadas antes y aún en curso», «tres citas que empiezan a mitad de la nueva» y «tres citas de la noche anterior»), y al restaurarlo pasan.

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