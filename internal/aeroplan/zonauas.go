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
	contorno    []Localizacion
	huecos      [][]Localizacion
}

func newZonaUAS(restriccion Restriccion, contorno []Localizacion, huecos ...[]Localizacion) (ZonaUAS, error) {
	for _, anillo := range append([][]Localizacion{contorno}, huecos...) {
		if len(anillo) < puntosMinimosDeUnAnillo {
			return ZonaUAS{}, &AnilloSinAreaError{Puntos: len(anillo)}
		}
	}
	return ZonaUAS{restriccion: restriccion, contorno: contorno, huecos: huecos}, nil
}
