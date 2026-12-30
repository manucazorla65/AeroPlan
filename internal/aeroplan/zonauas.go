package aeroplan

import "fmt"

const puntosMinimosDeUnAnillo = 4

type AnilloSinAreaError struct {
	Puntos int
}

func (e *AnilloSinAreaError) Error() string {
	return fmt.Sprintf("un anillo con %d puntos no delimita ningún área; hacen falta al menos %d", e.Puntos, puntosMinimosDeUnAnillo)
}

type ZonaUAS struct {
	restriccion Restriccion
	geometria   []Localizacion
}

func newZonaUAS(restriccion Restriccion, geometria []Localizacion) (ZonaUAS, error) {
	if len(geometria) < puntosMinimosDeUnAnillo {
		return ZonaUAS{}, &AnilloSinAreaError{Puntos: len(geometria)}
	}
	return ZonaUAS{restriccion: restriccion, geometria: geometria}, nil
}
