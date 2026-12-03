package dermallorente

import (
	"testing"
	"time"
)

func TestClaveSituacionDistinguePeriodos(t *testing.T) {
	zona := time.FixedZone("CET", 3600)
	inicio := time.Date(2026, time.November, 5, 0, 0, 0, 0, zona)
	casos := []struct {
		nombre string
		fin    time.Time
	}{
		{nombre: "puntual", fin: inicio},
		{nombre: "horario", fin: inicio.Add(time.Hour)},
		{nombre: "diario", fin: inicio.AddDate(0, 0, 1)},
	}

	situaciones := make(map[ClaveSituacion]SituacionClimatica)
	for _, caso := range casos {
		periodo, err := NuevoPeriodo(inicio, caso.fin)
		if err != nil {
			t.Fatalf("%s: %v", caso.nombre, err)
		}
		if !periodo.Inicio().Equal(inicio) || !periodo.Fin().Equal(caso.fin) {
			t.Fatalf("%s: límites incorrectos", caso.nombre)
		}

		clave := ClaveSituacion{Zona: "18087", Periodo: periodo}
		if _, existe := situaciones[clave]; existe {
			t.Fatalf("%s: el periodo sobrescribiría otra situación", caso.nombre)
		}
		situaciones[clave] = SituacionClimatica{}

		enUTC, err := NuevoPeriodo(inicio.UTC(), caso.fin.UTC())
		if err != nil {
			t.Fatal(err)
		}
		if _, existe := situaciones[ClaveSituacion{Zona: "18087", Periodo: enUTC}]; !existe {
			t.Fatalf("%s: la misma franja en UTC debería encontrar la situación", caso.nombre)
		}
	}
}

func TestNuevoPeriodoRechazaLimitesInvalidos(t *testing.T) {
	inicio := time.Date(2026, time.November, 5, 0, 0, 0, 0, time.UTC)
	if _, err := NuevoPeriodo(inicio, inicio.Add(-time.Hour)); err == nil {
		t.Error("se aceptó un fin anterior al inicio")
	}
	if _, err := NuevoPeriodo(time.Time{}, inicio); err == nil {
		t.Error("se aceptó un periodo sin inicio")
	}
	if _, err := NuevoPeriodo(inicio, time.Time{}); err == nil {
		t.Error("se aceptó un periodo sin fin")
	}
}
