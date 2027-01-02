package aeroplan

import "fmt"

type Licencia string

const (
	A1A3 Licencia = "A1/A3"
	A2   Licencia = "A2"
	STS  Licencia = "STS"
)

type Categoria string

const (
	CategoriaAbierta    Categoria = "abierta"
	CategoriaEspecifica Categoria = "específica"
)

type LicenciaDesconocidaError struct {
	Licencia Licencia
}

func (e *LicenciaDesconocidaError) Error() string {
	return fmt.Sprintf("la licencia %q no existe para pilotos de UAS", e.Licencia)
}

func (l Licencia) categoria() (Categoria, error) {
	switch l {
	case A1A3, A2:
		return CategoriaAbierta, nil
	case STS:
		return CategoriaEspecifica, nil
	}
	return "", &LicenciaDesconocidaError{Licencia: l}
}
