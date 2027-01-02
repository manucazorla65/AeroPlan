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

func (z ZonaUAS) contiene(punto Localizacion) bool {
	if !anilloContiene(z.contorno, punto) {
		return false
	}
	for _, hueco := range z.huecos {
		if anilloContiene(hueco, punto) {
			return false
		}
	}
	return true
}

func anilloContiene(anillo []Localizacion, punto Localizacion) bool {
	dentro := false
	for i, j := 0, len(anillo)-1; i < len(anillo); j, i = i, i+1 {
		a, b := anillo[i], anillo[j]
		cruzaLaLatitud := (a.latitud > punto.latitud) != (b.latitud > punto.latitud)
		if cruzaLaLatitud && punto.longitud < a.longitud+(b.longitud-a.longitud)*(punto.latitud-a.latitud)/(b.latitud-a.latitud) {
			dentro = !dentro
		}
	}
	return dentro
}
