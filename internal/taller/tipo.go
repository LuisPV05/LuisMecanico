package taller

import "time"

func NuevoTipo(nombre string, duracion time.Duration, usaElevador bool) TipoReparacion {
	return TipoReparacion{nombreEnCatalogo: nombre, duracion: duracion, usaElevador: usaElevador}
}

func (t TipoReparacion) Nombre() string {
	return t.nombreEnCatalogo
}

func (t TipoReparacion) Duracion() time.Duration {
	return t.duracion
}

func (t TipoReparacion) UsaElevador() bool {
	return t.usaElevador
}