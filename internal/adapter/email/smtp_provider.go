package email

import (
	"context"
	"crypto/tls"
	"fmt"
	"net/smtp"
	"send_email/internal/application/port"
	"send_email/internal/domain"
	"strings"
)

// SMTPProvider implementa EmailProvider usando SMTP
type SMTPProvider struct {
	host     string
	port     int
	username string
	password string
	useTLS   bool
	logger   port.Logger
}

// NewSMTPProvider crea un nuevo proveedor SMTP
func NewSMTPProvider(host string, port int, username, password string, useTLS bool, logger port.Logger) port.EmailProvider {
	return &SMTPProvider{
		host:     host,
		port:     port,
		username: username,
		password: password,
		useTLS:   useTLS,
		logger:   logger,
	}
}

// Send envía un email usando SMTP
func (p *SMTPProvider) Send(ctx context.Context, email *domain.Email) error {
	p.logger.Debug("Enviando email via SMTP", map[string]interface{}{
		"host":     p.host,
		"port":     p.port,
		"email_id": email.ID.String(),
	})

	// Construir dirección del servidor
	addr := fmt.Sprintf("%s:%d", p.host, p.port)

	// Configurar autenticación
	auth := smtp.PlainAuth("", p.username, p.password, p.host)

	// Construir lista de destinatarios
	var recipients []string
	for _, to := range email.To {
		recipients = append(recipients, to.Email)
	}
	for _, cc := range email.CC {
		recipients = append(recipients, cc.Email)
	}
	for _, bcc := range email.BCC {
		recipients = append(recipients, bcc.Email)
	}

	// Construir mensaje
	message := p.buildMessage(email)

	// Enviar email
	if p.useTLS {
		return p.sendWithTLS(addr, auth, email.From.Email, recipients, message)
	}

	return smtp.SendMail(addr, auth, email.From.Email, recipients, []byte(message))
}

// sendWithTLS envía email usando TLS
func (p *SMTPProvider) sendWithTLS(addr string, auth smtp.Auth, from string, to []string, message string) error {
	// Crear conexión TLS
	tlsConfig := &tls.Config{
		ServerName: p.host,
	}

	conn, err := tls.Dial("tcp", addr, tlsConfig)
	if err != nil {
		return fmt.Errorf("error conectando con TLS: %w", err)
	}
	defer conn.Close()

	// Crear cliente SMTP
	client, err := smtp.NewClient(conn, p.host)
	if err != nil {
		return fmt.Errorf("error creando cliente SMTP: %w", err)
	}
	defer client.Quit()

	// Autenticar
	if err := client.Auth(auth); err != nil {
		return fmt.Errorf("error autenticando: %w", err)
	}

	// Establecer remitente
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("error estableciendo remitente: %w", err)
	}

	// Establecer destinatarios
	for _, recipient := range to {
		if err := client.Rcpt(recipient); err != nil {
			return fmt.Errorf("error estableciendo destinatario %s: %w", recipient, err)
		}
	}

	// Enviar mensaje
	writer, err := client.Data()
	if err != nil {
		return fmt.Errorf("error iniciando envío de datos: %w", err)
	}

	_, err = writer.Write([]byte(message))
	if err != nil {
		return fmt.Errorf("error escribiendo mensaje: %w", err)
	}

	return writer.Close()
}

// buildMessage construye el mensaje de email en formato RFC 5322
func (p *SMTPProvider) buildMessage(email *domain.Email) string {
	var message strings.Builder

	// Headers básicos
	message.WriteString(fmt.Sprintf("From: %s\r\n", p.formatAddress(email.From)))

	// To
	if len(email.To) > 0 {
		var toAddresses []string
		for _, addr := range email.To {
			toAddresses = append(toAddresses, p.formatAddress(addr))
		}
		message.WriteString(fmt.Sprintf("To: %s\r\n", strings.Join(toAddresses, ", ")))
	}

	// CC
	if len(email.CC) > 0 {
		var ccAddresses []string
		for _, addr := range email.CC {
			ccAddresses = append(ccAddresses, p.formatAddress(addr))
		}
		message.WriteString(fmt.Sprintf("Cc: %s\r\n", strings.Join(ccAddresses, ", ")))
	}

	// Subject
	message.WriteString(fmt.Sprintf("Subject: %s\r\n", email.Subject))

	// MIME headers para contenido mixto
	message.WriteString("MIME-Version: 1.0\r\n")

	if email.Body.HTML != "" && email.Body.Text != "" {
		// Contenido multipart
		boundary := "boundary-email-service-12345"
		message.WriteString(fmt.Sprintf("Content-Type: multipart/alternative; boundary=\"%s\"\r\n", boundary))
		message.WriteString("\r\n")

		// Parte texto
		message.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		message.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		message.WriteString("\r\n")
		message.WriteString(email.Body.Text)
		message.WriteString("\r\n")

		// Parte HTML
		message.WriteString(fmt.Sprintf("--%s\r\n", boundary))
		message.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		message.WriteString("\r\n")
		message.WriteString(email.Body.HTML)
		message.WriteString("\r\n")

		message.WriteString(fmt.Sprintf("--%s--\r\n", boundary))
	} else if email.Body.HTML != "" {
		// Solo HTML
		message.WriteString("Content-Type: text/html; charset=UTF-8\r\n")
		message.WriteString("\r\n")
		message.WriteString(email.Body.HTML)
	} else {
		// Solo texto
		message.WriteString("Content-Type: text/plain; charset=UTF-8\r\n")
		message.WriteString("\r\n")
		message.WriteString(email.Body.Text)
	}

	return message.String()
}

// formatAddress formatea una dirección de email con nombre
func (p *SMTPProvider) formatAddress(addr domain.EmailAddress) string {
	if addr.Name != "" {
		return fmt.Sprintf("%s <%s>", addr.Name, addr.Email)
	}
	return addr.Email
}

// GetName retorna el nombre del proveedor
func (p *SMTPProvider) GetName() string {
	return "SMTP"
}

// IsHealthy verifica si el proveedor está funcionando
func (p *SMTPProvider) IsHealthy(ctx context.Context) error {
	addr := fmt.Sprintf("%s:%d", p.host, p.port)

	if p.useTLS {
		tlsConfig := &tls.Config{ServerName: p.host}
		conn, err := tls.Dial("tcp", addr, tlsConfig)
		if err != nil {
			return fmt.Errorf("no se puede conectar al servidor SMTP: %w", err)
		}
		conn.Close()
	} else {
		client, err := smtp.Dial(addr)
		if err != nil {
			return fmt.Errorf("no se puede conectar al servidor SMTP: %w", err)
		}
		client.Quit()
	}

	return nil
}
