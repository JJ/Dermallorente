package dermallorente

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const respuestaCorrecta = `{"status":"success","data":{"current":{"pollution":{"ts":"2026-12-03T07:00:00.000Z","aqius":42,"mainus":"p2","aqicn":15,"maincn":"p1"}}}}`

func servir(t *testing.T, manejador http.HandlerFunc) {
	t.Helper()
	servidor := httptest.NewServer(manejador)
	original := urlBase
	urlBase = servidor.URL
	t.Cleanup(func() {
		urlBase = original
		servidor.Close()
	})
}

func responder(codigo int, cuerpo string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(codigo)
		_, _ = w.Write([]byte(cuerpo))
	}
}

func TestActualDevuelveElIndice(t *testing.T) {
	servir(t, func(w http.ResponseWriter, r *http.Request) {
		consulta := r.URL.Query()
		if consulta.Get("lat") != "37.1882" || consulta.Get("lon") != "-3.6067" || consulta.Get("key") != "clave" {
			t.Errorf("consulta inesperada: %s", r.URL.RawQuery)
		}
		responder(http.StatusOK, respuestaCorrecta)(w, r)
	})

	indice, err := Actual(context.Background(), "clave", 37.1882, -3.6067)
	if err != nil {
		t.Fatalf("error inesperado: %v", err)
	}

	if !indice.Momento.Equal(time.Date(2026, 12, 3, 7, 0, 0, 0, time.UTC)) {
		t.Errorf("momento: %v", indice.Momento)
	}
	if indice.AQIUS != 42 || indice.PrincipalUS != "p2" || indice.AQICN != 15 || indice.PrincipalCN != "p1" {
		t.Errorf("índice: %+v", indice)
	}
}

func TestActualDevuelveErrores(t *testing.T) {
	casos := []struct {
		nombre   string
		codigo   int
		cuerpo   string
		contiene string
	}{
		{"clave incorrecta", http.StatusForbidden, `{"status":"fail","data":{"message":"incorrect_api_key"}}`, "incorrect_api_key"},
		{"respuesta que no es JSON", http.StatusServiceUnavailable, `<html>Unicorn</html>`, "503"},
		{"momento no válido", http.StatusOK, `{"status":"success","data":{"current":{"pollution":{"ts":"ayer"}}}}`, "parsing time"},
	}

	for _, caso := range casos {
		t.Run(caso.nombre, func(t *testing.T) {
			servir(t, responder(caso.codigo, caso.cuerpo))

			_, err := Actual(context.Background(), "clave", 1, 2)
			if err == nil || !strings.Contains(err.Error(), caso.contiene) {
				t.Errorf("error %v, debería contener %q", err, caso.contiene)
			}
		})
	}
}

func TestActualNoExponeLaClaveEnLosErroresDeRed(t *testing.T) {
	servidor := httptest.NewServer(http.NotFoundHandler())
	urlBase = servidor.URL
	servidor.Close()
	t.Cleanup(func() { urlBase = "https://api.airvisual.com/v2/nearest_city" })

	_, err := Actual(context.Background(), "clave-secreta", 1, 2)
	if err == nil {
		t.Fatal("se esperaba un error de red")
	}
	if strings.Contains(err.Error(), "clave-secreta") {
		t.Errorf("el error expone la clave: %v", err)
	}
}