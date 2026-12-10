package dermallorente

import (
	"errors"
	"os"
	"strings"
	"testing"
	"time"
)

const municipioAemet CodigoMunicipio = "18087"

func leerMeteorologia(t *testing.T) []Dato {
	t.Helper()
	fichero, err := os.Open("testdata/meteorologia.xml")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := fichero.Close(); err != nil {
			t.Error(err)
		}
	})

	datos, err := LectorAemet{}.Leer(fichero)
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	return datos
}

func buscarDato(datos []Dato, momento Momento, magnitud Magnitud) (Dato, bool) {
	for _, dato := range datos {
		if dato.Momento == momento && dato.Magnitud == magnitud {
			return dato, true
		}
	}
	return Dato{}, false
}

func TestLectorAemetLeeSoloLasHorasConValor(t *testing.T) {
	datos := leerMeteorologia(t)

	cuenta := map[Magnitud]int{}
	for _, dato := range datos {
		cuenta[dato.Magnitud]++
	}

	if cuenta[MagnitudTemperatura] != 6 || cuenta[MagnitudHumedad] != 6 {
		t.Errorf("se esperaban 6 temperaturas y 6 humedades, se obtuvieron %v", cuenta)
	}
}

func TestLectorAemetAsignaElCodigoDelMunicipio(t *testing.T) {
	for _, dato := range leerMeteorologia(t) {
		if dato.Zona != municipioAemet {
			t.Fatalf("se esperaba la zona %s, se obtuvo %s", municipioAemet, dato.Zona)
		}
	}
}

func TestLectorAemetLeeElValorDeCadaHora(t *testing.T) {
	datos := leerMeteorologia(t)
	momento := Momento{Año: 2026, Mes: time.November, Dia: 12, Hora: 12}

	esperados := map[Magnitud]ValorFuente{MagnitudTemperatura: 18, MagnitudHumedad: 65}
	for magnitud, esperado := range esperados {
		dato, encontrado := buscarDato(datos, momento, magnitud)
		if !encontrado || dato.Valor != esperado {
			t.Errorf("%s a las 12 del 12-11: se esperaba %v, se obtuvo %v (encontrado: %v)", magnitud, esperado, dato.Valor, encontrado)
		}
	}
}

func TestLectorAemetPasaLaHora24AlDiaSiguiente(t *testing.T) {
	datos := leerMeteorologia(t)
	medianoche := Momento{Año: 2026, Mes: time.November, Dia: 12, Hora: 0}

	dato, encontrado := buscarDato(datos, medianoche, MagnitudTemperatura)
	if !encontrado || dato.Valor != 18 {
		t.Errorf("la hora 24 del 11-11 debía ser las 0 del 12-11 con 18 grados, se obtuvo %v (encontrado: %v)", dato.Valor, encontrado)
	}
}

func TestLectorAemetIgnoraLasHorasSinValor(t *testing.T) {
	xmlSinValores := `<root id="18087"><prediccion><dia fecha="2026-11-12">
		<temperatura><dato hora="06"/></temperatura>
		<humedad_relativa><dato hora="06"></dato></humedad_relativa>
	</dia></prediccion></root>`

	datos, err := LectorAemet{}.Leer(strings.NewReader(xmlSinValores))
	if err != nil {
		t.Fatalf("no se esperaba error: %v", err)
	}
	if len(datos) != 0 {
		t.Errorf("no se esperaban datos, se obtuvieron %d", len(datos))
	}
}

func TestLectorAemetRechazaUnXMLMalFormado(t *testing.T) {
	_, err := LectorAemet{}.Leer(strings.NewReader("<root"))

	var errorXML XMLAemetError
	if !errors.As(err, &errorXML) {
		t.Errorf("se esperaba XMLAemetError, se obtuvo %v", err)
	}
}

func TestLectorAemetRechazaUnValorNoNumerico(t *testing.T) {
	xmlConTexto := `<root id="18087"><prediccion><dia fecha="2026-11-12">
		<temperatura><dato hora="06">templado</dato></temperatura>
	</dia></prediccion></root>`

	_, err := LectorAemet{}.Leer(strings.NewReader(xmlConTexto))

	var errorDato DatoAemetError
	if !errors.As(err, &errorDato) {
		t.Errorf("se esperaba DatoAemetError, se obtuvo %v", err)
	}
}

func TestLectorAemetRechazaUnaHoraFueraDeRango(t *testing.T) {
	xmlConHoraInvalida := `<root id="18087"><prediccion><dia fecha="2026-11-12">
		<temperatura><dato hora="30">15</dato></temperatura>
	</dia></prediccion></root>`

	_, err := LectorAemet{}.Leer(strings.NewReader(xmlConHoraInvalida))

	var errorHora HoraAemetFueraDeRangoError
	if !errors.As(err, &errorHora) {
		t.Errorf("se esperaba HoraAemetFueraDeRangoError, se obtuvo %v", err)
	}
}
func TestLectorAemetNoLeeLosDiasQueSoloTienenMaximaYMinima(t *testing.T) {
	for _, dato := range leerMeteorologia(t) {
		momento := dato.Momento
		if momento.Dia > 13 || (momento.Dia == 13 && momento.Hora != 0) {
			t.Errorf("el %d de noviembre solo tiene máxima y mínima, no debería haber dato a las %d", momento.Dia, momento.Hora)
		}
	}
}
