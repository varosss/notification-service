package usecase

import (
	"context"
	"notification-service/internal/domain/port"
	"notification-service/internal/domain/valueobject"
	"time"
)

type GetNotificationCommand struct {
	NotificationID valueobject.NotificationID
}

type GetNotificationResult struct {
	NotificationID valueobject.NotificationID
	UserID         valueobject.UserID
	Channel        valueobject.ChannelType
	Status         valueobject.Status
	CreatedAt      time.Time
	SentAt         *time.Time
}

type GetNotificationUseCase struct {
	notifications port.NotificationRepo
}

func (uc *GetNotificationUseCase) Execute(ctx context.Context, cmd GetNotificationCommand) (*GetNotificationResult, error) {
	notification, err := uc.notifications.GetByID(ctx, cmd.NotificationID)
	if err != nil {
		return nil, err
	}

	return &GetNotificationResult{
		NotificationID: notification.ID(),
		UserID:         notification.UserID(),
		Channel:        notification.Channel(),
		Status:         notification.Status(),
		CreatedAt:      notification.CreatedAt(),
		SentAt:         notification.SentAt(),
	}, nil
}
