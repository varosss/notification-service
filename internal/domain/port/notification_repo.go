package port

import (
	"context"
	"notification-service/internal/domain/entity"
	"notification-service/internal/domain/valueobject"
	"time"
)

type NotificationRepo interface {
	Save(ctx context.Context, n *entity.Notification) error
	UpdateStatus(ctx context.Context, id valueobject.NotificationID, status valueobject.Status, sentAt *time.Time) error
	GetPending(ctx context.Context, limit int) ([]*entity.Notification, error)
	GetByID(ctx context.Context, id valueobject.NotificationID) (*entity.Notification, error)
}
