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

func CrearCita(tipos []TipoReparacion, nombreTipo string, inicio time.Time) (Cita, error) {
	encontrado, err := Buscar(tipos, nombreTipo)
	if err != nil {
		return Cita{}, err
	}
	if encontrado.Duracion() <= 0 {
		return Cita{}, ErrDuracionInvalida
	}
	return Cita{inicio: inicio, tipo: encontrado}, nil
}

func (c Cita) Inicio() time.Time {
	return c.inicio
}

func (c Cita) Tipo() TipoReparacion {
	return c.tipo
}

func (c Cita) Fin() time.Time {
	return FinDeCita(c.inicio, c.tipo.Duracion())
}

func (c Cita) OcupaElevadorEn(momento time.Time) bool {
	return c.tipo.UsaElevador() && !momento.Before(c.inicio) && momento.Before(c.Fin())
}