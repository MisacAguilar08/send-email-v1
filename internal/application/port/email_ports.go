package port

import (
	"context"
	"send_email/internal/domain"
)

// EmailService es el INPUT PORT - cómo el exterior interactúa con nuestro servicio
type EmailService interface {
	// Envío directo
	SendEmail(ctx context.Context, email *domain.Email) error
	SendEmailWithTemplate(ctx context.Context, templateID string, data map[string]interface{}, from domain.EmailAddress, to []domain.EmailAddress, subject string) error

	// Consultas
	GetEmailStatus(ctx context.Context, emailID string) (*domain.Email, error)
	GetEmailHistory(ctx context.Context, limit, offset int) ([]*domain.Email, error)

	// Reenvío
	RetryFailedEmails(ctx context.Context) error
}

// EmailProvider es un OUTPUT PORT - abstrae el proveedor de email (SMTP, SendGrid, etc.)
type EmailProvider interface {
	Send(ctx context.Context, email *domain.Email) error
	GetName() string
	IsHealthy(ctx context.Context) error
}

// EmailRepository es un OUTPUT PORT - persistencia de emails
type EmailRepository interface {
	Save(ctx context.Context, email *domain.Email) error
	FindByID(ctx context.Context, id string) (*domain.Email, error)
	FindByStatus(ctx context.Context, status domain.EmailStatus, limit, offset int) ([]*domain.Email, error)
	FindAll(ctx context.Context, limit, offset int) ([]*domain.Email, error)
	Update(ctx context.Context, email *domain.Email) error
}

// TemplateEngine es un OUTPUT PORT - manejo de plantillas
type TemplateEngine interface {
	Render(templateID string, data map[string]interface{}) (html, text string, err error)
	Exists(templateID string) bool
}

// EventPublisher es un OUTPUT PORT - publicación de eventos
type EventPublisher interface {
	PublishEmailSent(ctx context.Context, email *domain.Email) error
	PublishEmailFailed(ctx context.Context, email *domain.Email, err error) error
}

// Logger es un OUTPUT PORT - logging estructurado
type Logger interface {
	Info(msg string, fields map[string]interface{})
	Error(msg string, err error, fields map[string]interface{})
	Warn(msg string, fields map[string]interface{})
	Debug(msg string, fields map[string]interface{})
}
