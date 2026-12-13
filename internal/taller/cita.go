package taller

import "time"

type TipoReparacion struct {
	nombreEnCatalogo string
	duracion         time.Duration
	usaElevador      bool
}

type Cita struct {
	matricula string
	inicio    time.Time
	tipo      TipoReparacion
}

func (c Cita) fin() time.Time {
	return finDeCita(c.inicio, c.tipo.duracion)
}

func (c Cita) abarca(momento time.Time) bool {
	return !momento.Before(c.inicio) && momento.Before(c.fin())
}

func (c Cita) ocupaElevadorEn(momento time.Time) bool {
	return c.tipo.usaElevador && c.abarca(momento)
}

func (c Cita) solapaMismoCoche(otra Cita) bool {
	return c.matricula == otra.matricula && c.inicio.Before(otra.fin()) && otra.inicio.Before(c.fin())
}
