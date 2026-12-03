package dermallorente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
	_ "time/tzdata"
)

const (
	urlBaseIQAir        = "https://api.airvisual.com/v2/nearest_city"
	zonaIQAir           = "Europe/Madrid"
	estadoCorrectoIQAir = "success"
)

type IndiceAQI uint16

type Contaminante string

type LecturaIQAir struct {
	Momento     Momento
	AQIUS       IndiceAQI
	PrincipalUS Contaminante
	AQICN       IndiceAQI
	PrincipalCN Contaminante
}

type ClienteIQAir struct {
	Clave   string
	URLBase string
	HTTP    *http.Client
}

type PeticionIQAirError struct {
	Causa error
}

func (e PeticionIQAirError) Error() string {
	return fmt.Sprintf("petición a IQAir fallida: %v", e.Causa)
}

func (e PeticionIQAirError) Unwrap() error {
	return e.Causa
}

type RespuestaIQAirNoValidaError struct {
	Codigo int
	Causa  error
}

func (e RespuestaIQAirNoValidaError) Error() string {
	return fmt.Sprintf("respuesta de IQAir %d no válida: %v", e.Codigo, e.Causa)
}

func (e RespuestaIQAirNoValidaError) Unwrap() error {
	return e.Causa
}

type RechazoIQAirError struct {
	Codigo  int
	Mensaje string
}

func (e RechazoIQAirError) Error() string {
	return fmt.Sprintf("IQAir rechazó la petición con código %d: %s", e.Codigo, e.Mensaje)
}

type MomentoIQAirNoValidoError struct {
	Texto string
	Causa error
}

func (e MomentoIQAirNoValidoError) Error() string {
	return fmt.Sprintf("momento %q de IQAir no válido: %v", e.Texto, e.Causa)
}

func (e MomentoIQAirNoValidoError) Unwrap() error {
	return e.Causa
}

type respuestaIQAir struct {
	Status string `json:"status"`
	Data   struct {
		Message string `json:"message"`
		Current struct {
			Pollution struct {
				Ts     string       `json:"ts"`
				AQIUS  IndiceAQI    `json:"aqius"`
				MainUS Contaminante `json:"mainus"`
				AQICN  IndiceAQI    `json:"aqicn"`
				MainCN Contaminante `json:"maincn"`
			} `json:"pollution"`
		} `json:"current"`
	} `json:"data"`
}

func (c ClienteIQAir) Actual(ctx context.Context, latitud, longitud float64) (LecturaIQAir, error) {
	peticion, err := http.NewRequestWithContext(ctx, http.MethodGet, c.direccion(latitud, longitud), nil)
	if err != nil {
		return LecturaIQAir{}, errorDePeticion(err)
	}
	resp, err := c.cliente().Do(peticion)
	if err != nil {
		return LecturaIQAir{}, errorDePeticion(err)
	}
	defer func() { _ = resp.Body.Close() }()
	return lecturaDesde(resp.StatusCode, resp.Body)
}

func (c ClienteIQAir) direccion(latitud, longitud float64) string {
	consulta := url.Values{
		"lat": {strconv.FormatFloat(latitud, 'f', -1, 64)},
		"lon": {strconv.FormatFloat(longitud, 'f', -1, 64)},
		"key": {c.Clave},
	}
	return c.urlBase() + "?" + consulta.Encode()
}

func (c ClienteIQAir) urlBase() string {
	if c.URLBase == "" {
		return urlBaseIQAir
	}
	return c.URLBase
}

func (c ClienteIQAir) cliente() *http.Client {
	if c.HTTP == nil {
		return http.DefaultClient
	}
	return c.HTTP
}

func lecturaDesde(codigo int, cuerpo io.Reader) (LecturaIQAir, error) {
	var respuesta respuestaIQAir
	if err := json.NewDecoder(cuerpo).Decode(&respuesta); err != nil {
		return LecturaIQAir{}, RespuestaIQAirNoValidaError{Codigo: codigo, Causa: err}
	}
	if respuesta.Status != estadoCorrectoIQAir {
		return LecturaIQAir{}, RechazoIQAirError{Codigo: codigo, Mensaje: respuesta.Data.Message}
	}
	return respuesta.lectura()
}

func (r respuestaIQAir) lectura() (LecturaIQAir, error) {
	p := r.Data.Current.Pollution
	momento, err := momentoDe(p.Ts)
	if err != nil {
		return LecturaIQAir{}, err
	}
	return LecturaIQAir{momento, p.AQIUS, p.MainUS, p.AQICN, p.MainCN}, nil
}

func momentoDe(texto string) (Momento, error) {
	instante, err := time.Parse(time.RFC3339, texto)
	if err != nil {
		return Momento{}, MomentoIQAirNoValidoError{Texto: texto, Causa: err}
	}
	zona, err := time.LoadLocation(zonaIQAir)
	if err != nil {
		return Momento{}, MomentoIQAirNoValidoError{Texto: texto, Causa: err}
	}
	local := instante.In(zona)
	return Momento{local.Year(), local.Month(), local.Day(), uint8(local.Hour())}, nil
}

func errorDePeticion(err error) PeticionIQAirError {
	var errURL *url.Error
	if errors.As(err, &errURL) {
		err = errURL.Err
	}
	return PeticionIQAirError{Causa: err}
}
