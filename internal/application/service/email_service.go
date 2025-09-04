package service

import (
	"context"
	"encoding/json"
	"fmt"
	"send_email/internal/application/port"
	"send_email/internal/domain"
)

type emailService struct {
	repo           port.EmailRepository
	provider       port.EmailProvider
	templateEngine port.TemplateEngine
	eventPublisher port.EventPublisher
	logger         port.Logger
}

// NewEmailService crea una nueva instancia del servicio de email
func NewEmailService(
	repo port.EmailRepository,
	provider port.EmailProvider,
	templateEngine port.TemplateEngine,
	eventPublisher port.EventPublisher,
	logger port.Logger,
) port.EmailService {
	return &emailService{
		repo:           repo,
		provider:       provider,
		templateEngine: templateEngine,
		eventPublisher: eventPublisher,
		logger:         logger,
	}
}

// SendEmail envía un email directamente
func (s *emailService) SendEmail(ctx context.Context, email *domain.Email) error {
	s.logger.Info("Iniciando envío de email", map[string]interface{}{
		"email_id": email.ID.String(),
		"to":       email.To[0].Email,
		"subject":  email.Subject,
	})

	// Guardar en repositorio
	if err := s.repo.Save(ctx, email); err != nil {
		s.logger.Error("Error guardando email", err, map[string]interface{}{
			"email_id": email.ID.String(),
		})
		return fmt.Errorf("error guardando email: %w", err)
	}

	// Marcar como enviándose
	email.MarkAsSending()
	if err := s.repo.Update(ctx, email); err != nil {
		s.logger.Error("Error actualizando estado del email", err, map[string]interface{}{
			"email_id": email.ID.String(),
		})
		return fmt.Errorf("error actualizando email: %w", err)
	}

	// Enviar usando el proveedor
	if err := s.provider.Send(ctx, email); err != nil {
		email.MarkAsFailed(err)
		s.repo.Update(ctx, email)

		s.logger.Error("Error enviando email", err, map[string]interface{}{
			"email_id": email.ID.String(),
			"provider": s.provider.GetName(),
		})

		// Publicar evento de fallo
		s.eventPublisher.PublishEmailFailed(ctx, email, err)

		return fmt.Errorf("error enviando email: %w", err)
	}

	// Marcar como enviado
	email.MarkAsSent()
	if err := s.repo.Update(ctx, email); err != nil {
		s.logger.Error("Error actualizando email como enviado", err, map[string]interface{}{
			"email_id": email.ID.String(),
		})
		// No retornamos error aquí porque el email sí se envió
	}

	// Publicar evento de éxito
	s.eventPublisher.PublishEmailSent(ctx, email)

	s.logger.Info("Email enviado exitosamente", map[string]interface{}{
		"email_id": email.ID.String(),
		"provider": s.provider.GetName(),
	})

	return nil
}

// SendEmailWithTemplate envía un email usando una plantilla
func (s *emailService) SendEmailWithTemplate(
	ctx context.Context,
	templateID string,
	data map[string]interface{},
	from domain.EmailAddress,
	to []domain.EmailAddress,
	subject string,
) error {
	s.logger.Info("Enviando email con plantilla", map[string]interface{}{
		"template_id": templateID,
		"to":          to[0].Email,
		"subject":     subject,
	})

	// Verificar que la plantilla existe
	if !s.templateEngine.Exists(templateID) {
		return fmt.Errorf("plantilla '%s' no encontrada", templateID)
	}

	// Renderizar plantilla
	htmlBody, textBody, err := s.templateEngine.Render(templateID, data)
	if err != nil {
		s.logger.Error("Error renderizando plantilla", err, map[string]interface{}{
			"template_id": templateID,
		})
		return fmt.Errorf("error renderizando plantilla: %w", err)
	}

	// Crear email
	email, err := domain.NewEmail(from, to, subject, htmlBody, textBody)
	if err != nil {
		return fmt.Errorf("error creando email: %w", err)
	}

	// Enviar email
	return s.SendEmail(ctx, email)
}

// GetEmailStatus obtiene el estado de un email
func (s *emailService) GetEmailStatus(ctx context.Context, emailID string) (*domain.Email, error) {
	email, err := s.repo.FindByID(ctx, emailID)
	if err != nil {
		s.logger.Error("Error obteniendo email", err, map[string]interface{}{
			"email_id": emailID,
		})
		return nil, fmt.Errorf("error obteniendo email: %w", err)
	}

	return email, nil
}

// GetEmailHistory obtiene el historial de emails
func (s *emailService) GetEmailHistory(ctx context.Context, limit, offset int) ([]*domain.Email, error) {
	emails, err := s.repo.FindAll(ctx, limit, offset)
	if err != nil {
		s.logger.Error("Error obteniendo historial de emails", err, map[string]interface{}{
			"limit":  limit,
			"offset": offset,
		})
		return nil, fmt.Errorf("error obteniendo historial: %w", err)
	}

	return emails, nil
}

// RetryFailedEmails reintenta enviar emails fallidos
func (s *emailService) RetryFailedEmails(ctx context.Context) error {
	s.logger.Info("Iniciando reintento de emails fallidos", nil)

	failedEmails, err := s.repo.FindByStatus(ctx, domain.StatusFailed, 100, 0)
	if err != nil {
		return fmt.Errorf("error obteniendo emails fallidos: %w", err)
	}

	retryCount := 0
	for _, email := range failedEmails {
		if email.CanRetry() {
			if err := s.SendEmail(ctx, email); err != nil {
				s.logger.Error("Error reintentando email", err, map[string]interface{}{
					"email_id": email.ID.String(),
				})
				continue
			}
			retryCount++
		}
	}

	s.logger.Info("Reintento de emails completado", map[string]interface{}{
		"total_failed": len(failedEmails),
		"retried":      retryCount,
	})

	return nil
}

// EmailQueueHandler maneja emails recibidos por cola
type EmailQueueHandler struct {
	emailService port.EmailService
	logger       port.Logger
}

// NewEmailQueueHandler crea un nuevo handler para la cola
func NewEmailQueueHandler(emailService port.EmailService, logger port.Logger) *EmailQueueHandler {
	return &EmailQueueHandler{
		emailService: emailService,
		logger:       logger,
	}
}

// HandleMessage procesa un mensaje de la cola
func (h *EmailQueueHandler) HandleMessage(ctx context.Context, message []byte) error {
	h.logger.Debug("Procesando mensaje de cola", map[string]interface{}{
		"message_size": len(message),
	})

	var email domain.Email
	if err := json.Unmarshal(message, &email); err != nil {
		h.logger.Error("Error deserializando mensaje", err, nil)
		return fmt.Errorf("error deserializando mensaje: %w", err)
	}

	return h.emailService.SendEmail(ctx, &email)
}
