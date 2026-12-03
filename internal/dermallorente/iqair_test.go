package dermallorente

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func cuerpoIQAir(instante string) *strings.Reader {
	const plantilla = `{"status":"success","data":{"current":{"pollution":{"ts":%q,"aqius":42,"mainus":"p2","aqicn":15,"maincn":"p1"}}}}`
	return strings.NewReader(fmt.Sprintf(plantilla, instante))
}

func extraerError[E error](t *testing.T, err error) E {
	t.Helper()
	var objetivo E
	if !errors.As(err, &objetivo) {
		t.Fatalf("error %v, debería ser %T", err, objetivo)
	}
	return objetivo
}

func momentoDeLectura(t *testing.T, instante string) Momento {
	t.Helper()
	lectura, err := lecturaDesde(http.StatusOK, cuerpoIQAir(instante))
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	return lectura.Momento
}

func TestActualEnviaLaConsultaYDevuelveLaLectura(t *testing.T) {
	servidor := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		consulta := r.URL.Query()
		if consulta.Get("lat") != "37.1882" || consulta.Get("lon") != "-3.6067" || consulta.Get("key") != "clave" {
			t.Errorf("consulta inesperada: %s", r.URL.RawQuery)
		}
		_, _ = w.Write([]byte(`{"status":"success","data":{"current":{"pollution":{"ts":"2026-12-03T07:00:00.000Z","aqius":42,"mainus":"p2","aqicn":15,"maincn":"p1"}}}}`))
	}))
	defer servidor.Close()
	cliente := ClienteIQAir{Clave: "clave", URLBase: servidor.URL}

	lectura, err := cliente.Actual(context.Background(), 37.1882, -3.6067)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}
	esperada := LecturaIQAir{Momento{2026, time.December, 3, 8}, 42, "p2", 15, "p1"}
	if lectura != esperada {
		t.Errorf("lectura %+v, esperada %+v", lectura, esperada)
	}
}

func TestActualNoExponeLaClaveEnLosErroresDeRed(t *testing.T) {
	servidor := httptest.NewServer(http.NotFoundHandler())
	cliente := ClienteIQAir{Clave: "clave-secreta", URLBase: servidor.URL}
	servidor.Close()

	_, err := cliente.Actual(context.Background(), 1, 2)
	peticion := extraerError[PeticionIQAirError](t, err)
	if strings.Contains(peticion.Error(), "clave-secreta") {
		t.Errorf("el error expone la clave: %v", peticion)
	}
}

func TestLecturaDesdeConvierteLaHoraAEspana(t *testing.T) {
	casos := []struct {
		nombre   string
		instante string
		esperado Momento
	}{
		{"invierno", "2026-12-03T07:00:00.000Z", Momento{2026, time.December, 3, 8}},
		{"verano con cambio de día", "2026-07-01T22:30:00.000Z", Momento{2026, time.July, 2, 0}},
	}
	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			if momento := momentoDeLectura(t, caso.instante); momento != caso.esperado {
				t.Errorf("momento %+v, esperado %+v", momento, caso.esperado)
			}
		})
	}
}

func TestLecturaDesdeDevuelveRechazoSiLaClaveEsIncorrecta(t *testing.T) {
	cuerpo := strings.NewReader(`{"status":"fail","data":{"message":"incorrect_api_key"}}`)
	_, err := lecturaDesde(http.StatusForbidden, cuerpo)
	rechazo := extraerError[RechazoIQAirError](t, err)
	if rechazo.Codigo != http.StatusForbidden || rechazo.Mensaje != "incorrect_api_key" {
		t.Errorf("rechazo: %+v", rechazo)
	}
}

func TestLecturaDesdeDevuelveErrorSiLaRespuestaNoEsJSON(t *testing.T) {
	_, err := lecturaDesde(http.StatusServiceUnavailable, strings.NewReader(`<html>Unicorn</html>`))
	noValida := extraerError[RespuestaIQAirNoValidaError](t, err)
	if noValida.Codigo != http.StatusServiceUnavailable {
		t.Errorf("código: %d", noValida.Codigo)
	}
}

func TestLecturaDesdeDevuelveErrorSiElMomentoNoEsValido(t *testing.T) {
	_, err := lecturaDesde(http.StatusOK, cuerpoIQAir("ayer"))
	momento := extraerError[MomentoIQAirNoValidoError](t, err)
	if momento.Texto != "ayer" {
		t.Errorf("texto: %q", momento.Texto)
	}
}
