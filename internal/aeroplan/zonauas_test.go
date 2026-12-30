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

func TestHuecoSinArea(t *testing.T) {
	t.Parallel()
	restriccion, err := newRestriccion(RestriccionRequiereAutorizacion, 90, 900, "M", "AGL")
	if err != nil {
		t.Fatalf("la restricción del hidropuerto Luis Mingorance tendría que ser válida: %v", err)
	}
	contorno := anilloDeENAIRE(t, contornoDelHidropuertoLuisMingorance())
	hueco := anilloDeENAIRE(t, [][2]float64{
		{-6.2885255779999625, 38.75975130300003},
		{-6.220458158999975, 38.75414039000003},
		{-6.214410832999931, 38.79893143100003},
	})
	_, err = newZonaUAS(restriccion, contorno, hueco)
	var errAnillo *AnilloSinAreaError
	if !errors.As(err, &errAnillo) {
		t.Errorf("una zona con un hueco de tres puntos tendría que dar AnilloSinAreaError y da: %v", err)
	}
}

func anilloDeENAIRE(t *testing.T, coordenadas [][2]float64) []Localizacion {
	t.Helper()
	anillo := make([]Localizacion, 0, len(coordenadas))
	for _, coordenada := range coordenadas {
		localizacion, err := newLocalizacion(coordenada[1], coordenada[0])
		if err != nil {
			t.Fatalf("el punto %v de ENAIRE tendría que ser válido: %v", coordenada, err)
		}
		anillo = append(anillo, localizacion)
	}
	return anillo
}

func TestZonaContieneLocalizacion(t *testing.T) {
	t.Parallel()
	restriccion, err := newRestriccion(RestriccionRequiereAutorizacion, 90, 900, "M", "AGL")
	if err != nil {
		t.Fatalf("la restricción del hidropuerto Luis Mingorance tendría que ser válida: %v", err)
	}
	contorno := anilloDeENAIRE(t, contornoDelHidropuertoLuisMingorance())
	hueco := anilloDeENAIRE(t, [][2]float64{
		{-6.2885255779999625, 38.75975130300003},
		{-6.220458158999975, 38.75414039000003},
		{-6.214410832999931, 38.79893143100003},
		{-6.2825203709999755, 38.804545811000025},
		{-6.2885255779999625, 38.75975130300003},
	})
	zona, err := newZonaUAS(restriccion, contorno, hueco)
	if err != nil {
		t.Fatalf("la zona del hidropuerto Luis Mingorance tendría que ser válida: %v", err)
	}
	casos := map[string]struct {
		latitud, longitud float64
		esperado          bool
	}{
		"entre el contorno y el hueco está en la zona": {38.80218, -6.20946, true},
		"en el centro del hueco no está en la zona":    {38.77934, -6.25148, false},
		"en Granada no está en la zona":                {37.1773, -3.5986, false},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			punto, err := newLocalizacion(caso.latitud, caso.longitud)
			if err != nil {
				t.Fatalf("el punto tendría que ser válido: %v", err)
			}
			if zona.contiene(punto) != caso.esperado {
				t.Errorf("con (%v, %v) se esperaba %v", caso.latitud, caso.longitud, caso.esperado)
			}
		})
	}
}

func contornoDelHidropuertoLuisMingorance() [][2]float64 {
	return [][2]float64{
		{-6.204507718999935, 38.80542795900004},
		{-6.212015770999926, 38.74626571400006},
		{-6.298446163999927, 38.75295429800008},
		{-6.291008854999973, 38.81212200300007},
		{-6.204507718999935, 38.80542795900004},
	}
}
