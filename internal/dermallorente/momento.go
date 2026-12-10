package dermallorente

import (
	"time"
	_ "time/tzdata"
)

var zonaMadrid = cargarZonaMadrid()

func cargarZonaMadrid() *time.Location {
	zona, err := time.LoadLocation("Europe/Madrid")
	if err != nil {
		panic(err)
	}
	return zona
}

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
