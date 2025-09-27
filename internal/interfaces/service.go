package interfaces

import (
	"context"
	"feriados-service/internal/models"
)

// FeriadosStorageInterface define la interfaz para la persistencia de feriados.
// Permite abstraer el origen de datos (base de datos, API externa, etc.).
type FeriadosStorageInterface interface {
	// CargarDatosIniciales esta funcion carga los datos iniciales desde una fuente externa
	CargarDatosIniciales(ctx context.Context) error

	// ObtenerTodos esta funcion devuelve todos los feriados disponibles.
	ObtenerTodos() []models.Feriado

	// ObtenerPorFiltro esta funcion devuelve los feriados que cumplen con el filtro recibido.
	ObtenerPorFiltro(filtro models.FiltroFeriados) []models.Feriado

	// ObtenerTipos devuelve la lista de tipos de feriados reconocidos.
	ObtenerTipos() []string

	// Contar devuelve el número total de feriados almacenados.
	Contar() int
}

// FeriadosService define la interfaz para la lógica de negocio de feriados
type FeriadosService interface {
	// ObtenerFeriados devuelve feriados aplicando filtros opcionales
	ObtenerFeriados(filtro models.FiltroFeriados) *models.FeriadosResponse

	// ObtenerTiposDisponibles devuelve todos los tipos de feriados distintos
	ObtenerTiposDisponibles() []string

	// ValidarFiltro revisa que los parámetros de un filtro sean coherentes
	ValidarFiltro(filtro *models.FiltroFeriados) error

	// ObtenerEstadisticas genera métricas básicas de los feriados
	ObtenerEstadisticas() map[string]interface{}
}
