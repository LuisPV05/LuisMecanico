package taller

import (
	"errors"
	"io/fs"
	"reflect"
	"slices"
	"testing"
	"time"
)

const (
	mantenimiento = "Mantenimiento básico"
	neumaticos    = "Cambio de neumáticos y alineación"
	pastillas     = "Cambio de pastillas y discos de freno"
	alternador    = "Sustitución del alternador o motor de arranque"
	bateria       = "Reemplazo de la batería"
)

func catalogoDePrueba() []TipoReparacion {
	return []TipoReparacion{
		Tipo(mantenimiento, 45, true),
		Tipo(neumaticos, 60, true),
		Tipo(pastillas, 90, true),
		Tipo(alternador, 120, true),
		Tipo(bateria, 30, false),
	}
}

func apuntadas(t *testing.T, inicio time.Time, nombres ...string) *Libreta {
	t.Helper()
	agenda := &Libreta{tipos: catalogoDePrueba()}
	for _, nombre := range nombres {
		if err := agenda.Apuntar(nombre, inicio); err != nil {
			t.Fatal(err)
		}
	}
	return agenda
}

func TestApuntar(t *testing.T) {
	nueve := Fecha(23, 9, 0)
	tres := []string{neumaticos, pastillas, mantenimiento}
	casos := []struct {
		nombre      string
		previas     []string
		reparacion  string
		inicio      time.Time
		quiero      error
		quieroCitas int
	}{
		{"libreta vacía", nil, mantenimiento, nueve, nil, 1},
		{"dos citas a la vez", []string{neumaticos, pastillas}, mantenimiento, nueve, nil, 3},
		{"domingo", nil, mantenimiento, Fecha(22, 10, 0), ErrDomingo, 0},
		{"fuera de horario", nil, mantenimiento, Fecha(23, 7, 59), ErrFueraDeHorario, 0},
		{"tipo desconocido", nil, "Lavado de coche", nueve, ErrTipoDesconocido, 0},
		{"tipo desconocido en domingo", nil, "Lavado de coche", Fecha(22, 10, 0), ErrTipoDesconocido, 0},
		{"cita duplicada", []string{mantenimiento}, mantenimiento, nueve, ErrCitaDuplicada, 1},
		{"duplicada con los tres elevadores ocupados", tres, mantenimiento, nueve, ErrCitaDuplicada, 3},
		{"tres citas a la vez", tres, alternador, nueve, ErrSinElevadorLibre, 3},
		{"tres citas a la vez y la nueva no usa elevador", tres, bateria, nueve, nil, 4},
	}
	for _, c := range casos {
		t.Run(c.nombre, func(t *testing.T) {
			agenda := apuntadas(t, nueve, c.previas...)
			antes := slices.Clone(agenda.citas)
			err := agenda.Apuntar(c.reparacion, c.inicio)
			if !errors.Is(err, c.quiero) {
				t.Errorf("error obtenido %v, quiero %v", err, c.quiero)
			}
			if len(agenda.citas) != c.quieroCitas {
				t.Errorf("citas obtenidas %d, quiero %d", len(agenda.citas), c.quieroCitas)
			}
			if err != nil && !reflect.DeepEqual(agenda.citas, antes) {
				t.Error("una cita rechazada ha cambiado la libreta")
			}
		})
	}
}

func TestApuntarAnadeLaCita(t *testing.T) {
	agenda := &Libreta{tipos: catalogoDePrueba()}
	if err := agenda.Apuntar(mantenimiento, Fecha(23, 9, 0)); err != nil {
		t.Fatal(err)
	}
	quiero := []Cita{CitaDe(Fecha(23, 9, 0), 45)}
	if !reflect.DeepEqual(agenda.citas, quiero) {
		t.Errorf("obtenidas %v, quiero %v", agenda.citas, quiero)
	}
}

func TestApuntarNuncaSuperaLosElevadores(t *testing.T) {
	tipos := []TipoReparacion{
		Tipo("Corta", 45, true),
		Tipo("Media", 60, true),
		Tipo("Larga", 90, true),
	}
	taller := &Libreta{tipos: tipos}
	rechazos := 0
	for _, minuto := range []int{0, 30} {
		for hora := 8; hora < 21; hora++ {
			for _, tipo := range tipos {
				err := taller.Apuntar(tipo.nombreEnCatalogo, Fecha(23, hora, minuto))
				if errors.Is(err, ErrSinElevadorLibre) {
					rechazos++
				}
				ocupados := Ocupados(taller.citas, Fecha(23, 8, 0), Fecha(25, 21, 0))
				if ocupados > elevadoresTaller {
					t.Fatalf("hay %d elevadores ocupados a la vez, el máximo es %d", ocupados, elevadoresTaller)
				}
			}
		}
	}
	if rechazos == 0 {
		t.Error("la secuencia no ha rechazado ninguna cita por falta de elevador")
	}
}

func TestAbrirCargaElCatalogoDelTaller(t *testing.T) {
	agenda, err := Abrir("tipos_reparacion.csv")
	if err != nil {
		t.Fatal(err)
	}
	if err := agenda.Apuntar(mantenimiento, Fecha(23, 9, 0)); err != nil {
		t.Fatal(err)
	}
	if len(agenda.citas) != 1 {
		t.Errorf("citas obtenidas %d, quiero 1", len(agenda.citas))
	}
}

func TestAbrirFicheroInexistente(t *testing.T) {
	_, err := Abrir("no_existe.csv")
	if !errors.Is(err, fs.ErrNotExist) {
		t.Errorf("obtenido %v, quiero %v", err, fs.ErrNotExist)
	}
}