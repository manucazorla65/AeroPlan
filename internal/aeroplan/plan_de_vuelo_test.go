package aeroplan

import (
	"errors"
	"io/fs"
	"testing"
	"time"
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

func TestCondicionesDeUnEncargo(t *testing.T) {
	t.Parallel()
	plan, err := NewPlanDeVuelo(zonasRealesDeENAIRE)
	if err != nil {
		t.Fatalf("las zonas reales de ENAIRE tendrían que formar un plan de vuelo válido: %v", err)
	}
	fecha := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)
	casos := map[string]struct {
		latitud, longitud float64
		licencia          Licencia
		esperadas         Condiciones
	}{
		"en la central de Cofrentes no se puede volar":                       {39.21109, -1.05278, A2, Condiciones{SePuedeVolar: false, AlturaLibre: 0}},
		"en el aeródromo de Armilla hace falta permiso desde el suelo":       {37.13322, -3.63578, A1A3, Condiciones{SePuedeVolar: true, AlturaLibre: 0, NecesitaPermiso: true}},
		"junto a una vía de ADIF en categoría abierta se consulta a ADIF":    {37.24137, -3.91545, A1A3, Condiciones{SePuedeVolar: true, AlturaLibre: 0, NecesitaPermiso: false}},
		"junto a una vía de ADIF en categoría específica hace falta permiso": {37.24137, -3.91545, STS, Condiciones{SePuedeVolar: true, AlturaLibre: 0, NecesitaPermiso: true}},
		"fuera de todas las zonas se vuela libre hasta 120 m":                {40.4168, -3.7038, A2, Condiciones{SePuedeVolar: true, AlturaLibre: AlturaMaximaLegal}},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			encargo, err := NewEncargo(caso.latitud, caso.longitud, fecha)
			if err != nil {
				t.Fatalf("el encargo tendría que ser válido: %v", err)
			}
			obtenidas, err := plan.Evaluar(encargo, caso.licencia)
			if err != nil || obtenidas != caso.esperadas {
				t.Errorf("se esperaba %+v y da %+v, %v", caso.esperadas, obtenidas, err)
			}
		})
	}
}

func TestEncargoConLicenciaDesconocida(t *testing.T) {
	t.Parallel()
	plan, err := NewPlanDeVuelo(zonasRealesDeENAIRE)
	if err != nil {
		t.Fatalf("las zonas reales de ENAIRE tendrían que formar un plan de vuelo válido: %v", err)
	}
	encargo, err := NewEncargo(37.13322, -3.63578, time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC))
	if err != nil {
		t.Fatalf("el encargo tendría que ser válido: %v", err)
	}
	_, err = plan.Evaluar(encargo, Licencia("B1"))
	var errLicencia *LicenciaDesconocidaError
	if !errors.As(err, &errLicencia) {
		t.Errorf("una licencia que no existe tendría que dar LicenciaDesconocidaError y da: %v", err)
	}
}
