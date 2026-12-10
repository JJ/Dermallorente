package dermallorente

import (
	"time"
	_ "time/tzdata"
)

var zonaMadrid, _ = time.LoadLocation("Europe/Madrid")

type Momento struct {
	Año  int
	Mes  time.Month
	Dia  int
	Hora uint8
}

func NewMomento(instante time.Time) Momento {
	instante = instante.In(zonaMadrid)
	return Momento{
		Año:  instante.Year(),
		Mes:  instante.Month(),
		Dia:  instante.Day(),
		Hora: uint8(instante.Hour()),
	}
}