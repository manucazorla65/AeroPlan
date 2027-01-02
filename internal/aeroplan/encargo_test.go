package aeroplan

import (
	"errors"
	"testing"
	"time"
)

func TestEncargoEnUnaLocalizacionImposible(t *testing.T) {
	t.Parallel()
	fecha := time.Date(2027, time.January, 15, 0, 0, 0, 0, time.UTC)
	_, err := NewEncargo(91, -3.5986, fecha)
	var errLatitud *LatitudFueraDeRangoError
	if !errors.As(err, &errLatitud) {
		t.Errorf("un encargo con latitud 91 tendría que dar LatitudFueraDeRangoError y da: %v", err)
	}
}
