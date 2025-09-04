package port

import (
	"context"
	"send_email/internal/domain"
)

// QueueConsumer es un OUTPUT PORT - consumo de mensajes de cola
type QueueConsumer interface {
	StartConsuming(ctx context.Context, handler func(ctx context.Context, message []byte) error) error
	Stop() error
}

// QueueProducer es un OUTPUT PORT - envío de mensajes a cola
type QueueProducer interface {
	PublishEmail(ctx context.Context, email *domain.Email) error
	PublishRetryEmail(ctx context.Context, emailID string, delay int) error
}
