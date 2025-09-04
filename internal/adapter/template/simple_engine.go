package template

import (
	"fmt"
	"html/template"
	"send_email/internal/application/port"
	"strings"
	textTemplate "text/template"
)

// SimpleTemplateEngine implementa TemplateEngine usando templates de Go
type SimpleTemplateEngine struct {
	htmlTemplates map[string]*template.Template
	textTemplates map[string]*textTemplate.Template
	logger        port.Logger
}

// NewSimpleTemplateEngine crea un nuevo motor de plantillas
func NewSimpleTemplateEngine(logger port.Logger) port.TemplateEngine {
	engine := &SimpleTemplateEngine{
		htmlTemplates: make(map[string]*template.Template),
		textTemplates: make(map[string]*textTemplate.Template),
		logger:        logger,
	}

	// Cargar plantillas predefinidas
	engine.loadDefaultTemplates()

	return engine
}

// Render renderiza una plantilla con los datos proporcionados
func (e *SimpleTemplateEngine) Render(templateID string, data map[string]interface{}) (html, text string, err error) {
	e.logger.Debug("Renderizando plantilla", map[string]interface{}{
		"template_id": templateID,
	})

	// Renderizar HTML
	if htmlTmpl, exists := e.htmlTemplates[templateID]; exists {
		var htmlBuilder strings.Builder
		if err := htmlTmpl.Execute(&htmlBuilder, data); err != nil {
			return "", "", fmt.Errorf("error renderizando plantilla HTML: %w", err)
		}
		html = htmlBuilder.String()
	}

	// Renderizar texto
	if textTmpl, exists := e.textTemplates[templateID]; exists {
		var textBuilder strings.Builder
		if err := textTmpl.Execute(&textBuilder, data); err != nil {
			return "", "", fmt.Errorf("error renderizando plantilla de texto: %w", err)
		}
		text = textBuilder.String()
	}

	if html == "" && text == "" {
		return "", "", fmt.Errorf("plantilla '%s' no encontrada", templateID)
	}

	return html, text, nil
}

// Exists verifica si una plantilla existe
func (e *SimpleTemplateEngine) Exists(templateID string) bool {
	_, htmlExists := e.htmlTemplates[templateID]
	_, textExists := e.textTemplates[templateID]
	return htmlExists || textExists
}

// AddHTMLTemplate agrega una plantilla HTML
func (e *SimpleTemplateEngine) AddHTMLTemplate(id, content string) error {
	tmpl, err := template.New(id).Parse(content)
	if err != nil {
		return fmt.Errorf("error parseando plantilla HTML '%s': %w", id, err)
	}

	e.htmlTemplates[id] = tmpl
	e.logger.Info("Plantilla HTML agregada", map[string]interface{}{
		"template_id": id,
	})

	return nil
}

// AddTextTemplate agrega una plantilla de texto
func (e *SimpleTemplateEngine) AddTextTemplate(id, content string) error {
	tmpl, err := textTemplate.New(id).Parse(content)
	if err != nil {
		return fmt.Errorf("error parseando plantilla de texto '%s': %w", id, err)
	}

	e.textTemplates[id] = tmpl
	e.logger.Info("Plantilla de texto agregada", map[string]interface{}{
		"template_id": id,
	})

	return nil
}

// loadDefaultTemplates carga plantillas predefinidas
func (e *SimpleTemplateEngine) loadDefaultTemplates() {
	// Plantilla de bienvenida
	welcomeHTML := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>¡Bienvenido!</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #4CAF50; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background-color: #f9f9f9; }
        .footer { padding: 10px; text-align: center; font-size: 12px; color: #666; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>¡Bienvenido, {{.Name}}!</h1>
        </div>
        <div class="content">
            <p>Nos complace darte la bienvenida a nuestro servicio.</p>
            <p>Tu cuenta ha sido creada exitosamente con el email: <strong>{{.Email}}</strong></p>
            {{if .ActivationLink}}
            <p>Para activar tu cuenta, haz clic en el siguiente enlace:</p>
            <p><a href="{{.ActivationLink}}" style="background-color: #4CAF50; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">Activar Cuenta</a></p>
            {{end}}
        </div>
        <div class="footer">
            <p>Este es un email automático, por favor no respondas.</p>
        </div>
    </div>
</body>
</html>`

	welcomeText := `¡Bienvenido, {{.Name}}!

Nos complace darte la bienvenida a nuestro servicio.

Tu cuenta ha sido creada exitosamente con el email: {{.Email}}

{{if .ActivationLink}}
Para activar tu cuenta, visita el siguiente enlace:
{{.ActivationLink}}
{{end}}

Este es un email automático, por favor no respondas.`

	// Plantilla de notificación
	notificationHTML := `
<!DOCTYPE html>
<html>
<head>
    <meta charset="UTF-8">
    <title>Notificación</title>
    <style>
        body { font-family: Arial, sans-serif; line-height: 1.6; color: #333; }
        .container { max-width: 600px; margin: 0 auto; padding: 20px; }
        .header { background-color: #2196F3; color: white; padding: 20px; text-align: center; }
        .content { padding: 20px; background-color: #f9f9f9; }
        .alert { padding: 15px; margin: 10px 0; border-radius: 5px; }
        .alert-info { background-color: #d1ecf1; border-left: 4px solid #bee5eb; }
        .alert-warning { background-color: #fff3cd; border-left: 4px solid #ffeaa7; }
        .alert-error { background-color: #f8d7da; border-left: 4px solid #f5c6cb; }
    </style>
</head>
<body>
    <div class="container">
        <div class="header">
            <h1>{{.Title}}</h1>
        </div>
        <div class="content">
            <div class="alert alert-{{.Type}}">
                <p>{{.Message}}</p>
            </div>
            {{if .Details}}
            <p><strong>Detalles:</strong></p>
            <p>{{.Details}}</p>
            {{end}}
            {{if .ActionUrl}}
            <p><a href="{{.ActionUrl}}" style="background-color: #2196F3; color: white; padding: 10px 20px; text-decoration: none; border-radius: 5px;">{{.ActionText}}</a></p>
            {{end}}
        </div>
    </div>
</body>
</html>`

	notificationText := `{{.Title}}

{{.Message}}

{{if .Details}}
Detalles: {{.Details}}
{{end}}

{{if .ActionUrl}}
{{.ActionText}}: {{.ActionUrl}}
{{end}}`

	// Agregar plantillas
	e.AddHTMLTemplate("welcome", welcomeHTML)
	e.AddTextTemplate("welcome", welcomeText)
	e.AddHTMLTemplate("notification", notificationHTML)
	e.AddTextTemplate("notification", notificationText)

	e.logger.Info("Plantillas predefinidas cargadas", map[string]interface{}{
		"templates": []string{"welcome", "notification"},
	})
}
