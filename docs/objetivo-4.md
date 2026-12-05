# Objetivo 4: Tests

## Biblioteca de aserciones

Una aserción compara el resultado obtenido con el esperado y da un mensaje cuando falla. La biblioteca estándar de Go no trae aserciones propias: se compara con `if` y `t.Errorf`.

### Criterios

Búsqueda: módulos de Go que ofrecen aserciones para tests, tanto los más usados como alternativas menos conocidas.

Aceptación, hay que cumplir los dos:
- No es una dependencia externa, porque la lista de errores frecuentes del objetivo 4 dice que no se puede usar ninguna biblioteca externa.
- Hace las comparaciones que mis tests necesitan: errores, estructuras y fechas.

### Opciones

Encontré testify, gomega, shoenig/test, quicktest, is, gotest.tools y alecthomas/assert. Todas son externas, así que ninguna cumple el primer criterio.

La biblioteca estándar hace las tres comparaciones: `errors.Is` para errores, `reflect.DeepEqual` para estructuras y `time.Equal` para fechas, con `t.Errorf` para el mensaje.

### Decisión

No uso biblioteca de aserciones. Comparo con `errors.Is`, `reflect.DeepEqual` y `time.Equal`, que cumplen los dos criterios. El precio es escribir las comparaciones a mano.

## Marco de test

Un marco agrupa los tests en subtests y ofrece fixtures, que son las funciones que crean los objetos que usan varios tests. En Go lo trae la biblioteca estándar con `testing`, y hay marcos externos como testify/suite y ginkgo.

### Criterios

Búsqueda: módulos de Go que agrupan tests y ofrecen fixtures, tanto los más usados como alternativas menos conocidas.

Aceptación, hay que cumplir los dos:
- Mantenimiento: ha publicado una versión en los 12 meses anteriores al 23-11-2026, el día de la consulta.
- Agrupa tests en subtests y permite fixtures. Mis tests usan tablas de casos con `t.Run` y funciones que crean el catálogo y la libreta de prueba.

Si más de una cumple, ordeno por módulos nuevos, de menos a más.

### Opciones

- `testing`, de la biblioteca estándar: subtests con `t.Run` y fixtures con funciones normales.
- testify/suite, de testify v1.12.1 (17-08-2026): `suite.Run` y `SetupTest`.
- ginkgo v2.34.0 (02-11-2026): `Describe`, `It` y `BeforeEach`.

Las tres cumplen los dos criterios.

### Medidas

Módulos nuevos en una carpeta vacía: un fichero que importa el paquete, `go mod tidy` y `go list -m all` sin contar el módulo de prueba.

- `testing`: 0 módulos.
- testify: 3 módulos. Lo medí con el paquete `assert`, que es del mismo módulo.
- ginkgo (v2.35.0): 37 módulos.

### Decisión

Me quedo con `testing`. Las tres opciones cumplen los criterios y `testing` es la única que no añade módulos: testify añade 3 y ginkgo 37. El precio es llamar yo a las funciones de preparación al principio de cada test, porque no hay `BeforeEach` ni `SetupTest`.

## Test runner

Un test runner es el comando que busca los tests, los ejecuta y muestra el informe. En Go es `go test`, y hay otros que lo envuelven, como gotest, gotestsum y richgo. Ginkgo es dos cosas: la biblioteca que vimos como marco de test y su propio comando `ginkgo`. Aquí mido el comando.

### Criterios

Búsqueda: programas de línea de comandos que ejecutan los tests de Go y muestran el informe, tanto los más usados como alternativas menos conocidas.

Aceptación, hay que cumplir los tres:
- Mantenimiento: ha publicado una versión en los 12 meses anteriores al 23-11-2026, el día de la consulta.
- Funciona con el directorio de fuentes en solo lectura, porque el objetivo 5 lo exige.
- Informa de tests pasados y fallados, y de cobertura.

Si más de una cumple, ordeno por tiempo de instalación y después por tiempo extra de ejecución frente a `go test`.

### Opciones

Las versiones y fechas salen de la misma captura que las de aserciones.

Cumplen el mantenimiento: `go test` (incluido en Go), gotest v0.0.7 (10-01-2026) y ginkgo v2.34.0 (02-11-2026).

No lo cumplen: gotestsum v1.13.0 (11-09-2025) y richgo v0.3.12 (26-02-2023).

### Medidas

