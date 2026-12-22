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
