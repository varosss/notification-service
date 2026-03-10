package entity

import "notification-service/internal/domain/valueobject"

type UserChannel struct {
	id          valueobject.ChannelID
	userID      valueobject.UserID
	channelType valueobject.ChannelType
	address     string
}

func NewUserChannel(
	userID valueobject.UserID,
	channelType valueobject.ChannelType,
	address string,
) *UserChannel {
	return &UserChannel{
		id:          valueobject.NewChannelID(),
		userID:      userID,
		channelType: channelType,
		address:     address,
	}
}

func (c *UserChannel) ID() valueobject.ChannelID {
	return c.id
}

func (c *UserChannel) UserID() valueobject.UserID {
	return c.userID
}

func (c *UserChannel) Type() valueobject.ChannelType {
	return c.channelType
}

func (c *UserChannel) Address() string {
	return c.address
}
