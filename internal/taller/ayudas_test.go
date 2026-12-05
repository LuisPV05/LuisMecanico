package taller

import "time"

func Fecha(dia, hora, minuto int) time.Time {
	return time.Date(2026, time.November, dia, hora, minuto, 0, 0, time.UTC)
}

func Tipo(nombre string, minutos int, usaElevador bool) TipoReparacion {
	return NuevoTipo(nombre, time.Duration(minutos)*time.Minute, usaElevador)
}

func CitaDe(inicio time.Time, minutos int) Cita {
	return citaConTipo(Tipo("Mantenimiento básico", minutos, true), inicio)
}

func CitaSinElevador(inicio time.Time, minutos int) Cita {
	return citaConTipo(Tipo("Reemplazo de la batería", minutos, false), inicio)
}

func CitasALaVez(cantidad int, inicio time.Time, minutos int) []Cita {
	citas := make([]Cita, cantidad)
	for i := range citas {
		citas[i] = CitaDe(inicio, minutos)
	}
	return citas
}

func citaConTipo(tipo TipoReparacion, inicio time.Time) Cita {
	creada, err := NuevaCita([]TipoReparacion{tipo}, tipo.Nombre(), inicio)
	if err != nil {
		panic(err)
	}
	return creada
}
