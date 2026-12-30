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
