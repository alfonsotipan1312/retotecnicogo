// @title API de Feriados
// @version 1.0
// @description API para consultar feriados de Chile con filtros por tipo, fecha y soporte para JSON/XML
// @termsOfService http://swagger.io/terms/

// @contact.name Soporte API
// @contact.url http://www.swagger.io/support
// @contact.email support@swagger.io

// @license.name Apache 2.0
// @license.url http://www.apache.org/licenses/LICENSE-2.0.html

// @host localhost:8080
// @BasePath /api/v1

// @schemes http https
package main

import (
	"context"
	_ "feriados-service/docs"
	"feriados-service/internal/config"
	"feriados-service/internal/handlers"
	"feriados-service/internal/services"
	"feriados-service/internal/storage"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	// Configurar logger
	logger := config.NuevoLogger()
	logger.Info("Iniciando servicio de feriados...")

	// Inicializar contexto con datos de feriados
	ctx := context.Background()
	almacenFeriados := storage.NuevoAlmacenFeriados(logger)

	// Cargar datos iniciales
	if err := almacenFeriados.CargarDatosIniciales(ctx); err != nil {
		logger.WithError(err).Fatal("Error al cargar datos iniciales de feriados")
	}

	// Inicializar servicio
	servicioFeriados := services.NuevoServicioFeriados(almacenFeriados, logger)

	// Inicializar manejadores (handlers)
	manejadorFeriados := handlers.NuevoManejadorFeriados(servicioFeriados, logger)

	// Configurar rutas
	router := handlers.ConfigurarRutas(manejadorFeriados)

	// Configurar servidor HTTP
	servidor := &http.Server{
		Addr:         ":8080",
		Handler:      router,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Iniciar servidor en una goroutine
	go func() {
		logger.Info("Servidor iniciado en puerto 8080")
		if err := servidor.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.WithError(err).Fatal("Error al iniciar servidor")
		}
	}()

	// Esperar señal de interrupción (Ctrl+C o kill)
	senalSalida := make(chan os.Signal, 1)
	signal.Notify(senalSalida, syscall.SIGINT, syscall.SIGTERM)
	<-senalSalida

	logger.Info("Cerrando servidor...")

	// Cerrar servidor con timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := servidor.Shutdown(ctx); err != nil {
		logger.WithError(err).Fatal("Error al cerrar servidor")
	}

	logger.Info("Servidor cerrado correctamente")
}
