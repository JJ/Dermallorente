package dermallorente

import (
	"errors"
	"slices"
	"testing"
)

func TestNuevaEnfermedadPielReconoceEnfermedadesConocidas(t *testing.T) {
	casos := map[string]EnfermedadPiel{
		"Psoriasis":     Psoriasis,
		"psoriasis":     Psoriasis,
		"  PSORIASIS  ": Psoriasis,
		"Dermatitis":    Dermatitis,
		"dermatitis":    Dermatitis,
	}

	for nombre, esperada := range casos {
		obtenida, err := NuevaEnfermedadPiel(nombre)
		if err != nil {
			t.Errorf("NuevaEnfermedadPiel(%q) devolvió error: %v", nombre, err)
			continue
		}
		if obtenida != esperada {
			t.Errorf("NuevaEnfermedadPiel(%q) = %q, se esperaba %q", nombre, obtenida, esperada)
		}
	}
}

func TestNuevaEnfermedadPielRechazaEnfermedadesDesconocidas(t *testing.T) {
	for _, nombre := range []string{"", "   ", "Acné", "Rosácea"} {
		_, err := NuevaEnfermedadPiel(nombre)
		if !errors.Is(err, ErrEnfermedadDesconocida) {
			t.Errorf("NuevaEnfermedadPiel(%q) error = %v, se esperaba ErrEnfermedadDesconocida", nombre, err)
		}
	}
}

func TestFactoresDeCadaEnfermedad(t *testing.T) {
	casos := map[EnfermedadPiel][]FactorAmbiental{
		Psoriasis: {
			FactorHumedad, FactorTemperatura, FactorRadiacionUV,
			FactorNO2, FactorPM25, FactorPM10, FactorCO,
		},
		Dermatitis: {
			FactorHumedad, FactorTemperatura, FactorRadiacionUV,
			FactorNO2, FactorSO2,
		},
	}

	for enfermedad, esperados := range casos {
		obtenidos := enfermedad.Factores()
		slices.Sort(obtenidos)
		slices.Sort(esperados)
		if !slices.Equal(obtenidos, esperados) {
			t.Errorf("%s.Factores() = %v, se esperaba %v", enfermedad, obtenidos, esperados)
		}
	}
}

func TestLeAfectaDistingueFactoresSegunLaEnfermedad(t *testing.T) {
	casos := []struct {
		enfermedad EnfermedadPiel
		factor     FactorAmbiental
		afecta     bool
	}{
		{Psoriasis, FactorHumedad, true},
		{Dermatitis, FactorHumedad, true},
		{Psoriasis, FactorTemperatura, true},
		{Dermatitis, FactorTemperatura, true},
		{Psoriasis, FactorRadiacionUV, true},
		{Dermatitis, FactorRadiacionUV, true},
		{Psoriasis, FactorNO2, true},
		{Dermatitis, FactorNO2, true},
		{Psoriasis, FactorCO, true},
		{Dermatitis, FactorCO, false},
		{Psoriasis, FactorPM25, true},
		{Dermatitis, FactorPM25, false},
		{Psoriasis, FactorPM10, true},
		{Dermatitis, FactorPM10, false},
		{Psoriasis, FactorSO2, false},
		{Dermatitis, FactorSO2, true},
	}

	for _, c := range casos {
		if obtenido := c.enfermedad.LeAfecta(c.factor); obtenido != c.afecta {
			t.Errorf("%s.LeAfecta(%s) = %t, se esperaba %t", c.enfermedad, c.factor, obtenido, c.afecta)
		}
	}
}

func TestEnfermedadDesconocidaNoTieneFactores(t *testing.T) {
	var desconocida EnfermedadPiel = "Acné"

	if factores := desconocida.Factores(); len(factores) != 0 {
		t.Errorf("Factores() de una enfermedad desconocida = %v, se esperaba vacío", factores)
	}
	if desconocida.LeAfecta(FactorHumedad) {
		t.Error("a una enfermedad desconocida no debería afectarle ningún factor")
	}
}

func TestFactoresNoPermiteModificarLaRelacion(t *testing.T) {
	factores := Psoriasis.Factores()
	factores[0] = FactorSO2

	if Psoriasis.LeAfecta(FactorSO2) {
		t.Error("modificar el resultado de Factores() ha cambiado los factores de la psoriasis")
	}
}
