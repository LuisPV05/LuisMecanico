package taller

import (
	"testing"
	"time"
)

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