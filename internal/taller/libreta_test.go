package taller

import (
	"errors"
	"strconv"
	"testing"
	"time"
)

func abrirTaller(t *testing.T) *Libreta {
	t.Helper()
	libreta, err := Abrir("tipos_reparacion.csv")
	if err != nil {
		t.Fatal(err)
	}
	return libreta
}

func TestApuntar(t *testing.T) {
	t.Parallel()
	const mantenimiento = "Mantenimiento básico"
	const bateria = "Reemplazo de la batería principal y comprobación del alternador"
	desconocido := ErrTipoDesconocido{Tipo: "Lavado de coche"}
	casos := []struct {
		nombre, matricula, tipo string
		previas                 int
		desde, inicio           time.Time
		quiero                  error
	}{
		{"libreta vacía", "9", mantenimiento, 0, fecha(23, 9, 0), fecha(23, 9, 0), nil},
		{"matrícula vacía", "", mantenimiento, 0, fecha(23, 9, 0), fecha(23, 9, 0), ErrMatriculaVacia},
		{"matrícula en blanco", "   ", mantenimiento, 0, fecha(23, 9, 0), fecha(23, 9, 0), ErrMatriculaVacia},
		{"tipo desconocido", "9", "Lavado de coche", 0, fecha(23, 9, 0), fecha(23, 9, 0), desconocido},
		{"domingo", "9", mantenimiento, 0, fecha(23, 9, 0), fecha(22, 10, 0), ErrDomingo},
		{"un minuto antes de abrir", "9", mantenimiento, 0, fecha(23, 9, 0), fecha(23, 7, 59), ErrFueraDeHorario},
		{"a la hora de cierre", "9", mantenimiento, 0, fecha(23, 9, 0), fecha(23, 21, 0), ErrFueraDeHorario},
		{"mismo coche a la misma hora", "0", mantenimiento, 1, fecha(23, 9, 0), fecha(23, 9, 0), ErrCitaDuplicada{Matricula: "0", Hora: fecha(23, 9, 0)}},
		{"mismo coche escrito con espacios", " 0 ", mantenimiento, 1, fecha(23, 9, 0), fecha(23, 9, 0), ErrCitaDuplicada{Matricula: "0", Hora: fecha(23, 9, 0)}},
		{"mismo coche solapado", "0", mantenimiento, 1, fecha(23, 9, 0), fecha(23, 9, 15), ErrCitaDuplicada{Matricula: "0", Hora: fecha(23, 9, 15)}},
		{"mismo coche justo al acabar", "0", mantenimiento, 1, fecha(23, 9, 0), fecha(23, 9, 45), nil},
		{"otro coche, mismo tipo y hora", "9", mantenimiento, 1, fecha(23, 9, 0), fecha(23, 9, 0), nil},
		{"dos citas a la vez", "9", mantenimiento, 2, fecha(23, 9, 0), fecha(23, 9, 0), nil},
		{"tres citas a la vez", "9", mantenimiento, 3, fecha(23, 9, 0), fecha(23, 9, 0), ErrSinElevadorLibre},
		{"tres citas a la vez y la nueva no usa elevador", "9", bateria, 3, fecha(23, 9, 0), fecha(23, 9, 0), nil},
		{"tres citas empezadas antes y aún en curso", "9", mantenimiento, 3, fecha(23, 8, 30), fecha(23, 9, 0), ErrSinElevadorLibre},
		{"tres citas que empiezan a mitad de la nueva", "9", mantenimiento, 3, fecha(23, 9, 15), fecha(23, 9, 0), ErrSinElevadorLibre},
		{"tres citas que acaban justo cuando empieza la nueva", "9", mantenimiento, 3, fecha(23, 8, 15), fecha(23, 9, 0), nil},
		{"tres citas que empiezan justo cuando acaba la nueva", "9", mantenimiento, 3, fecha(23, 9, 45), fecha(23, 9, 0), nil},
		{"tres citas de la noche anterior", "9", mantenimiento, 3, fecha(23, 20, 30), fecha(24, 8, 0), ErrSinElevadorLibre},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			taller := abrirTaller(t)
			for i := 0; i < c.previas; i++ {
				if err := taller.Apuntar(strconv.Itoa(i), mantenimiento, c.desde); err != nil {
					t.Fatal(err)
				}
			}
			quieroCitas := len(taller.citas)
			err := taller.Apuntar(c.matricula, c.tipo, c.inicio)
			if !errors.Is(err, c.quiero) {
				t.Errorf("error obtenido %v, quiero %v", err, c.quiero)
			}
			if err == nil {
				quieroCitas++
			}
			if len(taller.citas) != quieroCitas {
				t.Errorf("citas obtenidas %d, quiero %d", len(taller.citas), quieroCitas)
			}
		})
	}
}
