package aeroplan

import "time"

type Encargo struct {
	localizacion Localizacion
	fecha        time.Time
}

func NewEncargo(latitud, longitud float64, fecha time.Time) (Encargo, error) {
	localizacion, err := newLocalizacion(latitud, longitud)
	if err != nil {
		return Encargo{}, err
	}
	return Encargo{localizacion: localizacion, fecha: fecha}, nil
}
