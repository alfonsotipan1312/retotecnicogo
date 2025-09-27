package storage

import (
	"context"
	"encoding/json"
	"feriados-service/internal/interfaces"
	"feriados-service/internal/models"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"github.com/sirupsen/logrus"
)

// AlmacenFeriados administra la carga y almacenamiento local de los feriados.
type AlmacenFeriados struct {
	feriados []models.Feriado
	mutex    sync.RWMutex
	logger   *logrus.Logger
	apiURL   string
}

// Aseguramos que AlmacenFeriados cumple con la interfaz de almacenamiento.
var _ interfaces.FeriadosStorageInterface = (*AlmacenFeriados)(nil)

// NuevoAlmacenFeriados crea una instancia vacía del almacenamiento de feriados.
func NuevoAlmacenFeriados(logger *logrus.Logger) *AlmacenFeriados {
	return &AlmacenFeriados{
		feriados: make([]models.Feriado, 0),
		logger:   logger,
		apiURL:   "https://api.victorsanmartin.com/feriados/en.json",
	}
}

// CargarDatosIniciales obtiene los feriados desde la API externa
// y los guarda en memoria al iniciar el servicio.
func (a *AlmacenFeriados) CargarDatosIniciales(ctx context.Context) error {
	a.logger.Info("Cargando datos iniciales de feriados desde la API externa...")

	cliente := &http.Client{Timeout: 30 * time.Second}

	req, err := http.NewRequestWithContext(ctx, "GET", a.apiURL, nil)
	if err != nil {
		a.logger.WithError(err).Error("Error al crear la petición HTTP")
		return fmt.Errorf("error al crear request: %w", err)
	}

	resp, err := cliente.Do(req)
	if err != nil {
		a.logger.WithError(err).Error("Error al ejecutar la petición HTTP")
		return fmt.Errorf("error al realizar request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		a.logger.WithField("status_code", resp.StatusCode).Error("Respuesta inválida de la API")
		return fmt.Errorf("API retornó status code: %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		a.logger.WithError(err).Error("Error al leer la respuesta de la API")
		return fmt.Errorf("error al leer respuesta: %w", err)
	}

	var respuestaAPI models.FeriadosAPIResponse
	if err := json.Unmarshal(body, &respuestaAPI); err != nil {
		a.logger.WithError(err).Error("Error al parsear JSON de la API")
		return fmt.Errorf("error al parsear JSON: %w", err)
	}

	if respuestaAPI.Estado != "success" {
		a.logger.WithField("status", respuestaAPI.Estado).Error("La API no respondió con éxito")
		return fmt.Errorf("API retornó status: %s", respuestaAPI.Estado)
	}

	feriadosProcesados := make([]models.Feriado, 0, len(respuestaAPI.Datos))
	for _, f := range respuestaAPI.Datos {
		feriado, err := f.ToFeriado()
		if err != nil {
			a.logger.WithError(err).WithField("feriado", f).Warn("No se pudo convertir un feriado, se omite")
			continue
		}

		// Si del Api no viene el Telefono lo asigno
		if feriado.Telefono == "" {
			feriado.Telefono = "+593 989872938"
		}

		feriadosProcesados = append(feriadosProcesados, *feriado)
	}

	a.mutex.Lock()
	a.feriados = feriadosProcesados
	a.mutex.Unlock()

	a.logger.WithField("total_feriados", len(feriadosProcesados)).Info("Feriados cargados exitosamente")
	return nil
}

// ObtenerTodos retorna todos los feriados almacenados en memoria.
func (a *AlmacenFeriados) ObtenerTodos() []models.Feriado {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	copia := make([]models.Feriado, len(a.feriados))
	copy(copia, a.feriados)

	return copia
}

// ObtenerPorFiltro devuelve los feriados que cumplen con el filtro dado.
func (a *AlmacenFeriados) ObtenerPorFiltro(filtro models.FiltroFeriados) []models.Feriado {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	filtrados := make([]models.Feriado, 0)

	for _, feriado := range a.feriados {
		if filtro.Tipo != "" && feriado.Tipo != filtro.Tipo {
			continue
		}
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

// ObtenerTipos retorna los tipos únicos de feriados disponibles.
func (a *AlmacenFeriados) ObtenerTipos() []string {
	a.mutex.RLock()
	defer a.mutex.RUnlock()

	tiposMap := make(map[string]bool)
	for _, f := range a.feriados {
		tiposMap[f.Tipo] = true
	}

	tipos := make([]string, 0, len(tiposMap))
	for tipo := range tiposMap {
		tipos = append(tipos, tipo)
	}

	return tipos
}

// Contar retorna la cantidad de feriados almacenados.
func (a *AlmacenFeriados) Contar() int {
	a.mutex.RLock()
	defer a.mutex.RUnlock()
	return len(a.feriados)
}
