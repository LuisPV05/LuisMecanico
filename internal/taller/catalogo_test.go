package taller

import (
	"errors"
	"io/fs"
	"reflect"
	"strings"
	"testing"
)

func TestDesdeFilasInvalidas(t *testing.T) {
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
			_, err := DesdeFilas(c.filas)
			if !errors.Is(err, c.quiero) {
				t.Errorf("obtenido %v, quiero %v", err, c.quiero)
			}
		})
	}
}

func TestDesdeFilasIndicaLaLineaDelError(t *testing.T) {
	filas := [][]string{
		{"Mantenimiento básico", "45", "true"},
		{"Cambio de neumáticos y alineación", "abc", "true"},
	}
	_, err := DesdeFilas(filas)
	if err == nil || !strings.Contains(err.Error(), "fila 3") {
		t.Errorf("obtenido %v, quiero un error que mencione fila 3", err)
	}
}

func TestBuscar(t *testing.T) {
	tipos := []TipoReparacion{
		Tipo("Mantenimiento básico", 45, true),
		Tipo("Sustitución de amortiguadores", 150, true),
	}
	casos := []struct {
		nombre    string
		quiero    TipoReparacion
		quieroErr error
	}{
		{"Sustitución de amortiguadores", Tipo("Sustitución de amortiguadores", 150, true), nil},
		{"Lavado de coche", TipoReparacion{}, ErrTipoDesconocido},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			obtenido, err := Buscar(tipos, c.nombre)
			if !errors.Is(err, c.quieroErr) {
				t.Errorf("error obtenido %v, quiero %v", err, c.quieroErr)
			}
			if !reflect.DeepEqual(obtenido, c.quiero) {
				t.Errorf("obtenido %v, quiero %v", obtenido, c.quiero)
			}
		})
	}
}

func TestCargar(t *testing.T) {
	quiero := []TipoReparacion{
		Tipo("Mantenimiento básico", 45, true),
		Tipo("Cambio de pastillas y discos de freno", 90, true),
		Tipo("Cambio de neumáticos y alineación", 60, true),
		Tipo("Cambio de kit de distribución (Bomba de agua y correas)", 240, true),
		Tipo("Reparación del sistema de embrague", 300, true),
		Tipo("Sustitución del alternador o motor de arranque", 120, true),
		Tipo("Diagnóstico y reparación de falla eléctrica (Cortocircuito o sensor defectuoso)", 180, true),
		Tipo("Reemplazo de la batería principal y comprobación del alternador", 30, false),
		Tipo("Sustitución de amortiguadores (Suspensión delantera o trasera)", 150, true),
		Tipo("Sustitución completa del motor", 2340, true),
	}
	obtenido, err := Cargar("tipos_reparacion.csv")
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(obtenido, quiero) {
		t.Errorf("obtenido %v, quiero %v", obtenido, quiero)
	}
}

func TestCargarFicheroInexistente(t *testing.T) {
	_, err := Cargar("no_existe.csv")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("obtenido %v, quiero %v", err, fs.ErrNotExist)
	}
}