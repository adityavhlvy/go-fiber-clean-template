package utils

import (
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"

	"github.com/rs/zerolog"
)

var (
	appLogger zerolog.Logger
	once      sync.Once
)

// InitLogger initializes a singleton logger for the application.
func InitLogger(env, level string, serviceName string, logPath string) zerolog.Logger {
	once.Do(func() {
		var logFile string
		if logPath != "" {
			logFile = filepath.Join(logPath, "app.log")
		} else {
			// pastikan folder logs ada
			_ = os.MkdirAll("logs", 0755)
			logFile = filepath.Join("logs", "app.log")
		}

		// buka file log
		file, err := os.OpenFile(logFile,
			os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0644)
		if err != nil {
			panic("failed to open log file: " + err.Error())
		}

		zerolog.TimeFieldFormat = time.RFC3339

		console := zerolog.ConsoleWriter{
			Out:        os.Stdout,
			TimeFormat: time.RFC3339,
			NoColor:    false,
		}

		var output io.Writer
		if env == "development" || env == "dev" {
			output = io.MultiWriter(console, file)
		} else {
			// kalau mau selalu tampil di console, hapus if-else dan langsung gunakan MultiWriter
			output = file
		}

		// buat logger dengan timestamp dan service name
		logger := zerolog.New(output).With().
			Timestamp().
			Str("service.name", serviceName).
			Logger()

		// set level global
		switch level {
		case "debug":
			zerolog.SetGlobalLevel(zerolog.DebugLevel)
		case "info":
			zerolog.SetGlobalLevel(zerolog.InfoLevel)
		case "warn":
			zerolog.SetGlobalLevel(zerolog.WarnLevel)
		case "error":
			zerolog.SetGlobalLevel(zerolog.ErrorLevel)
		default:
			zerolog.SetGlobalLevel(zerolog.DebugLevel)
		}

		appLogger = logger
	})

	return appLogger
}

// GetLogger returns the initialized logger or initializes it with defaults.
func GetLogger() zerolog.Logger {
	if (zerolog.Level(0) == 0) && appLogger.GetLevel() == 0 { // check if uninitialized
		return InitLogger("development", "debug", "default-service", "")
	}
	return appLogger
}
