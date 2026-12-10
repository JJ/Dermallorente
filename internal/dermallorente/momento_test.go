package dermallorente

import (
	"testing"
	"time"
)

func TestSiguienteAvanzaUnaHoraDeRelojElDiaDelCambioDeHora(t *testing.T) {
	dosDeLaMadrugada := Momento{Año: 2026, Mes: time.October, Dia: 25, Hora: 2}
	tresDeLaMadrugada := Momento{Año: 2026, Mes: time.October, Dia: 25, Hora: 3}

	if siguiente := dosDeLaMadrugada.siguiente(); siguiente != tresDeLaMadrugada {
		t.Errorf("siguiente de %+v = %+v, se esperaba %+v", dosDeLaMadrugada, siguiente, tresDeLaMadrugada)
	}
}

func TestSiguienteCambiaDeMes(t *testing.T) {
	ultimaHoraDeJulio := enJulio(31, 23)
	primeraHoraDeAgosto := Momento{Año: ultimaHoraDeJulio.Año, Mes: time.August, Dia: 1, Hora: 0}

	if siguiente := ultimaHoraDeJulio.siguiente(); siguiente != primeraHoraDeAgosto {
		t.Errorf("siguiente de %+v = %+v, se esperaba %+v", ultimaHoraDeJulio, siguiente, primeraHoraDeAgosto)
	}
}
