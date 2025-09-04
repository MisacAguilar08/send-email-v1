package http

import (
	"encoding/json"
	"net/http"
	"send_email/internal/application/port"
	"send_email/internal/domain"
	"strconv"
)

type Handler struct {
	emailService port.EmailService
	logger       port.Logger
}

type SendEmailRequest struct {
	From     EmailAddressDTO   `json:"from"`
	To       []EmailAddressDTO `json:"to"`
	CC       []EmailAddressDTO `json:"cc,omitempty"`
	BCC      []EmailAddressDTO `json:"bcc,omitempty"`
	Subject  string            `json:"subject"`
	HTMLBody string            `json:"html_body,omitempty"`
	TextBody string            `json:"text_body,omitempty"`
	Priority string            `json:"priority,omitempty"`
}

type SendTemplateEmailRequest struct {
	TemplateID string                 `json:"template_id"`
	Data       map[string]interface{} `json:"data"`
	From       EmailAddressDTO        `json:"from"`
	To         []EmailAddressDTO      `json:"to"`
	Subject    string                 `json:"subject"`
}

type EmailAddressDTO struct {
	Email string `json:"email"`
	Name  string `json:"name,omitempty"`
}

type EmailResponse struct {
	ID        string `json:"id"`
	Status    string `json:"status"`
	CreatedAt string `json:"created_at"`
	SentAt    string `json:"sent_at,omitempty"`
}

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    string `json:"code,omitempty"`
	Details string `json:"details,omitempty"`
}

func NewHandler(emailService port.EmailService, logger port.Logger) *Handler {
	return &Handler{
		emailService: emailService,
		logger:       logger,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/api/v1/emails", h.handleEmails)
	mux.HandleFunc("/api/v1/emails/template", h.handleTemplateEmail)
	mux.HandleFunc("/api/v1/emails/", h.handleEmailByID) // Para GET /emails/{id}
	mux.HandleFunc("/api/v1/emails/retry", h.handleRetryEmails)
	mux.HandleFunc("/health", h.handleHealth)
}

func (h *Handler) handleEmails(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodPost:
		h.sendEmail(w, r)
	case http.MethodGet:
		h.getEmailHistory(w, r)
	default:
		h.writeError(w, http.StatusMethodNotAllowed, "Método no permitido", "")
	}
}

