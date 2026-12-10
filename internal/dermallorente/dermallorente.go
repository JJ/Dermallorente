package dermallorente

import "time"

type Dermallorente struct {
	situaciones map[ClaveSituacion]SituacionClimatica
}

func (d Dermallorente) SituacionEn(zona CodigoMunicipio, instante time.Time) (SituacionClimatica, bool) {
	situacion, existe := d.situaciones[ClaveSituacion{Zona: zona, Momento: NewMomento(instante)}]
	return situacion, existe
}
