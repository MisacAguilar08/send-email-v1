package logger

import (
	"encoding/json"
	"log"
	"os"
	"send_email/internal/application/port"
	"time"
)

// SimpleLogger implementa Logger usando el paquete log estándar
type SimpleLogger struct {
	logger *log.Logger
}

// NewSimpleLogger crea un nuevo logger simple
func NewSimpleLogger() port.Logger {
	return &SimpleLogger{
		logger: log.New(os.Stdout, "[EMAIL-SERVICE] ", log.LstdFlags),
	}
}

// Info registra un mensaje informativo
func (l *SimpleLogger) Info(msg string, fields map[string]interface{}) {
	l.logWithLevel("INFO", msg, fields)
}

// Error registra un mensaje de error
func (l *SimpleLogger) Error(msg string, err error, fields map[string]interface{}) {
	if fields == nil {
		fields = make(map[string]interface{})
	}
	if err != nil {
		fields["error"] = err.Error()
	}
	l.logWithLevel("ERROR", msg, fields)
}

// Warn registra un mensaje de advertencia
func (l *SimpleLogger) Warn(msg string, fields map[string]interface{}) {
	l.logWithLevel("WARN", msg, fields)
}

// Debug registra un mensaje de debug
func (l *SimpleLogger) Debug(msg string, fields map[string]interface{}) {
	l.logWithLevel("DEBUG", msg, fields)
}

// logWithLevel registra un mensaje con nivel y campos
func (l *SimpleLogger) logWithLevel(level, msg string, fields map[string]interface{}) {
	logEntry := map[string]interface{}{
		"timestamp": time.Now().Format(time.RFC3339),
		"level":     level,
		"message":   msg,
	}

	// Agregar campos adicionales
	if fields != nil {
		for k, v := range fields {
			logEntry[k] = v
		}
	}

	// Serializar a JSON para logging estructurado
	if jsonData, err := json.Marshal(logEntry); err == nil {
		l.logger.Println(string(jsonData))
	} else {
		// Fallback a logging simple si falla JSON
		l.logger.Printf("[%s] %s %v", level, msg, fields)
	}
}
