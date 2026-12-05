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

var ErrCitaDuplicada = errors.New("ya hay una cita igual apuntada")

type Libreta struct {
	tipos []TipoReparacion
	citas []Cita
}

func NuevaLibreta(tipos []TipoReparacion) *Libreta {
	return &Libreta{tipos: slices.Clone(tipos)}
}

func Abrir(rutaCatalogo string) (*Libreta, error) {
	tipos, err := Cargar(rutaCatalogo)
	if err != nil {
		return nil, err
	}
	return NuevaLibreta(tipos), nil
}

func (l *Libreta) Citas() []Cita {
	return slices.Clone(l.citas)
}

func (l *Libreta) contieneLaMisma(nueva Cita) bool {
	return slices.ContainsFunc(l.citas, func(c Cita) bool {
		return c.Inicio().Equal(nueva.Inicio()) && c.Tipo() == nueva.Tipo()
	})
}

func (l *Libreta) validar(nueva Cita) error {
	if err := ValidarInicio(nueva.Inicio()); err != nil {
		return err
	}
	if l.contieneLaMisma(nueva) {
		return ErrCitaDuplicada
	}
	return Comprobar(l.citas, nueva)
}

func (l *Libreta) Apuntar(nombreTipo string, inicio time.Time) error {
	nueva, err := CrearCita(l.tipos, nombreTipo, inicio)
	if err != nil {
		return err
	}
	if err := l.validar(nueva); err != nil {
		return err
	}
	l.citas = append(l.citas, nueva)
	return nil
}