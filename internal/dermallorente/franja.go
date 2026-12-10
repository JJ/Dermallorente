package dermallorente

import (
	"fmt"
	"iter"
)

type Franja struct {
	Zona  CodigoMunicipio
	Desde Momento
	Hasta Momento
}

type MomentoInvalidoError struct {
	Momento Momento
}

func (e MomentoInvalidoError) Error() string {
	return fmt.Sprintf("momento %+v no existe", e.Momento)
}

type FranjaInvertidaError struct {
	Franja Franja
}

func (e FranjaInvertidaError) Error() string {
	return fmt.Sprintf("la franja termina en %+v antes de empezar en %+v", e.Franja.Hasta, e.Franja.Desde)
}

func (f Franja) validar() error {
	if !f.Desde.valido() {
		return MomentoInvalidoError{Momento: f.Desde}
	}
	if !f.Hasta.valido() {
		return MomentoInvalidoError{Momento: f.Hasta}
	}
	if f.Hasta.anteriorA(f.Desde) {
		return FranjaInvertidaError{Franja: f}
	}
	return nil
}

func (f Franja) momentos() iter.Seq[Momento] {
	return func(visitar func(Momento) bool) {
		for m := f.Desde; !f.Hasta.anteriorA(m); m = m.siguiente() {
			if !visitar(m) {
				return
			}
		}
	}
}
