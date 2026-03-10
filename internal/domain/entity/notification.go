package entity

import (
	"notification-service/internal/domain/valueobject"
	"time"
)

type Notification struct {
	id        valueobject.NotificationID
	userID    valueobject.UserID
	status    valueobject.Status
	channel   valueobject.ChannelType
	template  string
	payload   map[string]interface{}
	createdAt time.Time
	sentAt    *time.Time
}

func NewNotification(
	userID valueobject.UserID,
	channel valueobject.ChannelType,
	payload map[string]interface{},
	template string,
) *Notification {
	return &Notification{
		id:        valueobject.NewNotificationID(),
		userID:    userID,
		channel:   channel,
		status:    valueobject.StatusPending,
		template:  template,
		payload:   payload,
		createdAt: time.Now(),
	}
}

func (n *Notification) ID() valueobject.NotificationID {
	return n.id
}

func (n *Notification) UserID() valueobject.UserID {
	return n.userID
}

func (n *Notification) Channel() valueobject.ChannelType {
	return n.channel
}

func (n *Notification) Status() valueobject.Status {
	return n.status
}

func (n *Notification) Payload() map[string]interface{} {
	return n.payload
}

func (n *Notification) Template() string {
	return n.template
}

func (n *Notification) CreatedAt() time.Time {
	return n.createdAt
}

func (n *Notification) SentAt() *time.Time {
	return n.sentAt
}
