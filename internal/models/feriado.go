package models

import (
	"encoding/json"
	"encoding/xml"
	"time"
)

// Feriado representa la estructura de un feriado
// @Description Estructura que representa un feriado con toda su información
type Feriado struct {
	Fecha       time.Time `json:"fecha" xml:"fecha" example:"2024-01-01T00:00:00Z"` // Fecha del feriado
	Titulo      string    `json:"titulo" xml:"titulo" example:"Año Nuevo"`         // Título del feriado
	Telefono    string    `json:"telefono" xml:"telefono" example:"+593 989872938"` // Teléfono de contacto
	Tipo        string    `json:"tipo" xml:"tipo" example:"Civil"`                 // Tipo de feriado
	Inalienable bool      `json:"inalienable" xml:"inalienable" example:"true"`    // Si es inalienable
	Extra       string    `json:"extra" xml:"extra" example:"Feriado nacional"`    // Información adicional
}

// RespuestaFeriados representa la respuesta del servicio
// @Description Respuesta que contiene la lista de feriados y el total
type RespuestaFeriados struct {
	XMLName  xml.Name   `json:"-" xml:"feriados"`                    // Nombre XML para serialización
	Feriados []Feriado  `json:"feriados" xml:"feriado"`              // Lista de feriados
	Total    int        `json:"total" xml:"total" example:"10"`      // Total de feriados
}

// FiltroFeriados representa los parámetros de filtrado de búsqueda
// @Description Parámetros opcionales para filtrar la búsqueda de feriados
type FiltroFeriados struct {
	Tipo        string    `json:"tipo,omitempty" form:"tipo" example:"Civil"`                    // Tipo de feriado
	FechaInicio time.Time `json:"fecha_inicio,omitempty" form:"fecha_inicio" example:"2024-01-01"` // Fecha de inicio del rango
	FechaFin    time.Time `json:"fecha_fin,omitempty" form:"fecha_fin" example:"2024-12-31"`      // Fecha de fin del rango
}

// FeriadoExterno representa la estructura de datos que proviene de la API externa
type FeriadoExterno struct {
	FechaAPI    string `json:"date"`
	TituloAPI   string `json:"title"`
	TipoAPI     string `json:"type"`
	Inalienable bool   `json:"inalienable"`
	Extra       string `json:"extra"`
}

// RespuestaFeriadosExterna representa la respuesta completa de la API externa
type RespuestaFeriadosExterna struct {
	Estado string          `json:"status"`
	Datos  []FeriadoExterno `json:"data"`
}

// FeriadosAPIResponse es un alias para RespuestaFeriadosExterna para compatibilidad
type FeriadosAPIResponse RespuestaFeriadosExterna

// FeriadosResponse es un alias para RespuestaFeriados para compatibilidad
type FeriadosResponse RespuestaFeriados

// ToFeriado convierte un FeriadoExterno al modelo interno Feriado
func (fe *FeriadoExterno) ToFeriado() (*Feriado, error) {
	fecha, err := time.Parse("2006-01-02", fe.FechaAPI)
	if err != nil {
		return nil, err
	}

	return &Feriado{
		Fecha:       fecha,
		Titulo:      fe.TituloAPI,
		Telefono:    "", // No viene en la API externa
		Tipo:        fe.TipoAPI,
		Inalienable: fe.Inalienable,
		Extra:       fe.Extra,
	}, nil
}

// MarshalJSON personaliza la serialización JSON para Feriado
// La fecha se formatea en "YYYY-MM-DD"
func (f Feriado) MarshalJSON() ([]byte, error) {
	type Alias Feriado
	return json.Marshal(&struct {
		*Alias
		Fecha string `json:"fecha"`
	}{
		Alias: (*Alias)(&f),
		Fecha: f.Fecha.Format("2006-01-02"),
	})
}

// UnmarshalJSON personaliza la deserialización JSON para Feriado
// Permite reconstruir la fecha desde un string "YYYY-MM-DD"
func (f *Feriado) UnmarshalJSON(data []byte) error {
	type Alias Feriado
	aux := &struct {
		*Alias
		Fecha string `json:"fecha"`
	}{
		Alias: (*Alias)(f),
	}

	if err := json.Unmarshal(data, &aux); err != nil {
		return err
	}

	fecha, err := time.Parse("2006-01-02", aux.Fecha)
	if err != nil {
		return err
	}

	f.Fecha = fecha
	return nil
}
