package taller

import (
	"errors"
	"reflect"
	"testing"
	"time"
)

func tiposDePrueba() []TipoReparacion {
	return []TipoReparacion{
		Tipo("Mantenimiento básico", 45, true),
		Tipo("Cambio de neumáticos y alineación", 60, true),
		Tipo("Sin duración", 0, true),
		Tipo("Duración negativa", -10, true),
	}
}

func TestNuevaCita(t *testing.T) {
	casos := []struct {
		nombre string
		quiero error
	}{
		{"Mantenimiento básico", nil},
		{"Cambio de neumáticos y alineación", nil},
		{"Lavado de coche", ErrTipoDesconocido},
		{"Sin duración", ErrDuracionInvalida},
		{"Duración negativa", ErrDuracionInvalida},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			obtenida, err := NuevaCita(tiposDePrueba(), c.nombre, Fecha(23, 8, 0))
			if !errors.Is(err, c.quiero) {
				t.Errorf("error obtenido %v, quiero %v", err, c.quiero)
			}
			if err != nil && !reflect.DeepEqual(obtenida, Cita{}) {
				t.Errorf("la cita debería estar vacía, obtenida %v", obtenida)
			}
		})
	}
}

func TestOcupaElevadorEn(t *testing.T) {
	inicio := Fecha(23, 9, 0)
	conElevador := CitaDe(inicio, 60)
	sinElevador := CitaSinElevador(inicio, 60)
	casos := []struct {
		nombre  string
		cita    Cita
		momento time.Time
		quiero  bool
	}{
		{"antes de empezar", conElevador, Fecha(23, 8, 59), false},
		{"justo al empezar", conElevador, Fecha(23, 9, 0), true},
		{"a mitad", conElevador, Fecha(23, 9, 30), true},
		{"justo al acabar", conElevador, Fecha(23, 10, 0), false},
		{"sin elevador a mitad", sinElevador, Fecha(23, 9, 30), false},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if obtenido := c.cita.OcupaElevadorEn(c.momento); obtenido != c.quiero {
				t.Errorf("obtenido %v, quiero %v", obtenido, c.quiero)
			}
		})
	}
}
