package dermallorente

import (
	"errors"
	"slices"
	"testing"
	"time"
)

const granada CodigoMunicipio = "18087"

func enJulio(dia int, hora uint8) Momento {
	return Momento{Año: 2026, Mes: time.July, Dia: dia, Hora: hora}
}

func conSituaciones(zona CodigoMunicipio, momentos ...Momento) Dermallorente {
	situaciones := make(map[ClaveSituacion]SituacionClimatica)
	for i, momento := range momentos {
		situaciones[ClaveSituacion{Zona: zona, Momento: momento}] = SituacionClimatica{Temperatura: int16(20 + i)}
	}
	return Dermallorente{situaciones: situaciones}
}

func momentosDisponibles(c CondicionesFranja) []Momento {
	var momentos []Momento
	for _, disponible := range c.Disponibles {
		momentos = append(momentos, disponible.Momento)
	}
	return momentos
}

func TestCondicionesEnFranjaCompletaDevuelveCadaHoraEnOrden(t *testing.T) {
	horas := []Momento{enJulio(15, 6), enJulio(15, 7), enJulio(15, 8), enJulio(15, 9), enJulio(15, 10)}
	sistema := conSituaciones(granada, horas[4], horas[2], horas[0], horas[3], horas[1])

	condiciones, err := sistema.CondicionesEn(Franja{Zona: granada, Desde: enJulio(15, 6), Hasta: enJulio(15, 10)})

	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if !condiciones.Completas() {
		t.Errorf("faltan datos en %v", condiciones.SinDatos)
	}
	if obtenidos := momentosDisponibles(condiciones); !slices.Equal(obtenidos, horas) {
		t.Errorf("momentos = %v, se esperaba %v", obtenidos, horas)
	}
}

func TestCondicionesEnConservaLaSituacionDeCadaMomento(t *testing.T) {
	esperada := SituacionClimatica{Temperatura: 18, Humedad: 40, CalidadAire: 30, IndiceUV: 2}
	sistema := Dermallorente{situaciones: map[ClaveSituacion]SituacionClimatica{
		{Zona: granada, Momento: enJulio(15, 7)}: esperada,
	}}

	condiciones, err := sistema.CondicionesEn(Franja{Zona: granada, Desde: enJulio(15, 7), Hasta: enJulio(15, 7)})

	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(condiciones.Disponibles) != 1 || condiciones.Disponibles[0].Situacion != esperada {
		t.Errorf("disponibles = %v, se esperaba %v", condiciones.Disponibles, esperada)
	}
}

func TestCondicionesEnSeñalaLasHorasSinDatos(t *testing.T) {
	sistema := conSituaciones(granada, enJulio(15, 6), enJulio(15, 9))

	condiciones, err := sistema.CondicionesEn(Franja{Zona: granada, Desde: enJulio(15, 6), Hasta: enJulio(15, 10)})

	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if condiciones.Completas() {
		t.Error("las condiciones se consideran completas aunque faltan horas")
	}
	sinDatos := []Momento{enJulio(15, 7), enJulio(15, 8), enJulio(15, 10)}
	if !slices.Equal(condiciones.SinDatos, sinDatos) {
		t.Errorf("sin datos = %v, se esperaba %v", condiciones.SinDatos, sinDatos)
	}
	if disponibles := []Momento{enJulio(15, 6), enJulio(15, 9)}; !slices.Equal(momentosDisponibles(condiciones), disponibles) {
		t.Errorf("disponibles = %v, se esperaba %v", momentosDisponibles(condiciones), disponibles)
	}
}

func TestCondicionesEnIgnoraOtrasZonas(t *testing.T) {
	sistema := conSituaciones("18021", enJulio(15, 6))

	condiciones, err := sistema.CondicionesEn(Franja{Zona: granada, Desde: enJulio(15, 6), Hasta: enJulio(15, 6)})

	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if len(condiciones.Disponibles) != 0 {
		t.Errorf("se devolvieron situaciones de otra zona: %v", condiciones.Disponibles)
	}
}

func TestCondicionesEnFranjaQueCruzaLaMedianoche(t *testing.T) {
	horas := []Momento{enJulio(31, 22), enJulio(31, 23), {Año: 2026, Mes: time.August, Dia: 1, Hora: 0}}
	sistema := conSituaciones(granada, horas...)

	condiciones, err := sistema.CondicionesEn(Franja{Zona: granada, Desde: horas[0], Hasta: horas[2]})

	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	if obtenidos := momentosDisponibles(condiciones); !slices.Equal(obtenidos, horas) || !condiciones.Completas() {
		t.Errorf("momentos = %v, sin datos = %v, se esperaba %v completos", obtenidos, condiciones.SinDatos, horas)
	}
}

func TestCondicionesEnRechazaFranjaInvertida(t *testing.T) {
	franja := Franja{Zona: granada, Desde: enJulio(15, 10), Hasta: enJulio(15, 6)}

	_, err := conSituaciones(granada).CondicionesEn(franja)

	var invertida FranjaInvertidaError
	if !errors.As(err, &invertida) || invertida.Franja != franja {
		t.Errorf("error = %v, se esperaba FranjaInvertidaError", err)
	}
}

func TestCondicionesEnRechazaMomentosQueNoExisten(t *testing.T) {
	casos := []Franja{
		{Zona: granada, Desde: enJulio(15, 24), Hasta: enJulio(16, 2)},
		{Zona: granada, Desde: enJulio(15, 6), Hasta: enJulio(32, 6)},
		{Zona: granada, Desde: Momento{Año: 2026, Mes: time.February, Dia: 29}, Hasta: enJulio(15, 6)},
		{Zona: granada, Desde: Momento{Año: 2026, Mes: 13, Dia: 1}, Hasta: enJulio(15, 6)},
	}

	for _, franja := range casos {
		_, err := conSituaciones(granada).CondicionesEn(franja)

		var invalido MomentoInvalidoError
		if !errors.As(err, &invalido) {
			t.Errorf("CondicionesEn(%+v) error = %v, se esperaba MomentoInvalidoError", franja, err)
		}
	}
}
