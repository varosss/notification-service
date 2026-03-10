package port

import (
	"context"
	"notification-service/internal/domain/entity"
	"notification-service/internal/domain/valueobject"
)

type UserChannelRepo interface {
	GetUserChannels(ctx context.Context, userID valueobject.UserID) ([]*entity.UserChannel, error)
	GetUserChannel(ctx context.Context, userID valueobject.UserID, channelType valueobject.ChannelType) (*entity.UserChannel, error)
	Create(ctx context.Context, uc *entity.UserChannel) error
	UpdateAddress(ctx context.Context, userID int, channelType valueobject.ChannelType, address string) error
}
