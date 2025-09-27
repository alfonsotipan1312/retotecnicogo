package services

import (
	"context"
	"feriados-service/internal/interfaces"
	"feriados-service/internal/models"
	"testing"
	"time"

	"github.com/sirupsen/logrus"
)

// almacenamientoMock es un mock de almacenamiento usado para pruebas
type almacenamientoMock struct {
	feriados []models.Feriado
}

// Verificamos en compilación que almacenamientoMock cumple la interfaz
var _ interfaces.FeriadosStorageInterface = (*almacenamientoMock)(nil)

func (m *almacenamientoMock) CargarDatosIniciales(ctx context.Context) error {
	return nil
}

func (m *almacenamientoMock) ObtenerTodos() []models.Feriado {
	return m.feriados
}

func (m *almacenamientoMock) ObtenerPorFiltro(filtro models.FiltroFeriados) []models.Feriado {
	filtrados := make([]models.Feriado, 0)

	for _, feriado := range m.feriados {
		// Filtrar por tipo si se especifica
		if filtro.Tipo != "" && feriado.Tipo != filtro.Tipo {
			continue
		}

		// Filtrar por rango de fechas si se especifica
		if !filtro.FechaInicio.IsZero() && feriado.Fecha.Before(filtro.FechaInicio) {
			continue
		}
		if !filtro.FechaFin.IsZero() && feriado.Fecha.After(filtro.FechaFin) {
			continue
		}

		filtrados = append(filtrados, feriado)
	}

	return filtrados
}

func (m *almacenamientoMock) ObtenerTipos() []string {
	mapaTipos := make(map[string]bool)
	for _, feriado := range m.feriados {
		mapaTipos[feriado.Tipo] = true
	}

	tipos := make([]string, 0, len(mapaTipos))
	for tipo := range mapaTipos {
		tipos = append(tipos, tipo)
	}

	return tipos
}

func (m *almacenamientoMock) Contar() int {
	return len(m.feriados)
}

// ---------------- PRUEBAS UNITARIAS ----------------

func TestServicioFeriados_ObtenerFeriados(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.FatalLevel) // Silenciamos logs durante tests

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
		{
			Fecha:       time.Date(2024, 5, 1, 0, 0, 0, 0, time.UTC),
			Titulo:      "Día del Trabajador",
			Telefono:    "+56 2 2345 6789",
			Tipo:        "Civil",
			Inalienable: false,
			Extra:       "Feriado laboral",
		},
	}

	almacenamiento := &almacenamientoMock{feriados: feriados}
	servicio := NuevoServicioFeriados(almacenamiento, logger)

	casos := []struct {
		nombre   string
		filtro   models.FiltroFeriados
		esperado int
	}{
		{
			nombre:   "Sin filtros",
			filtro:   models.FiltroFeriados{},
			esperado: 3,
		},
		{
			nombre: "Filtrar por tipo Civil",
			filtro: models.FiltroFeriados{
				Tipo: "Civil",
			},
			esperado: 2,
		},
		{
			nombre: "Filtrar por tipo Religioso",
			filtro: models.FiltroFeriados{
				Tipo: "Religioso",
			},
			esperado: 1,
		},
		{
			nombre: "Filtrar por rango de fechas",
			filtro: models.FiltroFeriados{
				FechaInicio: time.Date(2024, 2, 1, 0, 0, 0, 0, time.UTC),
				FechaFin:    time.Date(2024, 4, 30, 0, 0, 0, 0, time.UTC),
			},
			esperado: 1,
		},
		{
			nombre: "Filtrar por tipo y rango de fechas",
			filtro: models.FiltroFeriados{
				Tipo:        "Civil",
				FechaInicio: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				FechaFin:    time.Date(2024, 6, 30, 0, 0, 0, 0, time.UTC),
			},
			esperado: 2,
		},
	}

	for _, tt := range casos {
		t.Run(tt.nombre, func(t *testing.T) {
			resultado := servicio.ObtenerFeriados(tt.filtro)

			if resultado.Total != tt.esperado {
				t.Errorf("Total esperado %d, obtenido %d", tt.esperado, resultado.Total)
			}

			if len(resultado.Feriados) != tt.esperado {
				t.Errorf("Cantidad esperada %d, obtenida %d", tt.esperado, len(resultado.Feriados))
			}
		})
	}
}

