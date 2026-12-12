package taller

import (
	"errors"
	"io/fs"
	"strings"
	"testing"
	"time"
)

func TestCatalogo(t *testing.T) {
	t.Parallel()
	pruebas := map[string]func(*testing.T){
		"tipos desde filas inválidas":        probarTiposDesdeFilasInvalidas,
		"indica la línea del error":          probarTiposDesdeFilasIndicaLaLineaDelError,
		"abrir carga el catálogo del taller": probarAbrirCargaElCatalogoDelTaller,
		"abrir fichero inexistente":          probarAbrirFicheroInexistente,
	}
	for nombre, probar := range pruebas {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			probar(t)
		})
	}
}

func probarTiposDesdeFilasInvalidas(t *testing.T) {
	casos := []struct {
		nombre string
		filas  [][]string
		quiero error
	}{
		{"minutos no numéricos", [][]string{{"Mantenimiento básico", "abc", "true"}}, ErrMinutosNoNumericos},
		{"minutos cero", [][]string{{"Mantenimiento básico", "0", "true"}}, ErrDuracionInvalida},
		{"minutos negativos", [][]string{{"Mantenimiento básico", "-5", "true"}}, ErrDuracionInvalida},
		{"elevador inválido", [][]string{{"Mantenimiento básico", "45", "quizá"}}, ErrUsaElevadorInvalido},
		{"nombre vacío", [][]string{{"", "45", "true"}}, ErrNombreVacio},
		{"nombre repetido", [][]string{{"Mantenimiento básico", "45", "true"}, {"Mantenimiento básico", "60", "false"}}, ErrNombreRepetido},
		{"fila incompleta", [][]string{{"Mantenimiento básico", "45"}}, ErrFilaIncompleta},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if _, err := tiposDesdeFilas(c.filas); !errors.Is(err, c.quiero) {
				t.Errorf("obtenido %v, quiero %v", err, c.quiero)
			}
		})
	}
}

func probarTiposDesdeFilasIndicaLaLineaDelError(t *testing.T) {
	filas := [][]string{
		{"Mantenimiento básico", "45", "true"},
		{"Cambio de neumáticos y alineación", "abc", "true"},
	}
	_, err := tiposDesdeFilas(filas)
	if err == nil || !strings.Contains(err.Error(), "línea 3") {
		t.Errorf("obtenido %v, quiero un error que mencione la línea 3", err)
	}
}

func probarAbrirCargaElCatalogoDelTaller(t *testing.T) {
	taller := abrirTaller(t)
	if len(taller.tipos) != 10 {
		t.Errorf("tipos obtenidos %d, quiero 10", len(taller.tipos))
	}
	if motor := taller.tipos["Sustitución completa del motor"]; motor.duracion != 39*time.Hour || !motor.usaElevador {
		t.Errorf("obtenido %v, quiero 39 h y elevador", motor)
	}
}

func probarAbrirFicheroInexistente(t *testing.T) {
	_, err := Abrir("no_existe.csv")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("obtenido %v, quiero %v", err, fs.ErrNotExist)
	}
}
