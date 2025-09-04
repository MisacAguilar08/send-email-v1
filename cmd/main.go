package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	"send_email/internal/adapter/email"
	"send_email/internal/adapter/events"
	httpAdapter "send_email/internal/adapter/http"
	"send_email/internal/adapter/logger"
	"send_email/internal/adapter/repository/memory"
	"send_email/internal/adapter/template"
	"send_email/internal/application/service"
)

func main() {
	// Configuración desde variables de entorno
	config := loadConfig()

	// Inicializar dependencias (adaptadores de salida)
	logger := logger.NewSimpleLogger()
	repo := memory.NewInMemoryEmailRepository(logger)
	templateEngine := template.NewSimpleTemplateEngine(logger)
	eventPublisher := events.NewSimpleEventPublisher(logger)

	// Proveedor de email (SMTP)
	emailProvider := email.NewSMTPProvider(
		config.SMTPHost,
		config.SMTPPort,
		config.SMTPUsername,
		config.SMTPPassword,
		config.SMTPUseTLS,
		logger,
	)

	// Servicio de aplicación (núcleo)
	emailService := service.NewEmailService(
		repo,
		emailProvider,
		templateEngine,
		eventPublisher,
		logger,
	)

	// Adaptador de entrada (HTTP)
	httpHandler := httpAdapter.NewHandler(emailService, logger)

	// Configurar servidor HTTP
	mux := http.NewServeMux()
	httpHandler.RegisterRoutes(mux)

	server := &http.Server{
		Addr:         config.ServerAddr,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Canal para manejar señales del sistema
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	// Iniciar servidor en goroutine
	go func() {
		logger.Info("🚀 Servidor de email iniciado", map[string]interface{}{
			"addr":         config.ServerAddr,
			"smtp_host":    config.SMTPHost,
			"smtp_port":    config.SMTPPort,
			"smtp_use_tls": config.SMTPUseTLS,
		})

		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error("Error iniciando servidor", err, nil)
			os.Exit(1)
		}
	}()

	// Esperar señal de terminación
	<-quit
	logger.Info("Cerrando servidor...", nil)

	// Graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Error cerrando servidor", err, nil)
		os.Exit(1)
	}

	logger.Info("Servidor cerrado correctamente", nil)
}

// Config contiene la configuración de la aplicación
type Config struct {
	ServerAddr   string
	SMTPHost     string
	SMTPPort     int
	SMTPUsername string
	SMTPPassword string
	SMTPUseTLS   bool
}

// loadConfig carga la configuración desde variables de entorno
func loadConfig() Config {
	config := Config{
		ServerAddr:   getEnv("SERVER_ADDR", ":8080"),
		SMTPHost:     getEnv("SMTP_HOST", "localhost"),
		SMTPPort:     getEnvInt("SMTP_PORT", 587),
		SMTPUsername: getEnv("SMTP_USERNAME", ""),
		SMTPPassword: getEnv("SMTP_PASSWORD", ""),
		SMTPUseTLS:   getEnvBool("SMTP_USE_TLS", true),
	}

	// Validar configuración crítica
	if config.SMTPHost == "" {
		log.Fatal("SMTP_HOST es requerido")
	}

	return config
}

// getEnv obtiene una variable de entorno con valor por defecto
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt obtiene una variable de entorno como entero
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
		}
	}
	return defaultValue
}

// getEnvBool obtiene una variable de entorno como booleano
func getEnvBool(key string, defaultValue bool) bool {
	if value := os.Getenv(key); value != "" {
		if boolValue, err := strconv.ParseBool(value); err == nil {
			return boolValue
		}
	}
	return defaultValue
}
