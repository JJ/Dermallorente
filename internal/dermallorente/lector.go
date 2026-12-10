package dermallorente

import "io"

type Magnitud string

const (
	MagnitudTemperatura Magnitud = "Temperatura"
	MagnitudHumedad     Magnitud = "Humedad"
	MagnitudCalidadAire Magnitud = "CalidadAire"
	MagnitudIndiceUV    Magnitud = "IndiceUV"
)

type ValorFuente float64

type Dato struct {
	ClaveSituacion
	Magnitud Magnitud
	Valor    ValorFuente
}

type Lector interface {
	Leer(r io.Reader) ([]Dato, error)
}
