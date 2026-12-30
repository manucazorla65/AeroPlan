package aeroplan

import (
	"errors"
	"io/fs"
	"testing"
)

const zonasRealesDeENAIRE = "../../datos/enaire/zonas.json"

func TestPlanDeVueloConZonasReales(t *testing.T) {
	t.Parallel()
	if _, err := NewPlanDeVuelo(zonasRealesDeENAIRE); err != nil {
		t.Errorf("las zonas reales de ENAIRE tendrían que formar un plan de vuelo válido: %v", err)
	}
}

func TestPlanDeVueloSinZonasRepetidas(t *testing.T) {
	t.Parallel()
	unaVez, errUnaVez := NewPlanDeVuelo(zonasRealesDeENAIRE)
	dosVeces, errDosVeces := NewPlanDeVuelo(zonasRealesDeENAIRE, zonasRealesDeENAIRE)
	if errUnaVez != nil || errDosVeces != nil {
		t.Fatalf("las zonas reales de ENAIRE tendrían que formar un plan de vuelo válido: %v %v", errUnaVez, errDosVeces)
	}
	if len(dosVeces.zonasUAS) != len(unaVez.zonasUAS) {
		t.Errorf("leer dos veces las mismas zonas da %d zonas en vez de %d", len(dosVeces.zonasUAS), len(unaVez.zonasUAS))
	}
}

func TestPlanDeVueloSinZonas(t *testing.T) {
	t.Parallel()
	casos := map[string]struct {
		ficheros []string
		esperado any
	}{
		"un fichero que no existe": {[]string{"../../datos/enaire/no-existe.json"}, new(*fs.PathError)},
		"ningún fichero":           {nil, new(*PlanSinZonasError)},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			_, err := NewPlanDeVuelo(caso.ficheros...)
			if !errors.As(err, caso.esperado) {
				t.Errorf("se esperaba %T y da: %v", caso.esperado, err)
			}
		})
	}
}

func TestRestriccionMasRestrictivaEnUnaLocalizacion(t *testing.T) {
	t.Parallel()
	plan, err := NewPlanDeVuelo(zonasRealesDeENAIRE)
	if err != nil {
		t.Fatalf("las zonas reales de ENAIRE tendrían que formar un plan de vuelo válido: %v", err)
	}
	casos := map[string]struct {
		latitud, longitud float64
		tipo              TipoRestriccion
		alturaLibre       float64
	}{
		"en el aeródromo de Armilla manda su zona desde el suelo y no la ATZ": {37.13322, -3.63578, RestriccionRequiereAutorizacion, 0},
		"en la central de Cofrentes no se puede volar":                        {39.21109, -1.05278, RestriccionProhibida, 0},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			punto, err := newLocalizacion(caso.latitud, caso.longitud)
			if err != nil {
				t.Fatalf("el punto tendría que ser válido: %v", err)
			}
			restriccion, encontrada := plan.restriccionEn(punto)
			if !encontrada || restriccion.tipo != caso.tipo || restriccion.alturaLibre() != caso.alturaLibre {
				t.Errorf("se esperaba %q con %v m libres y da %q con %v m (encontrada: %v)", caso.tipo, caso.alturaLibre, restriccion.tipo, restriccion.alturaLibre(), encontrada)
			}
		})
	}
}

func TestLocalizacionFueraDeTodasLasZonas(t *testing.T) {
	t.Parallel()
	plan, err := NewPlanDeVuelo(zonasRealesDeENAIRE)
	if err != nil {
		t.Fatalf("las zonas reales de ENAIRE tendrían que formar un plan de vuelo válido: %v", err)
	}
	madrid, err := newLocalizacion(40.4168, -3.7038)
	if err != nil {
		t.Fatalf("el punto tendría que ser válido: %v", err)
	}
	if _, encontrada := plan.restriccionEn(madrid); encontrada {
		t.Errorf("un punto de Madrid no está en ninguna zona del extracto de Granada y Cofrentes")
	}
}
