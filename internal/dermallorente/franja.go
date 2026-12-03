package dermallorente

import "fmt"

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

func (f Franja) momentos() []Momento {
	var momentos []Momento
	for m := f.Desde; !f.Hasta.anteriorA(m); m = m.siguiente() {
		momentos = append(momentos, m)
	}
	return momentos
}
