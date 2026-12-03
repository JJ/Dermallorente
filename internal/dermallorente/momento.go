package dermallorente

import "time"

type Momento struct {
	Año  int
	Mes  time.Month
	Dia  int
	Hora uint8
}

func NewMomento(t time.Time) Momento {
	return Momento{
		Año:  t.Year(),
		Mes:  t.Month(),
		Dia:  t.Day(),
		Hora: uint8(t.Hour()),
	}
}

func (m Momento) Vigente(ahora time.Time) bool {
	return m == NewMomento(ahora)
}
