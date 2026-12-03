package dermallorente

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// EnfermedadPiel es un objeto valor que identifica la afección cutánea que
// padece el usuario. Cada enfermedad se ve afectada por un conjunto distinto
// de factores ambientales.
type EnfermedadPiel string

const (
	Psoriasis  EnfermedadPiel = "Psoriasis"
	Dermatitis EnfermedadPiel = "Dermatitis"
)

// FactorAmbiental es un objeto valor que identifica cada una de las
// condiciones ambientales que se extraen de las fuentes de datos y que pueden
// afectar a una enfermedad de la piel. Los contaminantes se tratan como
// factores independientes porque cada enfermedad es sensible a unos distintos.
type FactorAmbiental string

const (
	FactorHumedad     FactorAmbiental = "Humedad"
	FactorTemperatura FactorAmbiental = "Temperatura"
	FactorRadiacionUV FactorAmbiental = "RadiacionUV"
	FactorNO2         FactorAmbiental = "NO2"
	FactorSO2         FactorAmbiental = "SO2"
	FactorPM25        FactorAmbiental = "PM2.5"
	FactorPM10        FactorAmbiental = "PM10"
	FactorCO          FactorAmbiental = "CO"
)

// ErrEnfermedadDesconocida se devuelve cuando se pide una enfermedad de la
// piel que el sistema no sabe valorar.
var ErrEnfermedadDesconocida = errors.New("enfermedad de la piel desconocida")

var factoresPorEnfermedad = map[EnfermedadPiel][]FactorAmbiental{
	Psoriasis: {
		FactorHumedad,
		FactorTemperatura,
		FactorRadiacionUV,
		FactorNO2,
		FactorPM25,
		FactorPM10,
		FactorCO,
	},
	Dermatitis: {
		FactorHumedad,
		FactorTemperatura,
		FactorRadiacionUV,
		FactorNO2,
		FactorSO2,
	},
}

// NuevaEnfermedadPiel obtiene la enfermedad a partir del nombre que introduce
// el usuario, sin distinguir mayúsculas ni espacios en los extremos.
func NuevaEnfermedadPiel(nombre string) (EnfermedadPiel, error) {
	nombre = strings.TrimSpace(nombre)
	for enfermedad := range factoresPorEnfermedad {
		if strings.EqualFold(string(enfermedad), nombre) {
			return enfermedad, nil
		}
	}
	return "", fmt.Errorf("%w: %q", ErrEnfermedadDesconocida, nombre)
}

// Factores devuelve los factores ambientales que afectan a la enfermedad.
// Se devuelve una copia para que nadie pueda modificar la relación desde fuera.
func (e EnfermedadPiel) Factores() []FactorAmbiental {
	return slices.Clone(factoresPorEnfermedad[e])
}

// LeAfecta indica si el factor ambiental hay que tenerlo en cuenta al valorar
// las condiciones para la enfermedad.
func (e EnfermedadPiel) LeAfecta(factor FactorAmbiental) bool {
	return slices.Contains(factoresPorEnfermedad[e], factor)
}
