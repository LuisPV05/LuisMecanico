package taller

import (
	"errors"
	"slices"
	"time"
)

const (
	horaApertura     = 8
	horaCierre       = 21
	elevadoresTaller = 3
)

var (
	ErrTipoDesconocido  = errors.New("tipo de reparación desconocido")
	ErrMatriculaVacia   = errors.New("la matrícula está vacía")
	ErrCitaDuplicada    = errors.New("ese coche ya tiene una cita a esa hora")
	ErrSinElevadorLibre = errors.New("no hay ningún elevador libre")
)

type Libreta struct {
	tipos map[string]TipoReparacion
	citas []Cita
}

func Abrir(rutaCatalogo string) (*Libreta, error) {
	filas, err := leerFilas(rutaCatalogo)
	if err != nil {
		return nil, err
	}
	tipos, err := tiposDesdeFilas(filas)
	if err != nil {
		return nil, err
	}
	return &Libreta{tipos: tipos}, nil
}

func (l *Libreta) Apuntar(matricula, nombreTipo string, inicio time.Time) error {
	tipo, err := l.buscarTipo(nombreTipo)
	if err != nil {
		return err
	}
	nueva := Cita{matricula, inicio, tipo}
	if err := l.validar(nueva); err != nil {
		return err
	}
	l.citas = append(l.citas, nueva)
	return nil
}

func (l *Libreta) buscarTipo(nombre string) (TipoReparacion, error) {
	tipo, ok := l.tipos[nombre]
	if !ok {
		return TipoReparacion{}, ErrTipoDesconocido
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
	if slices.ContainsFunc(l.citas, nueva.mismaReserva) {
		return ErrCitaDuplicada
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
