package taller

import (
	"errors"
	"time"
)

var (
	ErrDomingo        = errors.New("el taller no abre en domingo")
	ErrFueraDeHorario = errors.New("la hora está fuera del horario del taller")
)

func validarDia(c Cita) error {
	if c.inicio.Weekday() == time.Sunday {
		return ErrDomingo
	}
	return nil
}

func validarHora(c Cita) error {
	if c.inicio.Hour() < horaApertura || c.inicio.Hour() >= horaCierre {
		return ErrFueraDeHorario
	}
	return nil
}

func cierreDelDia(momento time.Time) time.Time {
	return time.Date(momento.Year(), momento.Month(), momento.Day(), horaCierre, 0, 0, 0, momento.Location())
}

func siguienteApertura(momento time.Time) time.Time {
	dia := momento.AddDate(0, 0, 1)
	if dia.Weekday() == time.Sunday {
		dia = dia.AddDate(0, 0, 1)
	}
	return time.Date(dia.Year(), dia.Month(), dia.Day(), horaApertura, 0, 0, 0, momento.Location())
}

func finDeCita(inicio time.Time, duracion time.Duration) time.Time {
	disponible := cierreDelDia(inicio).Sub(inicio)
	if duracion <= disponible {
		return inicio.Add(duracion)
	}
	return finDeCita(siguienteApertura(inicio), duracion-disponible)
}
