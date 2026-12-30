package aeroplan

import (
	"errors"
	"testing"
)

func TestTipoRestriccionDeENAIRE(t *testing.T) {
	t.Parallel()
	casos := map[string]struct {
		tipo, propiedadesExtendidas string
		esperado                    TipoRestriccion
	}{
		"en una CTR hay que pedir autorización":         {"REQ_AUTHORIZATION", "CTR", RestriccionRequiereAutorizacion},
		"en una zona P- no se puede volar":              {"REQ_AUTHORIZATION", "P-Prohibida", RestriccionProhibida},
		"en una vía de ADIF el vuelo está condicionado": {"CONDITIONAL", "", RestriccionCondicionada},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			obtenido, err := tipoRestriccionDeENAIRE(caso.tipo, caso.propiedadesExtendidas)
			if err != nil || obtenido != caso.esperado {
				t.Errorf("se esperaba %q y da %q, %v", caso.esperado, obtenido, err)
			}
		})
	}
}

func TestTipoRestriccionDesconocido(t *testing.T) {
	t.Parallel()
	_, err := tipoRestriccionDeENAIRE("NO_RESTRICTION", "")
	var errTipo *TipoRestriccionDesconocidoError
	if !errors.As(err, &errTipo) {
		t.Errorf("un tipo que no usa ENAIRE tendría que dar TipoRestriccionDesconocidoError y da: %v", err)
	}
}

func TestAlturaLibre(t *testing.T) {
	t.Parallel()
	casos := map[string]struct {
		inferior, superior float64
		unidad, referencia string
		esperada           float64
	}{
		"en el helipuerto del Clínico San Cecilio se vuela libre hasta 90 m": {90, 900, "M", "AGL", 90},
		"en el aeródromo de Armilla no hay altura libre":                     {0, 900, "M", "AGL", 0},
		"en una RVF en pies no hay altura libre":                             {0, 3000, "FT", "AGL", 0},
		"en LER71A, referida al nivel del mar, se cuenta desde el suelo":     {305, 3048, "M", "AMSL", 0},
		"en la zona urbana NPDRID, sin unidad, se toma en metros":            {0, 900, "", "AGL", 0},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			restriccion, err := newRestriccion(RestriccionRequiereAutorizacion, caso.inferior, caso.superior, caso.unidad, caso.referencia)
			if err != nil || restriccion.alturaLibre() != caso.esperada {
				t.Errorf("se esperaba %v m libres y da %v, %v", caso.esperada, restriccion.alturaLibre(), err)
			}
		})
	}
}

func TestRestriccionConAlturasImposibles(t *testing.T) {
	t.Parallel()
	casos := map[string]struct {
		inferior, superior float64
		unidad             string
		esperado           any
	}{
		"una unidad que no usa ENAIRE":                 {0, 900, "KM", new(*UnidadDeAlturaDesconocidaError)},
		"la altura inferior por encima de la superior": {900, 90, "M", new(*FranjaDeAlturasInvalidaError)},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			_, err := newRestriccion(RestriccionRequiereAutorizacion, caso.inferior, caso.superior, caso.unidad, "AGL")
			if !errors.As(err, caso.esperado) {
				t.Errorf("se esperaba %T y da: %v", caso.esperado, err)
			}
		})
	}
}

func TestRestriccionMasRestrictiva(t *testing.T) {
	t.Parallel()
	cofrentes, errCofrentes := newRestriccion(RestriccionProhibida, 0, 5243, "M", "AGL")
	armilla, errArmilla := newRestriccion(RestriccionRequiereAutorizacion, 0, 900, "M", "AGL")
	ctrGranada, errCTR := newRestriccion(RestriccionRequiereAutorizacion, 60, 305, "M", "AGL")
	viaDeADIF, errADIF := newRestriccion(RestriccionCondicionada, 0, 120, "M", "AGL")
	if err := errors.Join(errCofrentes, errArmilla, errCTR, errADIF); err != nil {
		t.Fatalf("las restricciones reales de ENAIRE tendrían que ser válidas: %v", err)
	}
	casos := map[string]struct {
		una, otra Restriccion
		esperado  bool
	}{
		"una zona prohibida lo es más que una que requiere autorización": {cofrentes, armilla, true},
		"requerir autorización lo es más que estar condicionada":         {ctrGranada, viaDeADIF, true},
		"con el mismo tipo lo es más la que deja menos altura libre":     {armilla, ctrGranada, true},
		"con el mismo tipo no lo es la que deja más altura libre":        {ctrGranada, armilla, false},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			if caso.una.masRestrictivaQue(caso.otra) != caso.esperado {
				t.Errorf("se esperaba %v", caso.esperado)
			}
		})
	}
}
