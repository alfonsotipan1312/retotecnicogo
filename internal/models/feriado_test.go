package models

import (
	"encoding/json"
	"testing"
	"time"
)

func TestFeriadoExterno_A_Feriado(t *testing.T) {
	casos := []struct {
		nombre      string
		entradaAPI  FeriadoExterno
		esperado    Feriado
		conError    bool
	}{
		{
			nombre: "Conversión exitosa",
			entradaAPI: FeriadoExterno{
				FechaAPI:    "2024-01-01",
				TituloAPI:   "Año Nuevo",
				TipoAPI:     "Civil",
				Inalienable: true,
				Extra:       "Feriado nacional",
			},
			esperado: Feriado{
				Fecha:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				Titulo:      "Año Nuevo",
				Telefono:    "",
				Tipo:        "Civil",
				Inalienable: true,
				Extra:       "Feriado nacional",
			},
			conError: false,
		},
		{
			nombre: "Fecha inválida",
			entradaAPI: FeriadoExterno{
				FechaAPI:    "fecha-invalida",
				TituloAPI:   "Test",
				TipoAPI:     "Civil",
				Inalienable: false,
				Extra:       "",
			},
			conError: true,
		},
	}

	for _, tt := range casos {
		t.Run(tt.nombre, func(t *testing.T) {
			resultado, err := tt.entradaAPI.ToFeriado()

			if tt.conError {
				if err == nil {
					t.Errorf("Se esperaba un error, pero no se obtuvo ninguno")
				}
				return
			}

			if err != nil {
				t.Errorf("Error inesperado: %v", err)
				return
			}

			if resultado.Fecha != tt.esperado.Fecha {
				t.Errorf("Fecha esperada %v, obtenida %v", tt.esperado.Fecha, resultado.Fecha)
			}

			if resultado.Titulo != tt.esperado.Titulo {
				t.Errorf("Título esperado %s, obtenido %s", tt.esperado.Titulo, resultado.Titulo)
			}

			if resultado.Tipo != tt.esperado.Tipo {
				t.Errorf("Tipo esperado %s, obtenido %s", tt.esperado.Tipo, resultado.Tipo)
			}

			if resultado.Inalienable != tt.esperado.Inalienable {
				t.Errorf("Inalienable esperado %v, obtenido %v", tt.esperado.Inalienable, resultado.Inalienable)
			}
		})
	}
}

func TestFeriado_MarshalJSON(t *testing.T) {
	feriado := Feriado{
		Fecha:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
		Titulo:      "Año Nuevo",
		Telefono:    "+56 2 2345 6789",
		Tipo:        "Civil",
		Inalienable: true,
		Extra:       "Feriado nacional",
	}

	datosJSON, err := json.Marshal(feriado)
	if err != nil {
		t.Errorf("Error al serializar JSON: %v", err)
	}

	var resultado map[string]interface{}
	if err := json.Unmarshal(datosJSON, &resultado); err != nil {
		t.Errorf("Error al deserializar JSON: %v", err)
	}

	// La fecha se serializa como string en formato YYYY-MM-DD
	fechaEsperada := "2024-01-01"
	if resultado["fecha"] != fechaEsperada {
		t.Errorf("Fecha esperada '%s', obtenida '%v'", fechaEsperada, resultado["fecha"])
	}

	if resultado["titulo"] != "Año Nuevo" {
		t.Errorf("Título esperado 'Año Nuevo', obtenido '%v'", resultado["titulo"])
	}
}

func TestFeriado_UnmarshalJSON(t *testing.T) {
	datosJSON := `{
		"fecha": "2024-01-01",
		"titulo": "Año Nuevo",
		"telefono": "+56 2 2345 6789",
		"tipo": "Civil",
		"inalienable": true,
		"extra": "Feriado nacional"
	}`

	var feriado Feriado
	if err := json.Unmarshal([]byte(datosJSON), &feriado); err != nil {
		t.Errorf("Error al deserializar JSON: %v", err)
	}

	fechaEsperada := time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC)
	if !feriado.Fecha.Equal(fechaEsperada) {
		t.Errorf("Fecha esperada %v, obtenida %v", fechaEsperada, feriado.Fecha)
	}

	if feriado.Titulo != "Año Nuevo" {
		t.Errorf("Título esperado 'Año Nuevo', obtenido '%s'", feriado.Titulo)
	}
}
