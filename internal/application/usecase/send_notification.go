package usecase

import (
	"context"
	aport "notification-service/internal/application/port"
	"notification-service/internal/application/service"
	"notification-service/internal/domain/port"
	"notification-service/internal/domain/valueobject"
	"time"
)

type SendNotificationCommand struct {
	NotificationID valueobject.NotificationID
}

type SendNotificationUseCase struct {
	notifications port.NotificationRepo
	userChannels  port.UserChannelRepo
	senders       service.SenderLocator
	templates     aport.TemplateRepo
}

func (uc *SendNotificationUseCase) Execute(ctx context.Context, cmd SendNotificationCommand) error {
	n, err := uc.notifications.GetByID(ctx, cmd.NotificationID)
	if err != nil {
		return err
	}

	c, err := uc.userChannels.GetUserChannel(ctx, n.UserID(), n.Channel())
	if err != nil {
		return err
	}

	body, err := uc.templates.Render(n.Channel().String(), n.Template(), n.Payload())
	if err != nil {
		return err
	}

	sender, err := uc.senders.Get(n.Channel().String())
	if err != nil {
		return err
	}

	err = sender.Send(ctx, c.Address(), map[string]interface{}{"body": body})
	if err != nil {
		return uc.notifications.UpdateStatus(ctx, n.ID(), valueobject.StatusFailed, nil)
	}

	sentAt := time.Now()

	return uc.notifications.UpdateStatus(ctx, n.ID(), valueobject.StatusSent, &sentAt)
}
