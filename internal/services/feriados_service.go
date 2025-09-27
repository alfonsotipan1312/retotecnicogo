package services

import (
	"fmt"
	"feriados-service/internal/interfaces"
	"feriados-service/internal/models"
	"time"

	"github.com/sirupsen/logrus"
)

// ServicioFeriados maneja la lógica de negocio relacionada con los feriados.
type ServicioFeriados struct {
	almacen interfaces.FeriadosStorageInterface
	logger  *logrus.Logger
}

// NuevoServicioFeriados crea una nueva instancia del servicio de feriados.
func NuevoServicioFeriados(almacen interfaces.FeriadosStorageInterface, logger *logrus.Logger) *ServicioFeriados {
	return &ServicioFeriados{
		almacen: almacen,
		logger:  logger,
	}
}

// ObtenerFeriados devuelve feriados aplicando filtros opcionales (tipo y rango de fechas).
func (s *ServicioFeriados) ObtenerFeriados(filtro models.FiltroFeriados) *models.FeriadosResponse {
	s.logger.WithFields(logrus.Fields{
		"tipo":         filtro.Tipo,
		"fecha_inicio": filtro.FechaInicio,
		"fecha_fin":    filtro.FechaFin,
	}).Info("Obteniendo feriados con filtros")

	var feriados []models.Feriado

	// Si no hay filtros, devolvemos todos
	if filtro.Tipo == "" && filtro.FechaInicio.IsZero() && filtro.FechaFin.IsZero() {
		feriados = s.almacen.ObtenerTodos()
	} else {
		feriados = s.almacen.ObtenerPorFiltro(filtro)
	}

	s.logger.WithField("total_encontrados", len(feriados)).Info("Feriados obtenidos exitosamente")

	return &models.FeriadosResponse{
		Feriados: feriados,
		Total:    len(feriados),
	}
}

// ObtenerTiposDisponibles devuelve todos los tipos de feriados distintos encontrados.
func (s *ServicioFeriados) ObtenerTiposDisponibles() []string {
	s.logger.Info("Obteniendo tipos de feriados disponibles")

	tipos := s.almacen.ObtenerTipos()

	s.logger.WithField("total_tipos", len(tipos)).Info("Tipos obtenidos exitosamente")

	return tipos
}

// ValidarFiltro revisa que los parámetros de un filtro sean coherentes.
// - La fecha de inicio no debe ser mayor que la de fin.
// - Ninguna fecha puede estar a más de un año en el futuro.
func (s *ServicioFeriados) ValidarFiltro(filtro *models.FiltroFeriados) error {
	if !filtro.FechaInicio.IsZero() && !filtro.FechaFin.IsZero() {
		if filtro.FechaInicio.After(filtro.FechaFin) {
			s.logger.WithFields(logrus.Fields{
				"fecha_inicio": filtro.FechaInicio,
				"fecha_fin":    filtro.FechaFin,
			}).Warn("La fecha de inicio es posterior a la fecha de fin")
			return fmt.Errorf("la fecha de inicio no puede ser posterior a la fecha de fin")
		}
	}

	ahora := time.Now()
	unAnoDespues := ahora.AddDate(1, 0, 0)

	if !filtro.FechaInicio.IsZero() && filtro.FechaInicio.After(unAnoDespues) {
		s.logger.WithField("fecha_inicio", filtro.FechaInicio).Warn("Fecha de inicio demasiado futura")
		return fmt.Errorf("la fecha de inicio no puede ser más de un año en el futuro")
	}

	if !filtro.FechaFin.IsZero() && filtro.FechaFin.After(unAnoDespues) {
		s.logger.WithField("fecha_fin", filtro.FechaFin).Warn("Fecha de fin demasiado futura")
		return fmt.Errorf("la fecha de fin no puede ser más de un año en el futuro")
	}

	return nil
}

// ObtenerEstadisticas genera métricas básicas de los feriados:
// - Cantidad total
// - Cantidad de tipos
// - Número de inalienables
// - Conteo por tipo
// - Lista de tipos disponibles
func (s *ServicioFeriados) ObtenerEstadisticas() map[string]interface{} {
	s.logger.Info("Obteniendo estadísticas de feriados")

	todos := s.almacen.ObtenerTodos()
	tipos := s.almacen.ObtenerTipos()

	// Conteo por tipo
	conteoPorTipo := make(map[string]int)
	for _, feriado := range todos {
		conteoPorTipo[feriado.Tipo]++
	}

	// Conteo de inalienables
	inalienables := 0
	for _, feriado := range todos {
		if feriado.Inalienable {
			inalienables++
		}
	}

	estadisticas := map[string]interface{}{
		"total_feriados":        len(todos),
		"total_tipos":           len(tipos),
		"feriados_inalienables": inalienables,
		"conteo_por_tipo":       conteoPorTipo,
		"tipos_disponibles":     tipos,
	}

	s.logger.WithField("estadisticas", estadisticas).Info("Estadísticas obtenidas exitosamente")

	return estadisticas
}
