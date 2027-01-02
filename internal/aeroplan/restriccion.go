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

const (
	unidadENAIREMetros          = "M"
	unidadENAIREPies            = "FT"
	unidadENAIRESinUnidad       = ""
	referenciaENAIRENivelDelMar = "AMSL"
	metrosPorPie                = 0.3048
)

const AlturaMaximaLegal float64 = 120.0

type TipoRestriccionDesconocidoError struct {
	Tipo string
}

type UnidadDeAlturaDesconocidaError struct {
	Unidad string
}

func (e *UnidadDeAlturaDesconocidaError) Error() string {
	return fmt.Sprintf("la unidad de altura %q no aparece en los datos de ENAIRE", e.Unidad)
}

type FranjaDeAlturasInvalidaError struct {
	Inferior, Superior float64
}

func (e *FranjaDeAlturasInvalidaError) Error() string {
	return fmt.Sprintf("la franja de %v a %v metros no es válida", e.Inferior, e.Superior)
}

func (e *TipoRestriccionDesconocidoError) Error() string {
	return fmt.Sprintf("el tipo de restricción %q no aparece en los datos de ENAIRE", e.Tipo)
}

type Restriccion struct {
	tipo           TipoRestriccion
	alturaInferior float64
	alturaSuperior float64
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

func newRestriccion(tipo TipoRestriccion, inferior, superior float64, unidad, referenciaInferior string) (Restriccion, error) {
	var metrosPorUnidad float64
	switch unidad {
	case unidadENAIREMetros, unidadENAIRESinUnidad:
		metrosPorUnidad = 1
	case unidadENAIREPies:
		metrosPorUnidad = metrosPorPie
	default:
		return Restriccion{}, &UnidadDeAlturaDesconocidaError{Unidad: unidad}
	}
	inferior, superior = inferior*metrosPorUnidad, superior*metrosPorUnidad
	if referenciaInferior == referenciaENAIRENivelDelMar {
		inferior = 0
	}
	if inferior < 0 || superior < inferior {
		return Restriccion{}, &FranjaDeAlturasInvalidaError{Inferior: inferior, Superior: superior}
	}
	return Restriccion{tipo: tipo, alturaInferior: inferior, alturaSuperior: superior}, nil
}

func (r Restriccion) alturaLibre() float64 {
	return min(r.alturaInferior, AlturaMaximaLegal)
}

func (r Restriccion) masRestrictivaQue(otra Restriccion) bool {
	if r.tipo != otra.tipo {
		return r.tipo == RestriccionProhibida || (r.tipo == RestriccionRequiereAutorizacion && otra.tipo == RestriccionCondicionada)
	}
	return r.alturaLibre() < otra.alturaLibre()
}
