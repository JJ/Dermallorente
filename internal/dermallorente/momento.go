package dermallorente

import "time"

type Momento struct {
	Año  int
	Mes  time.Month
	Dia  int
	Hora uint8
}

func NewMomento(instante time.Time) Momento {
	instante = instante.UTC()
	return Momento{
		Año:  instante.Year(),
		Mes:  instante.Month(),
		Dia:  instante.Day(),
		Hora: uint8(instante.Hour()),
	}
}
