package taller

import (
	"errors"
	"testing"
)

func TestOcupados(t *testing.T) {
	inicio, fin := Fecha(23, 9, 0), Fecha(23, 10, 0)
	casos := []struct {
		nombre string
		citas  []Cita
		quiero int
	}{
		{"sin citas", nil, 0},
		{"una cita en el tramo", []Cita{CitaDe(Fecha(23, 9, 15), 30)}, 1},
		{"tres citas a la vez", []Cita{
			CitaDe(Fecha(23, 9, 0), 60),
			CitaDe(Fecha(23, 8, 30), 60),
			CitaDe(Fecha(23, 9, 15), 60),
		}, 3},
		{"tres citas seguidas, una detrás de otra", []Cita{
			CitaDe(Fecha(23, 9, 0), 20),
			CitaDe(Fecha(23, 9, 20), 20),
			CitaDe(Fecha(23, 9, 40), 20),
		}, 1},
		{"cita que empieza antes del tramo y sigue dentro", []Cita{CitaDe(Fecha(23, 8, 30), 60)}, 1},
		{"cita contigua por delante", []Cita{CitaDe(Fecha(23, 8, 0), 60)}, 0},
		{"cita contigua por detrás", []Cita{CitaDe(Fecha(23, 10, 0), 30)}, 0},
		{"cita que no usa elevador", []Cita{CitaSinElevador(Fecha(23, 9, 0), 30)}, 0},
		{"mezcla de citas", []Cita{
			CitaDe(Fecha(23, 9, 0), 60),
			CitaDe(Fecha(23, 9, 30), 30),
			CitaSinElevador(Fecha(23, 9, 15), 15),
			CitaDe(Fecha(23, 11, 0), 30),
		}, 2},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			obtenido := Ocupados(c.citas, inicio, fin)
			if obtenido != c.quiero {
				t.Errorf("obtenido %d, quiero %d", obtenido, c.quiero)
			}
		})
	}
}

func TestComprobar(t *testing.T) {
	nueva := CitaDe(Fecha(23, 9, 0), 60)
	casos := []struct {
		nombre string
		citas  []Cita
		nueva  Cita
		quiero error
	}{
		{"sin citas", nil, nueva, nil},
		{"dos citas a la vez", CitasALaVez(2, Fecha(23, 9, 0), 60), nueva, nil},
		{"tres citas a la vez", CitasALaVez(3, Fecha(23, 9, 0), 60), nueva, ErrSinElevadorLibre},
		{"tres citas a la vez y la nueva no usa elevador", CitasALaVez(3, Fecha(23, 9, 0), 60), CitaSinElevador(Fecha(23, 9, 0), 60), nil},
		{"tres citas que acaban justo cuando empieza la nueva", CitasALaVez(3, Fecha(23, 8, 0), 60), nueva, nil},
		{"tres citas en otro momento", CitasALaVez(3, Fecha(23, 11, 0), 60), nueva, nil},
		{"tres citas de la noche anterior", CitasALaVez(3, Fecha(23, 20, 30), 45), CitaDe(Fecha(24, 8, 0), 30), ErrSinElevadorLibre},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			err := Comprobar(c.citas, c.nueva)
			if !errors.Is(err, c.quiero) {
				t.Errorf("obtenido %v, quiero %v", err, c.quiero)
			}
		})
	}
}
