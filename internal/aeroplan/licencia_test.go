package aeroplan

import (
	"errors"
	"testing"
)

func TestCategoriaDeLaLicencia(t *testing.T) {
	t.Parallel()
	casos := map[string]struct {
		licencia Licencia
		esperada Categoria
	}{
		"A1/A3 vuela en categoría abierta":  {A1A3, CategoriaAbierta},
		"A2 vuela en categoría abierta":     {A2, CategoriaAbierta},
		"STS vuela en categoría específica": {STS, CategoriaEspecifica},
	}
	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			t.Parallel()
			obtenida, err := caso.licencia.categoria()
			if err != nil || obtenida != caso.esperada {
				t.Errorf("se esperaba %q y da %q, %v", caso.esperada, obtenida, err)
			}
		})
	}
}

func TestLicenciaDesconocida(t *testing.T) {
	t.Parallel()
	_, err := Licencia("B1").categoria()
	var errLicencia *LicenciaDesconocidaError
	if !errors.As(err, &errLicencia) {
		t.Errorf("una licencia que no existe tendría que dar LicenciaDesconocidaError y da: %v", err)
	}
}
