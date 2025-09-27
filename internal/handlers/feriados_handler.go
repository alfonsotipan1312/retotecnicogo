// Package handlers expone los controladores HTTP para el servicio de feriados.
// Aquí se definen los endpoints disponibles, cómo se procesan los filtros
// y el formato de las respuestas (JSON/XML), junto con el middleware de logging.
package handlers

import (
	"encoding/json"
	"encoding/xml"
	"feriados-service/internal/interfaces"
	"feriados-service/internal/models"
	"net/http"
	"strings"
	"time"

	"github.com/gorilla/mux"
	httpSwagger "github.com/swaggo/http-swagger"
	"github.com/sirupsen/logrus"
)

const (
	nombreServicio = "feriados-service"
	versionServicio = "1.0.0"
)

// ManejadorFeriados conecta las peticiones HTTP con la lógica de negocio.
// Recibe solicitudes, valida parámetros y responde en JSON o XML.
type ManejadorFeriados struct {
	servicio interfaces.FeriadosService
	logger   *logrus.Logger
}

// NuevoManejadorFeriados retorna un nuevo handler para feriados.
func NuevoManejadorFeriados(servicio interfaces.FeriadosService, logger *logrus.Logger) *ManejadorFeriados {
	return &ManejadorFeriados{
		servicio: servicio,
		logger:   logger,
	}
}

// ObtenerFeriados atiende GET /feriados.
// - Lee filtros desde la query string (tipo, fecha_inicio, fecha_fin).
// - Valida el filtro.
// - Devuelve los feriados filtrados en JSON o XML.
// @Summary Obtener feriados
// @Description Obtiene la lista de feriados con filtros opcionales por tipo y rango de fechas
// @Tags feriados
// @Accept json
// @Accept xml
// @Produce json
// @Produce xml
// @Param tipo query string false "Tipo de feriado (ej: Civil, Religioso)"
// @Param fecha_inicio query string false "Fecha de inicio (formato: YYYY-MM-DD)"
// @Param fecha_fin query string false "Fecha de fin (formato: YYYY-MM-DD)"
// @Success 200 {object} models.FeriadosResponse "Lista de feriados"
// @Failure 400 {object} map[string]interface{} "Error de validación"
// @Failure 500 {object} map[string]interface{} "Error interno del servidor"
// @Router /feriados [get]
func (fh *ManejadorFeriados) ObtenerFeriados(w http.ResponseWriter, r *http.Request) {
	fh.logger.WithFields(logrus.Fields{
		"método": r.Method,
		"ruta":   r.URL.Path,
		"ip":     r.RemoteAddr,
	}).Info("Solicitud para obtener feriados")

	filtro := fh.parsearFiltroDesdeQuery(r.URL.Query())

	if err := fh.servicio.ValidarFiltro(&filtro); err != nil {
		fh.logger.WithError(err).Warn("Filtro inválido")
		fh.responderError(w, http.StatusBadRequest, err.Error())
		return
	}

	respuesta := fh.servicio.ObtenerFeriados(filtro)

	acepta := r.Header.Get("Accept")
	if strings.Contains(acepta, "application/xml") {
		fh.responderXML(w, respuesta)
		return
	}
	fh.responderJSON(w, respuesta)
}

// ObtenerTipos atiende GET /feriados/tipos.
// Devuelve los tipos de feriados reconocidos por el sistema.
// @Summary Obtener tipos de feriados
// @Description Devuelve la lista de tipos de feriados disponibles en el sistema
// @Tags feriados
// @Accept json
// @Accept xml
// @Produce json
// @Produce xml
// @Success 200 {object} map[string]interface{} "Lista de tipos de feriados"
// @Failure 500 {object} map[string]interface{} "Error interno del servidor"
// @Router /feriados/tipos [get]
func (fh *ManejadorFeriados) ObtenerTipos(w http.ResponseWriter, r *http.Request) {
	fh.logger.WithFields(logrus.Fields{
		"método": r.Method,
		"ruta":   r.URL.Path,
		"ip":     r.RemoteAddr,
	}).Info("Solicitud para obtener tipos de feriados")

	tipos := fh.servicio.ObtenerTiposDisponibles()

	respuesta := map[string]interface{}{
		"tipos": tipos,
		"total": len(tipos),
	}

	acepta := r.Header.Get("Accept")
	if strings.Contains(acepta, "application/xml") {
		fh.responderXML(w, respuesta)
		return
	}
	fh.responderJSON(w, respuesta)
}

// ObtenerEstadisticas atiende GET /feriados/estadisticas.
// Devuelve métricas sobre feriados y tipos disponibles.
// @Summary Obtener estadísticas de feriados
// @Description Devuelve métricas y estadísticas sobre los feriados disponibles
// @Tags estadisticas
// @Accept json
// @Accept xml
// @Produce json
// @Produce xml
// @Success 200 {object} map[string]interface{} "Estadísticas de feriados"
// @Failure 500 {object} map[string]interface{} "Error interno del servidor"
// @Router /feriados/estadisticas [get]
func (fh *ManejadorFeriados) ObtenerEstadisticas(w http.ResponseWriter, r *http.Request) {
	fh.logger.WithFields(logrus.Fields{
		"método": r.Method,
		"ruta":   r.URL.Path,
		"ip":     r.RemoteAddr,
	}).Info("Solicitud para obtener estadísticas")

	estadisticas := fh.servicio.ObtenerEstadisticas()

	acepta := r.Header.Get("Accept")
	if strings.Contains(acepta, "application/xml") {
		fh.responderXML(w, estadisticas)
		return
	}
	fh.responderJSON(w, estadisticas)
}

