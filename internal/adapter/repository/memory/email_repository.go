package memory

import (
	"context"
	"fmt"
	"send_email/internal/application/port"
	"send_email/internal/domain"
	"sync"
)

// InMemoryEmailRepository implementa EmailRepository usando memoria
type InMemoryEmailRepository struct {
	emails map[string]*domain.Email
	mutex  sync.RWMutex
	logger port.Logger
}

// NewInMemoryEmailRepository crea un nuevo repositorio en memoria
func NewInMemoryEmailRepository(logger port.Logger) port.EmailRepository {
	return &InMemoryEmailRepository{
		emails: make(map[string]*domain.Email),
		logger: logger,
	}
}

// Save guarda un email en memoria
func (r *InMemoryEmailRepository) Save(ctx context.Context, email *domain.Email) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.emails[email.ID.String()] = email

	r.logger.Debug("Email guardado en repositorio", map[string]interface{}{
		"email_id": email.ID.String(),
		"status":   email.Status.String(),
	})

	return nil
}

// FindByID busca un email por ID
func (r *InMemoryEmailRepository) FindByID(ctx context.Context, id string) (*domain.Email, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	email, exists := r.emails[id]
	if !exists {
		return nil, fmt.Errorf("email con ID '%s' no encontrado", id)
	}

	return email, nil
}

// FindByStatus busca emails por estado
func (r *InMemoryEmailRepository) FindByStatus(ctx context.Context, status domain.EmailStatus, limit, offset int) ([]*domain.Email, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var result []*domain.Email
	count := 0
	skipped := 0

	for _, email := range r.emails {
		if email.Status == status {
			if skipped < offset {
				skipped++
				continue
			}

			if count >= limit {
				break
			}

			result = append(result, email)
			count++
		}
	}

	r.logger.Debug("Emails encontrados por estado", map[string]interface{}{
		"status": status.String(),
		"count":  len(result),
		"limit":  limit,
		"offset": offset,
	})

	return result, nil
}

// FindAll obtiene todos los emails con paginación
func (r *InMemoryEmailRepository) FindAll(ctx context.Context, limit, offset int) ([]*domain.Email, error) {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	var result []*domain.Email
	count := 0
	skipped := 0

	for _, email := range r.emails {
		if skipped < offset {
			skipped++
			continue
		}

		if count >= limit {
			break
		}

		result = append(result, email)
		count++
	}

	r.logger.Debug("Todos los emails obtenidos", map[string]interface{}{
		"count":  len(result),
		"limit":  limit,
		"offset": offset,
		"total":  len(r.emails),
	})

	return result, nil
}

// Update actualiza un email existente
func (r *InMemoryEmailRepository) Update(ctx context.Context, email *domain.Email) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	id := email.ID.String()
	if _, exists := r.emails[id]; !exists {
		return fmt.Errorf("email con ID '%s' no encontrado para actualizar", id)
	}

	r.emails[id] = email

	r.logger.Debug("Email actualizado en repositorio", map[string]interface{}{
		"email_id": email.ID.String(),
		"status":   email.Status.String(),
	})

	return nil
}

// GetStats obtiene estadísticas del repositorio (método adicional útil)
func (r *InMemoryEmailRepository) GetStats(ctx context.Context) map[string]int {
	r.mutex.RLock()
	defer r.mutex.RUnlock()

	stats := make(map[string]int)
	stats["total"] = len(r.emails)

	// Contar por estado
	for _, email := range r.emails {
		statusKey := email.Status.String()
		stats[statusKey]++
	}

	return stats
}
