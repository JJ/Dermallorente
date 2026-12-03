package dermallorente

import "time"

type Dermallorente struct {
	situaciones map[ClaveSituacion]SituacionClimatica
}

func (d Dermallorente) SituacionVigente(zona CodigoMunicipio, instante time.Time) (SituacionClimatica, bool) {
	situacion, vigente := d.situaciones[ClaveSituacion{Zona: zona, Momento: NewMomento(instante)}]
	return situacion, vigente
}
