package dermallorente

import (
	"errors"
	"time"
)

// Periodo representa una franja [inicio, fin) o una observación puntual
// cuando ambos límites coinciden.
type Periodo struct {
	inicio time.Time
	fin    time.Time
}

// NuevoPeriodo valida los límites y los convierte a UTC para que instantes
// equivalentes produzcan la misma clave.
func NuevoPeriodo(inicio, fin time.Time) (Periodo, error) {
	if inicio.IsZero() || fin.IsZero() {
		return Periodo{}, errors.New("el periodo requiere un inicio y un fin")
	}

	inicio = inicio.UTC()
	fin = fin.UTC()
	if fin.Before(inicio) {
		return Periodo{}, errors.New("el fin del periodo precede al inicio")
	}

	return Periodo{inicio: inicio, fin: fin}, nil
}

func (p Periodo) Inicio() time.Time {
	return p.inicio
}

func (p Periodo) Fin() time.Time {
	return p.fin
}