// VerificarSalud atiende GET /health.
// Responde con el estado del servicio, útil para monitoreo (Docker, Kubernetes, etc).
// @Summary Verificar salud del servicio
// @Description Endpoint de health check para verificar el estado del servicio
// @Tags health
// @Accept json
// @Produce json
// @Success 200 {object} map[string]interface{} "Estado del servicio"
// @Router /health [get]
func (fh *ManejadorFeriados) VerificarSalud(w http.ResponseWriter, r *http.Request) {
	fh.logger.WithFields(logrus.Fields{
		"método": r.Method,
		"ruta":   r.URL.Path,
		"ip":     r.RemoteAddr,
	}).Info("Health check solicitado")

	estado := map[string]interface{}{
		"estado":    "ok",
		"timestamp": time.Now().Format(time.RFC3339),
		"servicio":  nombreServicio,
		"versión":   versionServicio,
	}

	fh.responderJSON(w, estado)
}

// parsearFiltroDesdeQuery construye un filtro a partir de los parámetros de query.
func (fh *ManejadorFeriados) parsearFiltroDesdeQuery(query map[string][]string) models.FiltroFeriados {
	filtro := models.FiltroFeriados{}

	if tipos, ok := query["tipo"]; ok && len(tipos) > 0 && tipos[0] != "" {
		filtro.Tipo = tipos[0]
	}
	if fechasInicio, ok := query["fecha_inicio"]; ok && len(fechasInicio) > 0 && fechasInicio[0] != "" {
		if fecha, err := time.Parse("2006-01-02", fechasInicio[0]); err == nil {
			filtro.FechaInicio = fecha
		} else {
			fh.logger.WithError(err).WithField("fecha_inicio", fechasInicio[0]).Warn("Fecha inválida")
		}
	}
	if fechasFin, ok := query["fecha_fin"]; ok && len(fechasFin) > 0 && fechasFin[0] != "" {
		if fecha, err := time.Parse("2006-01-02", fechasFin[0]); err == nil {
			filtro.FechaFin = fecha
		} else {
			fh.logger.WithError(err).WithField("fecha_fin", fechasFin[0]).Warn("Fecha inválida")
		}
	}

	return filtro
}

// responderJSON responde con datos en formato JSON.
func (fh *ManejadorFeriados) responderJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(data); err != nil {
		fh.logger.WithError(err).Error("No se pudo serializar JSON")
		http.Error(w, "Error interno del servidor", http.StatusInternalServerError)
	}
}

// responderXML responde con datos en formato XML.
func (fh *ManejadorFeriados) responderXML(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/xml")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(xml.Header))

	if err := xml.NewEncoder(w).Encode(data); err != nil {
		fh.logger.WithError(err).Error("No se pudo serializar XML")
		http.Error(w, "Error interno del servidor", http.StatusInternalServerError)
	}
}

// responderError responde con un error en formato JSON, incluyendo status y timestamp.
func (fh *ManejadorFeriados) responderError(w http.ResponseWriter, statusCode int, mensaje string) {
	errorRespuesta := map[string]interface{}{
		"error":     mensaje,
		"timestamp": time.Now().Format(time.RFC3339),
		"status":    statusCode,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	if err := json.NewEncoder(w).Encode(errorRespuesta); err != nil {
		fh.logger.WithError(err).Error("No se pudo serializar error JSON")
		http.Error(w, "Error interno del servidor", http.StatusInternalServerError)
	}
}

// ConfigurarRutas registra las rutas del servicio y aplica el middleware de logging.
func ConfigurarRutas(handler *ManejadorFeriados) *mux.Router {
	router := mux.NewRouter()
	router.Use(middlewareLogging)

	api := router.PathPrefix("/api/v1").Subrouter()
	api.HandleFunc("/feriados", handler.ObtenerFeriados).Methods("GET")
	api.HandleFunc("/feriados/tipos", handler.ObtenerTipos).Methods("GET")
	api.HandleFunc("/feriados/estadisticas", handler.ObtenerEstadisticas).Methods("GET")
	api.HandleFunc("/health", handler.VerificarSalud).Methods("GET")

	router.PathPrefix("/swagger/").Handler(httpSwagger.WrapHandler)

	router.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/api/v1/feriados", http.StatusMovedPermanently)
	})

	return router
}

// middlewareLogging registra cada petición HTTP con detalles útiles para trazabilidad.
func middlewareLogging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		inicio := time.Now()
		wrapped := &respuestaWriter{ResponseWriter: w, statusCode: http.StatusOK}

		next.ServeHTTP(wrapped, r)

		duracion := time.Since(inicio)

		logrus.WithFields(logrus.Fields{
			"método":       r.Method,
			"ruta":         r.URL.Path,
			"query":        r.URL.RawQuery,
			"ip":           r.RemoteAddr,
			"user_agent":   r.UserAgent(),
			"código_estado": wrapped.statusCode,
			"duración":     duracion.String(),
		}).Info("Petición procesada")
	})
}

// respuestaWriter envuelve http.ResponseWriter para capturar el status code en logs.
type respuestaWriter struct {
	http.ResponseWriter
	statusCode int
}

func (rw *respuestaWriter) WriteHeader(code int) {
	rw.statusCode = code
	rw.ResponseWriter.WriteHeader(code)
}
