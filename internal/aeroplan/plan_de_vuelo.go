package aeroplan

import (
	"encoding/json"
	"fmt"
	"os"
)

type PlanSinZonasError struct {
	Ficheros []string
}

func (e *PlanSinZonasError) Error() string {
	return fmt.Sprintf("los ficheros %v no tienen ninguna zona UAS", e.Ficheros)
}

type zonaDeENAIRE struct {
	Geometry struct {
		Coordinates [][][2]float64 `json:"coordinates"`
	} `json:"geometry"`
	Properties struct {
		UASZone struct {
			Type               string `json:"type"`
			ExtendedProperties string `json:"extendedProperties"`
		} `json:"UASZone"`
		VerticalLayer struct {
			Lower          float64 `json:"lower"`
			Upper          float64 `json:"upper"`
			LowerReference string  `json:"lowerReference"`
			UOM            string  `json:"UOM"`
		} `json:"verticalLayer"`
	} `json:"properties"`
}

type PlanDeVuelo struct {
	zonasUAS []ZonaUAS
}

func NewPlanDeVuelo(ficheros ...string) (PlanDeVuelo, error) {
	var zonas []ZonaUAS
	leidas := make(map[string]bool)
	for _, fichero := range ficheros {
		contenido, err := os.ReadFile(fichero)
		if err != nil {
			return PlanDeVuelo{}, err
		}
		var coleccion struct {
			Features []json.RawMessage `json:"features"`
		}
		if err := json.Unmarshal(contenido, &coleccion); err != nil {
			return PlanDeVuelo{}, fmt.Errorf("%s: %w", fichero, err)
		}
		for _, datos := range coleccion.Features {
			if leidas[string(datos)] {
				continue
			}
			leidas[string(datos)] = true
			zona, err := newZonaUASDeENAIRE(datos)
			if err != nil {
				return PlanDeVuelo{}, fmt.Errorf("%s: %w", fichero, err)
			}
			zonas = append(zonas, zona)
		}
	}
	if len(zonas) == 0 {
		return PlanDeVuelo{}, &PlanSinZonasError{Ficheros: ficheros}
	}
	return PlanDeVuelo{zonasUAS: zonas}, nil
}

func newZonaUASDeENAIRE(datos []byte) (ZonaUAS, error) {
	var zona zonaDeENAIRE
	if err := json.Unmarshal(datos, &zona); err != nil {
		return ZonaUAS{}, err
	}
	tipo, err := tipoRestriccionDeENAIRE(zona.Properties.UASZone.Type, zona.Properties.UASZone.ExtendedProperties)
	if err != nil {
		return ZonaUAS{}, err
	}
	alturas := zona.Properties.VerticalLayer
	restriccion, err := newRestriccion(tipo, alturas.Lower, alturas.Upper, alturas.UOM, alturas.LowerReference)
	if err != nil {
		return ZonaUAS{}, err
	}
	anillos := make([][]Localizacion, 0, len(zona.Geometry.Coordinates))
	for _, coordenadas := range zona.Geometry.Coordinates {
		anillo := make([]Localizacion, 0, len(coordenadas))
		for _, coordenada := range coordenadas {
			localizacion, err := newLocalizacion(coordenada[1], coordenada[0])
			if err != nil {
				return ZonaUAS{}, err
			}
			anillo = append(anillo, localizacion)
		}
		anillos = append(anillos, anillo)
	}
	if len(anillos) == 0 {
		return ZonaUAS{}, &AnilloSinAreaError{}
	}
	return newZonaUAS(restriccion, anillos[0], anillos[1:]...)
}

func (p PlanDeVuelo) restriccionEn(punto Localizacion) (Restriccion, bool) {
	var aplicable Restriccion
	encontrada := false
	for _, zona := range p.zonasUAS {
		if zona.contiene(punto) && (!encontrada || zona.restriccion.masRestrictivaQue(aplicable)) {
			aplicable, encontrada = zona.restriccion, true
		}
	}
	return aplicable, encontrada
}

type Condiciones struct {
	SePuedeVolar    bool
	AlturaLibre     float64
	NecesitaPermiso bool
}

func (p PlanDeVuelo) Evaluar(encargo Encargo, licencia Licencia) (Condiciones, error) {
	categoria, err := licencia.categoria()
	if err != nil {
		return Condiciones{}, err
	}
	restriccion, encontrada := p.restriccionEn(encargo.localizacion)
	if !encontrada {
		return Condiciones{SePuedeVolar: true, AlturaLibre: AlturaMaximaLegal}, nil
	}
	alturaLibre := restriccion.alturaLibre()
	switch restriccion.tipo {
	case RestriccionProhibida:
		return Condiciones{SePuedeVolar: alturaLibre > 0, AlturaLibre: alturaLibre}, nil
	case RestriccionCondicionada:
		return Condiciones{SePuedeVolar: true, AlturaLibre: alturaLibre, NecesitaPermiso: categoria == CategoriaEspecifica}, nil
	}
	return Condiciones{SePuedeVolar: true, AlturaLibre: alturaLibre, NecesitaPermiso: true}, nil
}
