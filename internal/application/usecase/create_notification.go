package usecase

import (
	"context"
	"notification-service/internal/domain/entity"
	"notification-service/internal/domain/port"
	"notification-service/internal/domain/valueobject"
	"time"
)

type CreateNotificationCommand struct {
	UserID   valueobject.UserID
	Channel  valueobject.ChannelType
	Template string
	Payload  map[string]interface{}
}

type CreateNotificationResult struct {
	NotificationID valueobject.NotificationID
	Channel        valueobject.ChannelType
	Status         valueobject.Status
	Template       string
	CreatedAt      time.Time
}

type CreateNotificationUseCase struct {
	notifications port.NotificationRepo
	userChannels  port.UserChannelRepo
}

func NewCreateNotificationUseCase(
	notifications port.NotificationRepo,
	userChannels port.UserChannelRepo,
) *CreateNotificationUseCase {
	return &CreateNotificationUseCase{
		notifications: notifications,
		userChannels:  userChannels,
	}
}

func (uc *CreateNotificationUseCase) Execute(
	ctx context.Context,
	cmd CreateNotificationCommand,
) (*CreateNotificationResult, error) {
	notification := entity.NewNotification(
		cmd.UserID,
		cmd.Channel,
		cmd.Payload,
		cmd.Template,
	)

	if err := uc.notifications.Save(ctx, notification); err != nil {
		return nil, err
	}

	return &CreateNotificationResult{
		NotificationID: notification.ID(),
		Status:         notification.Status(),
		CreatedAt:      notification.CreatedAt(),
	}, nil
}
