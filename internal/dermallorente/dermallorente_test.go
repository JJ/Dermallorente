package dermallorente

import (
	"testing"
	"time"
)

func TestSituacionEn(t *testing.T) {
	hora := time.Date(2026, time.December, 3, 14, 0, 0, 0, zonaMadrid)
	d := Dermallorente{situaciones: map[ClaveSituacion]SituacionClimatica{
		{Zona: "18087", Momento: Momento{Año: 2026, Mes: time.December, Dia: 3, Hora: 14}}: {},
	}}

	casos := map[string]struct {
		zona     CodigoMunicipio
		instante time.Time
		existe   bool
	}{
		"misma hora":     {"18087", hora.Add(37 * time.Minute), true},
		"hora siguiente": {"18087", hora.Add(time.Hour), false},
		"zona sin datos": {"28079", hora, false},
		"mismo en UTC":   {"18087", hora.UTC(), true},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			_, existe := d.SituacionEn(caso.zona, caso.instante)
			if existe != caso.existe {
				t.Errorf("existe = %v, se esperaba %v", existe, caso.existe)
			}
		})
	}
}
