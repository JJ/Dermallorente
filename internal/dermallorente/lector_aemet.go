package dermallorente

import (
	"encoding/xml"
	"fmt"
	"io"
	"strconv"
	"strings"
	"time"
)

const (
	formatoFechaAemet = "2006-01-02"
	horaMaximaAemet   = 24
)

var _ Lector = LectorAemet{}

type LectorAemet struct{}

type XMLAemetError struct {
	Err error
}

func (e XMLAemetError) Error() string {
	return fmt.Sprintf("xml de aemet no válido: %v", e.Err)
}

func (e XMLAemetError) Unwrap() error {
	return e.Err
}

type DatoAemetError struct {
	Fecha string
	Hora  string
	Valor string
	Err   error
}

func (e DatoAemetError) Error() string {
	return fmt.Sprintf("dato de aemet no válido (fecha %s, hora %s, valor %q): %v", e.Fecha, e.Hora, e.Valor, e.Err)
}

func (e DatoAemetError) Unwrap() error {
	return e.Err
}

type HoraAemetFueraDeRangoError struct {
	Hora int
}

func (e HoraAemetFueraDeRangoError) Error() string {
	return fmt.Sprintf("hora %d fuera de rango (0-%d)", e.Hora, horaMaximaAemet)
}

type prediccionAemet struct {
	Municipio string     `xml:"id,attr"`
	Dias      []diaAemet `xml:"prediccion>dia"`
}

type diaAemet struct {
	Fecha       string      `xml:"fecha,attr"`
	Temperatura []horaAemet `xml:"temperatura>dato"`
	Humedad     []horaAemet `xml:"humedad_relativa>dato"`
}

type horaAemet struct {
	Hora  string `xml:"hora,attr"`
	Valor string `xml:",chardata"`
}

func (LectorAemet) Leer(r io.Reader) ([]Dato, error) {
	decodificador := xml.NewDecoder(r)
	decodificador.CharsetReader = leerSinConvertir

	var prediccion prediccionAemet
	if err := decodificador.Decode(&prediccion); err != nil {
		return nil, XMLAemetError{Err: err}
	}

	zona := CodigoMunicipio(prediccion.Municipio)
	var datos []Dato
	for _, dia := range prediccion.Dias {
		temperaturas, err := datosDelDia(zona, dia.Fecha, MagnitudTemperatura, dia.Temperatura)
		if err != nil {
			return nil, err
		}
		humedades, err := datosDelDia(zona, dia.Fecha, MagnitudHumedad, dia.Humedad)
		if err != nil {
			return nil, err
		}
		datos = append(datos, temperaturas...)
		datos = append(datos, humedades...)
	}
	return datos, nil
}

func leerSinConvertir(_ string, entrada io.Reader) (io.Reader, error) {
	return entrada, nil
}

func datosDelDia(zona CodigoMunicipio, fecha string, magnitud Magnitud, horas []horaAemet) ([]Dato, error) {
	var datos []Dato
	for _, hora := range horas {
		if strings.TrimSpace(hora.Valor) == "" {
			continue
		}
		dato, err := datoHorario(zona, fecha, magnitud, hora)
		if err != nil {
			return nil, DatoAemetError{Fecha: fecha, Hora: hora.Hora, Valor: hora.Valor, Err: err}
		}
		datos = append(datos, dato)
	}
	return datos, nil
}

func datoHorario(zona CodigoMunicipio, fecha string, magnitud Magnitud, hora horaAemet) (Dato, error) {
	dia, err := time.Parse(formatoFechaAemet, fecha)
	if err != nil {
		return Dato{}, err
	}
	numeroHora, err := strconv.Atoi(hora.Hora)
	if err != nil {
		return Dato{}, err
	}
	if numeroHora < 0 || numeroHora > horaMaximaAemet {
		return Dato{}, HoraAemetFueraDeRangoError{Hora: numeroHora}
	}
	valor, err := strconv.ParseFloat(strings.TrimSpace(hora.Valor), 64)
	if err != nil {
		return Dato{}, err
	}

	instante := dia.Add(time.Duration(numeroHora) * time.Hour)
	momento := Momento{
		Año:  instante.Year(),
		Mes:  instante.Month(),
		Dia:  instante.Day(),
		Hora: uint8(instante.Hour()),
	}
	return Dato{
		ClaveSituacion: ClaveSituacion{Zona: zona, Momento: momento},
		Magnitud:       magnitud,
		Valor:          ValorFuente(valor),
	}, nil
}
