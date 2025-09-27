// Package config contiene la configuración base de la aplicación.
// Incluye la inicialización del logger y, en el futuro, podría tener
// la configuración de base de datos, variables de entorno, etc.
package config

import (
	"os"

	"github.com/sirupsen/logrus"
)

const nivelLogPorDefecto = "info"

// NuevoLogger inicializa y retorna un logger configurado para la aplicación.
// - Formato JSON (amigable para sistemas de logging centralizado).
// - Nivel de log configurable vía la variable de entorno LOG_LEVEL.
// - Salida por stdout (ideal para contenedores).
func NuevoLogger() *logrus.Logger {
	logger := logrus.New()

	// Se usa formato JSON con un timestamp legible
	logger.SetFormatter(&logrus.JSONFormatter{
		TimestampFormat: "2006-01-02 15:04:05",
	})

	// Se determina el nivel desde variable de entorno
	nivelLog := os.Getenv("LOG_LEVEL")
	if nivelLog == "" {
		nivelLog = nivelLogPorDefecto
	}

	nivel, err := logrus.ParseLevel(nivelLog)
	if err != nil {
		// Si el valor es inválido, se va al nivel por defecto
		logger.Warnf("Nivel de log inválido '%s', usando nivel por defecto '%s'", nivelLog, nivelLogPorDefecto)
		nivel = logrus.InfoLevel
	}

	logger.SetLevel(nivel)
	logger.SetOutput(os.Stdout)

	// El log inicial para confirmar la configuración
	logger.Infof("Logger inicializado en nivel: %s", nivel)

	return logger
}
