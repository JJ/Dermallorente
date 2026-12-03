package dermallorente

type SituacionEnMomento struct {
	Momento   Momento
	Situacion SituacionClimatica
}

type CondicionesFranja struct {
	Disponibles []SituacionEnMomento
	SinDatos    []Momento
}

func (c CondicionesFranja) Completas() bool {
	return len(c.SinDatos) == 0
}

func (d Dermallorente) CondicionesEn(franja Franja) (CondicionesFranja, error) {
	if err := franja.validar(); err != nil {
		return CondicionesFranja{}, err
	}

	var condiciones CondicionesFranja
	for _, momento := range franja.momentos() {
		situacion, existe := d.situaciones[ClaveSituacion{Zona: franja.Zona, Momento: momento}]
		if !existe {
			condiciones.SinDatos = append(condiciones.SinDatos, momento)
			continue
		}
		condiciones.Disponibles = append(condiciones.Disponibles, SituacionEnMomento{Momento: momento, Situacion: situacion})
	}
	return condiciones, nil
}