Un mismo test por opción, instalando con `go install` y con las cachés vacías. Ejecución con hyperfine (30 ejecuciones, 3 de calentamiento) sobre `go test -count=1 ./...` o el equivalente de cada runner. Para el solo lectura, el test se ejecuta con un usuario sin permisos de escritura en los fuentes.

![Medidas de los test runners](../media/runner-medidas.png)

- `go test`: sin instalación. Ejecución 254,3 ± 13,9 ms.
- gotest: instalación 6,311 s. Ejecución 272,0 ± 24,0 ms, que no se distingue del ruido.
- ginkgo: instalación 13,458 s. Ejecución 739,1 ± 22,2 ms, 484,5 ms más que `go test`.
- Solo lectura: `go test` y gotest pasan. Ginkgo falla porque copia el binario de test al directorio del paquete (`permission denied`). Compilando el test fuera con `go test -c -o` pasa, pero con dos comandos.
- Informe: `go test` y gotest muestran pasados, fallados y cobertura. En ginkgo no medí la cobertura, porque falló antes.

![Ginkgo con el binario compilado fuera de los fuentes](../media/ginkgo-solo-lectura.png)

### Decisión

Me quedo con `go test`. Cumple los tres criterios sin instalar nada. gotest cumple lo mismo pero tarda 6,3 s en instalarse y no aporta nada que yo haya medido. Descarto ginkgo porque falla con los fuentes en solo lectura, que es lo que exige el objetivo 5, y además tarda 13,5 s en instalarse y 484,5 ms más en ejecutarse.

## Calidad de los tests

El enunciado pide seguir los principios F.I.R.S.T. y documentar cómo. Cada uno tiene una comprobación que pasa o falla, y la ejecuté sobre `internal/taller` el 4-12-2026.

- Independientes: `go test -shuffle=on -count=10 ./...` pasa con los tests en orden aleatorio (`ok`, 0,048 s).
- Repetibles: `go test -count=2 ./...` pasa, `grep` no encuentra `time.Now` ni `net/http` en el código y `git status` queda vacío.
- Rápidos: el paquete tarda menos de 1 s con `go test -count=1 ./...`. Tarda 0,016 s.
- Autovalidables: romper una regla a propósito hace fallar un test. Al cambiar `>=` por `>` en `elevadores.go` fallan `TestComprobar`, `TestApuntar` y `TestApuntarNuncaSuperaLosElevadores`, y al restaurarlo pasan.
- Oportunos: en `git log` el commit de los tests va antes que el del código, por ejemplo `1b6f06f` antes de `b099e30`, en la parte del horario.

## Producto mínimo viable (PMV)

El PMV es el Milestone 1: apuntar una cita cumpliendo todas las reglas de HU001, detectando el conflicto al organizar la cita y no cuando empieza la reparación.

Ficheros del PMV, todos en `internal/taller` y cada uno con sus tests: `horario.go` y `jornada.go` (horario y jornada), `catalogo.go` y `tipo.go` (tipos de reparación), `cita.go`, `elevadores.go` y `libreta.go`. La libreta guarda el catálogo del taller y las citas, y su punto de entrada es `Libreta.Apuntar`.

### Tests que debe pasar

El PMV está terminado cuando `just test` pasa y estos comportamientos tienen test:
- Apuntar en una libreta vacía añade la cita.
- Una cita en domingo se rechaza (`ErrDomingo`).
- Una cita fuera de las 8:00 a 21:00 se rechaza (`ErrFueraDeHorario`).
- Un tipo que no está en el catálogo se rechaza (`ErrTipoDesconocido`).
- Una cita con el mismo inicio y tipo que otra se rechaza (`ErrCitaDuplicada`).
- Con los tres elevadores ocupados a la vez, una cita que necesita elevador se rechaza (`ErrSinElevadorLibre`).
- Con los tres elevadores ocupados, una cita que no usa elevador se apunta.
- Una reparación larga sigue en la siguiente jornada y se salta el domingo.
- Tras cualquier secuencia de citas, nunca hay más de tres elevadores ocupados a la vez.
- Rechazar una cita no cambia la libreta.

### Niveles de test

- Unitarios: funciones puras, con tablas de casos.
- Integración: `Libreta.Apuntar` junta las reglas del horario, el catálogo y los elevadores, y `Abrir` se prueba con el fichero real `tipos_reparacion.csv`.
- De propiedad: una secuencia larga de citas comprueba que nunca se superan los tres elevadores.
- No hay tests de interfaz ni de extremo a extremo: el PMV no tiene interfaz.