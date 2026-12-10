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

func (m Momento) instante() time.Time {
	return time.Date(m.Año, m.Mes, m.Dia, int(m.Hora), 0, 0, 0, time.UTC)
}

func (m Momento) valido() bool {
	return NewMomento(m.instante()) == m
}

func (m Momento) siguiente() Momento {
	return NewMomento(m.instante().Add(time.Hour))
}

func (m Momento) anteriorA(otro Momento) bool {
	return m.instante().Before(otro.instante())
}
