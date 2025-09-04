package domain

import (
	"errors"
	"fmt"
	"regexp"
	"time"

	"github.com/google/uuid"
)

// Email representa un email en el dominio
type Email struct {
	ID          uuid.UUID
	From        EmailAddress
	To          []EmailAddress
	CC          []EmailAddress
	BCC         []EmailAddress
	Subject     string
	Body        EmailBody
	Attachments []Attachment
	Priority    Priority
	Status      EmailStatus
	CreatedAt   time.Time
	SentAt      *time.Time
	Attempts    int
	MaxAttempts int
	LastError   string
}

// EmailAddress representa una dirección de email válida
type EmailAddress struct {
	Email string
	Name  string
}

// EmailBody contiene el contenido del email
type EmailBody struct {
	HTML string
	Text string
}

// Attachment representa un archivo adjunto
type Attachment struct {
	Filename    string
	ContentType string
	Data        []byte
}

// Priority define la prioridad del email
type Priority int

const (
	PriorityLow Priority = iota
	PriorityNormal
	PriorityHigh
	PriorityUrgent
)

// EmailStatus define el estado del email
type EmailStatus int

const (
	StatusPending EmailStatus = iota
	StatusSending
	StatusSent
	StatusFailed
	StatusRetrying
)

// NewEmail crea un nuevo email con validaciones
func NewEmail(from EmailAddress, to []EmailAddress, subject, htmlBody, textBody string) (*Email, error) {
	if err := from.Validate(); err != nil {
		return nil, fmt.Errorf("dirección 'from' inválida: %w", err)
	}

	if len(to) == 0 {
		return nil, errors.New("debe especificar al menos un destinatario")
	}

	for _, addr := range to {
		if err := addr.Validate(); err != nil {
			return nil, fmt.Errorf("dirección 'to' inválida (%s): %w", addr.Email, err)
		}
	}

	if subject == "" {
		return nil, errors.New("el asunto no puede estar vacío")
	}

	if htmlBody == "" && textBody == "" {
		return nil, errors.New("el email debe tener contenido HTML o texto")
	}

	return &Email{
		ID:          uuid.New(),
		From:        from,
		To:          to,
		Subject:     subject,
		Body:        EmailBody{HTML: htmlBody, Text: textBody},
		Priority:    PriorityNormal,
		Status:      StatusPending,
		CreatedAt:   time.Now(),
		MaxAttempts: 3,
	}, nil
}

// Validate valida una dirección de email
func (ea EmailAddress) Validate() error {
	if ea.Email == "" {
		return errors.New("email no puede estar vacío")
	}

	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	if !emailRegex.MatchString(ea.Email) {
		return errors.New("formato de email inválido")
	}

	return nil
}

// CanRetry verifica si el email puede ser reintentado
func (e *Email) CanRetry() bool {
	return e.Status == StatusFailed && e.Attempts < e.MaxAttempts
}

// MarkAsSending marca el email como enviándose
func (e *Email) MarkAsSending() {
	e.Status = StatusSending
	e.Attempts++
}

// MarkAsSent marca el email como enviado exitosamente
func (e *Email) MarkAsSent() {
	e.Status = StatusSent
	now := time.Now()
	e.SentAt = &now
	e.LastError = ""
}

// MarkAsFailed marca el email como fallido
func (e *Email) MarkAsFailed(err error) {
	if e.CanRetry() {
		e.Status = StatusRetrying
	} else {
		e.Status = StatusFailed
	}
	e.LastError = err.Error()
}

// String implementa fmt.Stringer para Priority
func (p Priority) String() string {
	switch p {
	case PriorityLow:
		return "low"
	case PriorityNormal:
		return "normal"
	case PriorityHigh:
		return "high"
	case PriorityUrgent:
		return "urgent"
	default:
		return "unknown"
	}
}

// String implementa fmt.Stringer para EmailStatus
func (s EmailStatus) String() string {
	switch s {
	case StatusPending:
		return "pending"
	case StatusSending:
		return "sending"
	case StatusSent:
		return "sent"
	case StatusFailed:
		return "failed"
	case StatusRetrying:
		return "retrying"
	default:
		return "unknown"
	}
}