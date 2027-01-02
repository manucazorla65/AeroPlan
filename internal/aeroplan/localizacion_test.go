package aeroplan

import (
	"errors"
	"testing"
)

func TestLocalizacionValida(t *testing.T) {
	t.Parallel()
	if _, err := newLocalizacion(37.1773, -3.5986); err != nil {
		t.Errorf("Granada tiene que ser una localización válida: %v", err)
	}
}

func TestLocalizacionFueraDeRango(t *testing.T) {
	t.Parallel()
	casos := map[string]struct {
		latitud, longitud float64
		esperado          any
	}{
		"latitud por encima de 90":    {91, -3.5986, new(*LatitudFueraDeRangoError)},
		"latitud por debajo de -90":   {-91, -3.5986, new(*LatitudFueraDeRangoError)},
		"longitud por encima de 180":  {37.1773, 181, new(*LongitudFueraDeRangoError)},
		"longitud por debajo de -180": {37.1773, -181, new(*LongitudFueraDeRangoError)},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			_, err := newLocalizacion(caso.latitud, caso.longitud)
			if !errors.As(err, caso.esperado) {
				t.Errorf("con (%v, %v) se esperaba %T y da: %v", caso.latitud, caso.longitud, caso.esperado, err)
			}
		})
	}
}
