package aeroplan

import (
	"fmt"
	"strings"
)

type TipoRestriccion string

const (
	RestriccionProhibida            TipoRestriccion = "prohibida"
	RestriccionRequiereAutorizacion TipoRestriccion = "requiere autorización"
	RestriccionCondicionada         TipoRestriccion = "condicionada"
)

const (
	tipoENAIRERequiereAutorizacion = "REQ_AUTHORIZATION"
	tipoENAIRECondicionada         = "CONDITIONAL"
	prefijoENAIREProhibida         = "P-"
)

const AlturaMaximaLegal float64 = 120.0

type TipoRestriccionDesconocidoError struct {
	Tipo string
}

func (e *TipoRestriccionDesconocidoError) Error() string {
	return fmt.Sprintf("el tipo de restricción %q no aparece en los datos de ENAIRE", e.Tipo)
}

type Restriccion struct {
	alturaMaximaZona float64
	tipo             TipoRestriccion
}

func tipoRestriccionDeENAIRE(tipo, propiedadesExtendidas string) (TipoRestriccion, error) {
	if strings.HasPrefix(propiedadesExtendidas, prefijoENAIREProhibida) {
		return RestriccionProhibida, nil
	}
	switch tipo {
	case tipoENAIRERequiereAutorizacion:
		return RestriccionRequiereAutorizacion, nil
	case tipoENAIRECondicionada:
		return RestriccionCondicionada, nil
	}
	return "", &TipoRestriccionDesconocidoError{Tipo: tipo}
}
