package aeroplan

import (
	"fmt"
	"math"
)

const (
	latitudMaxima  = 90.0
	longitudMaxima = 180.0
)

type LatitudFueraDeRangoError struct {
	Latitud float64
}

func (e *LatitudFueraDeRangoError) Error() string {
	return fmt.Sprintf("la latitud es %v y tiene que estar entre -%v y %v", e.Latitud, latitudMaxima, latitudMaxima)
}

type LongitudFueraDeRangoError struct {
	Longitud float64
}

func (e *LongitudFueraDeRangoError) Error() string {
	return fmt.Sprintf("la longitud es %v y tiene que estar entre -%v y %v", e.Longitud, longitudMaxima, longitudMaxima)
}

type Localizacion struct {
	latitud  float64
	longitud float64
}

func newLocalizacion(latitud, longitud float64) (Localizacion, error) {
	if math.Abs(latitud) > latitudMaxima {
		return Localizacion{}, &LatitudFueraDeRangoError{Latitud: latitud}
	}
	if math.Abs(longitud) > longitudMaxima {
		return Localizacion{}, &LongitudFueraDeRangoError{Longitud: longitud}
	}
	return Localizacion{latitud: latitud, longitud: longitud}, nil
}
