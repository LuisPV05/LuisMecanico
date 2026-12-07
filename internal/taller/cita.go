package taller

import "time"

type Cita struct {
	inicio time.Time
	tipo   TipoReparacion
}

type TipoReparacion struct {
	nombreEnCatalogo string
	duracion         time.Duration
	usaElevador      bool
}

func (c Cita) Fin() time.Time {
	return FinDeCita(c.inicio, c.tipo.duracion)
}

func (c Cita) OcupaElevadorEn(momento time.Time) bool {
	return c.tipo.usaElevador && !momento.Before(c.inicio) && momento.Before(c.Fin())
}