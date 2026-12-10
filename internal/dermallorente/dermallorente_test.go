package dermallorente

import (
	"testing"
	"time"
)

func TestSituacionEn(t *testing.T) {
	invierno := time.Date(2026, time.December, 3, 14, 0, 0, 0, zonaMadrid)
	verano := time.Date(2026, time.July, 3, 14, 0, 0, 0, zonaMadrid)
	situacionInvierno := SituacionClimatica{Temperatura: 12, Humedad: 60, CalidadAire: 2, IndiceUV: 3}
	situacionVerano := SituacionClimatica{Temperatura: 35, Humedad: 20, CalidadAire: 3, IndiceUV: 9}
	d := Dermallorente{situaciones: map[ClaveSituacion]SituacionClimatica{
		{Zona: "18087", Momento: Momento{Año: 2026, Mes: time.December, Dia: 3, Hora: 14}}: situacionInvierno,
		{Zona: "18087", Momento: Momento{Año: 2026, Mes: time.July, Dia: 3, Hora: 14}}:     situacionVerano,
	}}

	casos := map[string]struct {
		zona      CodigoMunicipio
		instante  time.Time
		situacion SituacionClimatica
		existe    bool
	}{
		"misma hora":      {"18087", invierno.Add(37 * time.Minute), situacionInvierno, true},
		"hora siguiente":  {"18087", invierno.Add(time.Hour), SituacionClimatica{}, false},
		"zona sin datos":  {"28079", invierno, SituacionClimatica{}, false},
		"invierno en UTC": {"18087", invierno.UTC(), situacionInvierno, true},
		"verano en UTC":   {"18087", verano.UTC(), situacionVerano, true},
	}

	for nombre, caso := range casos {
		t.Run(nombre, func(t *testing.T) {
			situacion, existe := d.SituacionEn(caso.zona, caso.instante)
			if existe != caso.existe {
				t.Errorf("existe = %v, se esperaba %v", existe, caso.existe)
			}
			if situacion != caso.situacion {
				t.Errorf("situacion = %v, se esperaba %v", situacion, caso.situacion)
			}
		})
	}
}