func TestServicioFeriados_ValidarFiltro(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.FatalLevel)

	servicio := NuevoServicioFeriados(&almacenamientoMock{}, logger)

	casos := []struct {
		nombre   string
		filtro   models.FiltroFeriados
		conError bool
	}{
		{
			nombre: "Filtro válido",
			filtro: models.FiltroFeriados{
				FechaInicio: time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
				FechaFin:    time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
			},
			conError: false,
		},
		{
			nombre: "Fecha inicio mayor a fecha fin",
			filtro: models.FiltroFeriados{
				FechaInicio: time.Date(2024, 12, 31, 0, 0, 0, 0, time.UTC),
				FechaFin:    time.Date(2024, 1, 1, 0, 0, 0, 0, time.UTC),
			},
			conError: true,
		},
		{
			nombre: "Fecha inicio muy futura",
			filtro: models.FiltroFeriados{
				FechaInicio: time.Now().AddDate(2, 0, 0),
			},
			conError: true,
		},
		{
			nombre: "Fecha fin muy futura",
			filtro: models.FiltroFeriados{
				FechaFin: time.Now().AddDate(2, 0, 0),
			},
			conError: true,
		},
	}

	for _, tt := range casos {
		t.Run(tt.nombre, func(t *testing.T) {
			err := servicio.ValidarFiltro(&tt.filtro)

			if tt.conError && err == nil {
				t.Errorf("Se esperaba un error, pero no se obtuvo ninguno")
			}

			if !tt.conError && err != nil {
				t.Errorf("Error inesperado: %v", err)
			}
		})
	}
}

func TestServicioFeriados_ObtenerTiposDisponibles(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.FatalLevel)

	feriados := []models.Feriado{
		{Tipo: "Civil"},
		{Tipo: "Religioso"},
		{Tipo: "Civil"},
		{Tipo: "Regional"},
	}

	almacenamiento := &almacenamientoMock{feriados: feriados}
	servicio := NuevoServicioFeriados(almacenamiento, logger)

	tipos := servicio.ObtenerTiposDisponibles()

	esperados := 3 // Civil, Religioso, Regional
	if len(tipos) != esperados {
		t.Errorf("Cantidad de tipos esperada %d, obtenida %d", esperados, len(tipos))
	}

	// Verificar que no existan duplicados
	mapaTipos := make(map[string]bool)
	for _, tipo := range tipos {
		if mapaTipos[tipo] {
			t.Errorf("Tipo duplicado encontrado: %s", tipo)
		}
		mapaTipos[tipo] = true
	}
}

func TestServicioFeriados_ObtenerEstadisticas(t *testing.T) {
	logger := logrus.New()
	logger.SetLevel(logrus.FatalLevel)

	feriados := []models.Feriado{
		{Tipo: "Civil", Inalienable: true},
		{Tipo: "Religioso", Inalienable: true},
		{Tipo: "Civil", Inalienable: false},
		{Tipo: "Regional", Inalienable: false},
	}

	almacenamiento := &almacenamientoMock{feriados: feriados}
	servicio := NuevoServicioFeriados(almacenamiento, logger)

	estadisticas := servicio.ObtenerEstadisticas()

	if estadisticas["total_feriados"] != 4 {
		t.Errorf("Total de feriados esperado 4, obtenido %v", estadisticas["total_feriados"])
	}

	if estadisticas["total_tipos"] != 3 {
		t.Errorf("Total de tipos esperado 3, obtenido %v", estadisticas["total_tipos"])
	}

	if estadisticas["feriados_inalienables"] != 2 {
		t.Errorf("Feriados inalienables esperados 2, obtenidos %v", estadisticas["feriados_inalienables"])
	}
}
