package aeroplan

import (
	"errors"
	"testing"
)

func TestZonaSinArea(t *testing.T) {
	t.Parallel()
	restriccion, err := newRestriccion(RestriccionRequiereAutorizacion, 0, 900, "M", "AGL")
	if err != nil {
		t.Fatalf("la restricción del helipuerto tendría que ser válida: %v", err)
	}
	primero, errPrimero := newLocalizacion(37.169429240000056, -3.6052777799999376)
	segundo, errSegundo := newLocalizacion(37.16939379000007, -3.603699469999981)
	if errPrimero != nil || errSegundo != nil {
		t.Fatalf("los puntos del helipuerto tendrían que ser válidos: %v %v", errPrimero, errSegundo)
	}
	_, err = newZonaUAS(restriccion, []Localizacion{primero, segundo})
	var errAnillo *AnilloSinAreaError
	if !errors.As(err, &errAnillo) {
		t.Errorf("una zona con dos puntos tendría que dar AnilloSinAreaError y da: %v", err)
	}
}
