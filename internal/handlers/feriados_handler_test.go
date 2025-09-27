// Package handlers contiene las pruebas de los controladores (handlers) HTTP.
// Aquí se definen servicios simulados (mocks) y los casos de prueba para que validen
// los endpoints expuestos por la API de feriados: listado, tipos, estadísticas y healthcheck.
package handlers

import (
	"encoding/json"
	"fmt"
	"feriados-service/internal/interfaces"
	"feriados-service/internal/models"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/mux"
	"github.com/sirupsen/logrus"
)

// servicioSimulado implementa la interfaz FeriadosService para pruebas.
// Permite desarrollar datos fijos sin depender de un backend real.
type servicioSimulado struct {
	feriados []models.Feriado
	tipos    []string
}

// Esto garantiza en compilación que servicioSimulado para que cumpla con la interfaz.
var _ interfaces.FeriadosService = (*servicioSimulado)(nil)

// La funcion ObtenerFeriados aplica los filtros recibidos y devuelve la lista resultante.
func (s *servicioSimulado) ObtenerFeriados(filtro models.FiltroFeriados) *models.FeriadosResponse {
	resultado := make([]models.Feriado, 0)

	for _, feriado := range s.feriados {
		// Aqui se Filtra por tipo
		if filtro.Tipo != "" && feriado.Tipo != filtro.Tipo {
			continue
		}
		//Aqui se Filtra por rango de fechas
		if !filtro.FechaInicio.IsZero() && feriado.Fecha.Before(filtro.FechaInicio) {
			continue
		}
		if !filtro.FechaFin.IsZero() && feriado.Fecha.After(filtro.FechaFin) {
			continue
		}
		resultado = append(resultado, feriado)
	}

	return &models.FeriadosResponse{
		Feriados: resultado,
		Total:    len(resultado),
	}
}

func (s *servicioSimulado) ObtenerTiposDisponibles() []string {
	return s.tipos
}

func (s *servicioSimulado) ValidarFiltro(filtro *models.FiltroFeriados) error {
	if !filtro.FechaInicio.IsZero() && !filtro.FechaFin.IsZero() {
		if filtro.FechaInicio.After(filtro.FechaFin) {
			return fmt.Errorf("la fecha de inicio no puede ser posterior a la fecha de fin")
		}
	}
	return nil
}

func (s *servicioSimulado) ObtenerEstadisticas() map[string]interface{} {
	return map[string]interface{}{
		"total_feriados": len(s.feriados),
		"total_tipos":    len(s.tipos),
	}
}

// --- PRUEBAS ---

// TestFeriadosHandler_ObtenerFeriados cubre los escenarios principales del endpoint /feriados.
// Incluye respuestas en JSON, XML y filtros por tipo.
func TestFeriadosHandler_ObtenerFeriados(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.FatalLevel) // silenciamos logs durante las pruebas

	// Datos de prueba
	feriados := []models.Feriado{
		{
			Fecha:       time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			Titulo:      "Año Nuevo",
			Telefono:    "+56 2 2345 6789",
			Tipo:        "Civil",
			Inalienable: true,
			Extra:       "Feriado nacional",
		},
		{
			Fecha:       time.Date(2024, 3, 29, 0, 0, 0, 0, time.UTC),
			Titulo:      "Viernes Santo",
			Telefono:    "+56 2 2345 6789",
			Tipo:        "Religioso",
			Inalienable: true,
			Extra:       "Feriado religioso",
		},
	}

	servicio := &servicioSimulado{
		feriados: feriados,
		tipos:    []string{"Civil", "Religioso"},
	}

	handler := NuevoManejadorFeriados(servicio, logger)

	// Casos de prueba en tabla
	casos := []struct {
		nombre         string
		url            string
		acepta         string
		estadoEsperado int
		totalEsperado  int
	}{
		{
			nombre:         "Devuelve todos los feriados en JSON",
			url:            "/api/v1/feriados",
			acepta:         "application/json",
			estadoEsperado: http.StatusOK,
			totalEsperado:  2,
		},
		{
			nombre:         "Devuelve todos los feriados en XML",
			url:            "/api/v1/feriados",
			acepta:         "application/xml",
			estadoEsperado: http.StatusOK,
			totalEsperado:  2,
		},
		{
			nombre:         "Filtra correctamente por tipo Civil",
			url:            "/api/v1/feriados?tipo=Civil",
			acepta:         "application/json",
			estadoEsperado: http.StatusOK,
			totalEsperado:  1,
		},
	}

	for _, tt := range casos {
		t.Run(tt.nombre, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.url, nil)
			req.Header.Set("Accept", tt.acepta)

			w := httptest.NewRecorder()

			// Router mínimo para este endpoint
			router := mux.NewRouter()
			router.HandleFunc("/api/v1/feriados", handler.ObtenerFeriados).Methods("GET")
			router.ServeHTTP(w, req)

			if w.Code != tt.estadoEsperado {
				t.Errorf("esperado %d, obtenido %d", tt.estadoEsperado, w.Code)
			}

			if tt.estadoEsperado == http.StatusOK && strings.Contains(tt.acepta, "application/json") {
				var respuesta models.FeriadosResponse
				if err := json.Unmarshal(w.Body.Bytes(), &respuesta); err != nil {
					t.Fatalf("error al deserializar JSON: %v", err)
				}
				if respuesta.Total != tt.totalEsperado {
					t.Errorf("total esperado %d, obtenido %d", tt.totalEsperado, respuesta.Total)
				}
			}
		})
	}
}