func (h *Handler) sendEmail(w http.ResponseWriter, r *http.Request) {
	var req SendEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "JSON inválido", err.Error())
		return
	}

	// Convertir DTOs a entidades de dominio
	from := domain.EmailAddress{Email: req.From.Email, Name: req.From.Name}

	to := make([]domain.EmailAddress, len(req.To))
	for i, addr := range req.To {
		to[i] = domain.EmailAddress{Email: addr.Email, Name: addr.Name}
	}

	// Crear email
	email, err := domain.NewEmail(from, to, req.Subject, req.HTMLBody, req.TextBody)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "Datos de email inválidos", err.Error())
		return
	}

	// Agregar CC y BCC si existen
	if len(req.CC) > 0 {
		cc := make([]domain.EmailAddress, len(req.CC))
		for i, addr := range req.CC {
			cc[i] = domain.EmailAddress{Email: addr.Email, Name: addr.Name}
		}
		email.CC = cc
	}

	if len(req.BCC) > 0 {
		bcc := make([]domain.EmailAddress, len(req.BCC))
		for i, addr := range req.BCC {
			bcc[i] = domain.EmailAddress{Email: addr.Email, Name: addr.Name}
		}
		email.BCC = bcc
	}

	// Enviar email
	if err := h.emailService.SendEmail(r.Context(), email); err != nil {
		h.logger.Error("Error enviando email via HTTP", err, map[string]interface{}{
			"email_id": email.ID.String(),
		})
		h.writeError(w, http.StatusInternalServerError, "Error enviando email", err.Error())
		return
	}

	// Respuesta exitosa
	response := EmailResponse{
		ID:        email.ID.String(),
		Status:    email.Status.String(),
		CreatedAt: email.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if email.SentAt != nil {
		response.SentAt = email.SentAt.Format("2006-01-02T15:04:05Z07:00")
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) handleTemplateEmail(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "Método no permitido", "")
		return
	}

	var req SendTemplateEmailRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, http.StatusBadRequest, "JSON inválido", err.Error())
		return
	}

	// Convertir DTOs
	from := domain.EmailAddress{Email: req.From.Email, Name: req.From.Name}
	to := make([]domain.EmailAddress, len(req.To))
	for i, addr := range req.To {
		to[i] = domain.EmailAddress{Email: addr.Email, Name: addr.Name}
	}

	// Enviar email con plantilla
	if err := h.emailService.SendEmailWithTemplate(
		r.Context(),
		req.TemplateID,
		req.Data,
		from,
		to,
		req.Subject,
	); err != nil {
		h.logger.Error("Error enviando email con plantilla", err, map[string]interface{}{
			"template_id": req.TemplateID,
		})
		h.writeError(w, http.StatusInternalServerError, "Error enviando email", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(map[string]string{"status": "accepted"})
}

func (h *Handler) handleEmailByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		h.writeError(w, http.StatusMethodNotAllowed, "Método no permitido", "")
		return
	}

	// Extraer ID de la URL (simplificado)
	path := r.URL.Path
	if len(path) < len("/api/v1/emails/") {
		h.writeError(w, http.StatusBadRequest, "ID de email requerido", "")
		return
	}

	emailID := path[len("/api/v1/emails/"):]
	if emailID == "" {
		h.writeError(w, http.StatusBadRequest, "ID de email requerido", "")
		return
	}

	email, err := h.emailService.GetEmailStatus(r.Context(), emailID)
	if err != nil {
		h.writeError(w, http.StatusNotFound, "Email no encontrado", err.Error())
		return
	}

	response := EmailResponse{
		ID:        email.ID.String(),
		Status:    email.Status.String(),
		CreatedAt: email.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
	}

	if email.SentAt != nil {
		response.SentAt = email.SentAt.Format("2006-01-02T15:04:05Z07:00")
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *Handler) getEmailHistory(w http.ResponseWriter, r *http.Request) {
	// Parámetros de paginación
	limitStr := r.URL.Query().Get("limit")
	offsetStr := r.URL.Query().Get("offset")

	limit := 10 // default
	offset := 0 // default

	if limitStr != "" {
		if l, err := strconv.Atoi(limitStr); err == nil && l > 0 {
			limit = l
		}
	}

	if offsetStr != "" {
		if o, err := strconv.Atoi(offsetStr); err == nil && o >= 0 {
			offset = o
		}
	}

	emails, err := h.emailService.GetEmailHistory(r.Context(), limit, offset)
	if err != nil {
		h.writeError(w, http.StatusInternalServerError, "Error obteniendo historial", err.Error())
		return
	}

	responses := make([]EmailResponse, len(emails))
	for i, email := range emails {
		responses[i] = EmailResponse{
			ID:        email.ID.String(),
			Status:    email.Status.String(),
			CreatedAt: email.CreatedAt.Format("2006-01-02T15:04:05Z07:00"),
		}
		if email.SentAt != nil {
			responses[i].SentAt = email.SentAt.Format("2006-01-02T15:04:05Z07:00")
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responses)
}

func (h *Handler) handleRetryEmails(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		h.writeError(w, http.StatusMethodNotAllowed, "Método no permitido", "")
		return
	}

	if err := h.emailService.RetryFailedEmails(r.Context()); err != nil {
		h.writeError(w, http.StatusInternalServerError, "Error reintentando emails", err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "completed"})
}

func (h *Handler) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{
		"status":  "healthy",
		"service": "email-service",
	})
}

func (h *Handler) writeError(w http.ResponseWriter, statusCode int, message, details string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	response := ErrorResponse{
		Error:   message,
		Details: details,
	}

	json.NewEncoder(w).Encode(response)
}
