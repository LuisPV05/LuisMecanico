package taller

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
)

const (
	horaApertura     = 8
	horaCierre       = 21
	elevadoresTaller = 3
)

var (
	ErrMatriculaVacia   = errors.New("la matrícula está vacía")
	ErrSinElevadorLibre = errors.New("no hay ningún elevador libre")
)

type ErrTipoDesconocido struct {
	Tipo string
}

func (e ErrTipoDesconocido) Error() string {
	return fmt.Sprintf("tipo de reparación desconocido: %s", e.Tipo)
}

type ErrCitaDuplicada struct {
	Matricula string
	Hora      time.Time
}

func (e ErrCitaDuplicada) Error() string {
	return fmt.Sprintf("el coche con matrícula %s ya tiene una cita que se cruza con la del %s", e.Matricula, e.Hora.Format("02/01 15:04"))
}

type Libreta struct {
	tipos map[string]TipoReparacion
	citas []Cita
}

func Abrir(rutaCatalogo string) (*Libreta, error) {
	filas, err := leerFilas(rutaCatalogo)
	if err != nil {
		return nil, fmt.Errorf("abrir libreta: catálogo %s: %w", rutaCatalogo, err)
	}
	tipos, err := tiposDesdeFilas(filas)
	if err != nil {
		return nil, fmt.Errorf("abrir libreta: catálogo %s: %w", rutaCatalogo, err)
	}
	return &Libreta{tipos: tipos}, nil
}

func (l *Libreta) Apuntar(matricula, nombreTipo string, inicio time.Time) error {
	tipo, err := l.buscarTipo(nombreTipo)
	if err != nil {
		return fmt.Errorf("apuntar cita: %w", err)
	}
	nueva := Cita{matricula: normalizarMatricula(matricula), inicio: inicio, tipo: tipo}
	if err := l.validar(nueva); err != nil {
		return fmt.Errorf("apuntar cita: %w", err)
	}
	l.citas = append(l.citas, nueva)
	return nil
}

func normalizarMatricula(matricula string) string {
	return strings.ToUpper(strings.Join(strings.Fields(matricula), ""))
}

func (l *Libreta) buscarTipo(nombre string) (TipoReparacion, error) {
	tipo, ok := l.tipos[nombre]
	if !ok {
		return TipoReparacion{}, ErrTipoDesconocido{Tipo: nombre}
	}
	return tipo, nil
}

func (l *Libreta) validar(nueva Cita) error {
	reglas := []func(Cita) error{validarMatricula, validarDia, validarHora, l.validarSinDuplicar, l.validarElevadorLibre}
	for _, regla := range reglas {
		if err := regla(nueva); err != nil {
			return err
		}
	}
	return nil
}

func validarMatricula(c Cita) error {
	if c.matricula == "" {
		return ErrMatriculaVacia
	}
	return nil
}

func (l *Libreta) validarSinDuplicar(nueva Cita) error {
	if slices.ContainsFunc(l.citas, nueva.solapaMismoCoche) {
		return ErrCitaDuplicada{Matricula: nueva.matricula, Hora: nueva.inicio}
	}
	return nil
}

func (l *Libreta) validarElevadorLibre(nueva Cita) error {
	if nueva.tipo.usaElevador && maxElevadoresOcupados(l.citas, nueva) >= elevadoresTaller {
		return ErrSinElevadorLibre
	}
	return nil
}

func instantesDeInicio(citas []Cita, nueva Cita) []time.Time {
	instantes := []time.Time{nueva.inicio}
	for _, c := range citas {
		if nueva.abarca(c.inicio) {
			instantes = append(instantes, c.inicio)
		}
	}
	return instantes
}

func ocupadosEn(citas []Cita, momento time.Time) int {
	ocupados := 0
	for _, c := range citas {
		if c.ocupaElevadorEn(momento) {
			ocupados++
		}
	}
	return ocupados
}

func maxElevadoresOcupados(citas []Cita, nueva Cita) int {
	maximo := 0
	for _, instante := range instantesDeInicio(citas, nueva) {
		maximo = max(maximo, ocupadosEn(citas, instante))
	}
	return maximo
}
