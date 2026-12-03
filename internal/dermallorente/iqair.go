package dermallorente

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

var urlBase = "https://api.airvisual.com/v2/nearest_city"

type Indice struct {
	Momento     time.Time
	AQIUS       int
	PrincipalUS string
	AQICN       int
	PrincipalCN string
}

type respuesta struct {
	Status string `json:"status"`
	Data   struct {
		Message string `json:"message"`
		Current struct {
			Pollution struct {
				Ts     string `json:"ts"`
				AQIUS  int    `json:"aqius"`
				MainUS string `json:"mainus"`
				AQICN  int    `json:"aqicn"`
				MainCN string `json:"maincn"`
			} `json:"pollution"`
		} `json:"current"`
	} `json:"data"`
}

func sinURL(err error) error {
	var errURL *url.Error
	if errors.As(err, &errURL) {
		return fmt.Errorf("IQAir: %w", errURL.Err)
	}
	return err
}

func Actual(ctx context.Context, clave string, lat, lon float64) (Indice, error) {
	consulta := url.Values{
		"lat": {strconv.FormatFloat(lat, 'f', -1, 64)},
		"lon": {strconv.FormatFloat(lon, 'f', -1, 64)},
		"key": {clave},
	}
	peticion, err := http.NewRequestWithContext(ctx, http.MethodGet, urlBase+"?"+consulta.Encode(), nil)
	if err != nil {
		return Indice{}, sinURL(err)
	}
	resp, err := http.DefaultClient.Do(peticion)
	if err != nil {
		return Indice{}, sinURL(err)
	}
	defer func() { _ = resp.Body.Close() }()

	var r respuesta
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return Indice{}, fmt.Errorf("respuesta %d no válida: %w", resp.StatusCode, err)
	}
	if r.Status != "success" {
		return Indice{}, fmt.Errorf("IQAir %d: %s", resp.StatusCode, r.Data.Message)
	}

	p := r.Data.Current.Pollution
	momento, err := time.Parse(time.RFC3339, p.Ts)
	if err != nil {
		return Indice{}, err
	}
	return Indice{momento, p.AQIUS, p.MainUS, p.AQICN, p.MainCN}, nil
}
