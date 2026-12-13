package taller

import (
	"testing"
	"time"
)

func fecha(dia, hora, minuto int) time.Time {
	return time.Date(2026, time.November, dia, hora, minuto, 0, 0, time.UTC)
}

func TestFinDeCita(t *testing.T) {
	casos := []struct {
		nombre   string
		inicio   time.Time
		duracion time.Duration
		quiero   time.Time
	}{
		{"cabe en el día", fecha(23, 8, 0), 45 * time.Minute, fecha(23, 8, 45)},
		{"justo hasta el cierre", fecha(23, 8, 0), 13 * time.Hour, fecha(23, 21, 0)},
		{"pasa a la mañana siguiente", fecha(23, 20, 30), 45 * time.Minute, fecha(24, 8, 15)},
		{"el sábado salta al lunes", fecha(28, 20, 30), 45 * time.Minute, fecha(30, 8, 15)},
		{"39 h desde el viernes saltan el domingo", fecha(27, 8, 0), 39 * time.Hour, fecha(30, 21, 0)},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			if obtenido := finDeCita(c.inicio, c.duracion); !obtenido.Equal(c.quiero) {
				t.Errorf("obtenido %v, quiero %v", obtenido, c.quiero)
			}
		})
	}
}
