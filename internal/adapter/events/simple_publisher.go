package events

import (
	"context"
	"send_email/internal/application/port"
	"send_email/internal/domain"
)

// SimpleEventPublisher implementa EventPublisher de forma simple
type SimpleEventPublisher struct {
	logger port.Logger
}

// NewSimpleEventPublisher crea un nuevo publicador de eventos
func NewSimpleEventPublisher(logger port.Logger) port.EventPublisher {
	return &SimpleEventPublisher{
		logger: logger,
	}
}

// PublishEmailSent publica un evento cuando un email es enviado exitosamente
func (p *SimpleEventPublisher) PublishEmailSent(ctx context.Context, email *domain.Email) error {
	p.logger.Info("Evento: Email enviado", map[string]interface{}{
		"event_type": "email_sent",
		"email_id":   email.ID.String(),
		"to":         email.To[0].Email,
		"subject":    email.Subject,
		"sent_at":    email.SentAt,
	})

	// Aquí podrías integrar con un sistema de eventos real como:
	// - Apache Kafka
	// - RabbitMQ
	// - AWS EventBridge
	// - Google Pub/Sub
	// etc.

	return nil
}

// PublishEmailFailed publica un evento cuando falla el envío de un email
func (p *SimpleEventPublisher) PublishEmailFailed(ctx context.Context, email *domain.Email, err error) error {
	p.logger.Error("Evento: Email falló", err, map[string]interface{}{
		"event_type":   "email_failed",
		"email_id":     email.ID.String(),
		"to":           email.To[0].Email,
		"subject":      email.Subject,
		"attempts":     email.Attempts,
		"max_attempts": email.MaxAttempts,
		"can_retry":    email.CanRetry(),
	})

	// Aquí también integrarías con tu sistema de eventos

	return nil
}
