package taller

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestTiposDesdeFilasInvalidas(t *testing.T) {
	t.Parallel()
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

func TestLineaDelErrorConLineasEnBlanco(t *testing.T) {
	t.Parallel()
	ruta := filepath.Join(t.TempDir(), "tipos.csv")
	csv := "nombre,minutos,usa_elevador\nA,45,true\n\nB,abc,true\n"
	if err := os.WriteFile(ruta, []byte(csv), 0o600); err != nil {
		t.Fatal(err)
	}
	_, err := Abrir(ruta)
	if !errors.Is(err, ErrMinutosNoNumericos) || !strings.Contains(err.Error(), "línea 4") {
		t.Errorf("obtenido %v, quiero %v en la línea 4", err, ErrMinutosNoNumericos)
	}
}

func TestAbrirCargaElCatalogoDelTaller(t *testing.T) {
	t.Parallel()
	taller := abrirTaller(t)
	if len(taller.tipos) != 10 {
		t.Errorf("tipos obtenidos %d, quiero 10", len(taller.tipos))
	}
	if motor := taller.tipos["Sustitución completa del motor"]; motor.duracion != 39*time.Hour || !motor.usaElevador {
		t.Errorf("obtenido %v, quiero 39 h y elevador", motor)
	}
}

func TestAbrirFicheroInexistente(t *testing.T) {
	t.Parallel()
	_, err := Abrir("no_existe.csv")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("obtenido %v, quiero %v", err, fs.ErrNotExist)
	}
}
