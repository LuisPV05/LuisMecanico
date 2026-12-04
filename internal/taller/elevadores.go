package taller

import (
	"errors"
	"time"
)

const elevadoresTaller = 3

var ErrSinElevadorLibre = errors.New("no hay ningún elevador libre")

func Ocupados(citas []Cita, inicio, fin time.Time) int {
	instantes := []time.Time{inicio}
	for _, c := range citas {
		if c.Inicio().After(inicio) && c.Inicio().Before(fin) {
			instantes = append(instantes, c.Inicio())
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
	if !nueva.Tipo().UsaElevador() {
		return nil
	}
	if Ocupados(citas, nueva.Inicio(), nueva.Fin()) >= elevadoresTaller {
		return ErrSinElevadorLibre
	}
	return nil
}
