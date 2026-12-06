package taller

import (
	"errors"
	"time"
)

var ErrSinElevadorLibre = errors.New("no hay ningún elevador libre")

func Ocupados(citas []Cita, inicio, fin time.Time) int {
	instantes := []time.Time{inicio}
	for _, c := range citas {
		if c.inicio.After(inicio) && c.inicio.Before(fin) {
			instantes = append(instantes, c.inicio)
		}
	}

	maximo := 0
	for _, instante := range instantes {
		ocupados := 0
		for _, c := range citas {
			if c.OcupaElevadorEn(instante) {
				ocupados++
			}
		}
		maximo = max(maximo, ocupados)
	}
	return maximo
}

func Comprobar(citas []Cita, nueva Cita) error {
	if !nueva.tipo.usaElevador {
		return nil
	}
	if Ocupados(citas, nueva.inicio, nueva.Fin()) >= elevadoresTaller {
		return ErrSinElevadorLibre
	}
	return nil
}