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

func Abrir(rutaCatalogo string) (*Libreta, error) {
	tipos, err := Cargar(rutaCatalogo)
	if err != nil {
		return nil, err
	}
	return &Libreta{tipos: tipos}, nil
}

func (l *Libreta) contieneLaMisma(nueva Cita) bool {
	return slices.ContainsFunc(l.citas, func(c Cita) bool {
		return c.inicio.Equal(nueva.inicio) && c.tipo == nueva.tipo
	})
}

func (l *Libreta) validar(nueva Cita) error {
	if err := ValidarInicio(nueva.inicio); err != nil {
		return err
	}
	if l.contieneLaMisma(nueva) {
		return ErrCitaDuplicada
	}
	return Comprobar(l.citas, nueva)
}

func (l *Libreta) Apuntar(nombreTipo string, inicio time.Time) error {
	tipo, err := Buscar(l.tipos, nombreTipo)
	if err != nil {
		return err
	}
	nueva := Cita{inicio: inicio, tipo: tipo}
	if err := l.validar(nueva); err != nil {
		return err
	}
	l.citas = append(l.citas, nueva)
	return nil
}