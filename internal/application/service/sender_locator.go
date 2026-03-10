package service

import (
	"errors"
	"notification-service/internal/application/port"
)

type SenderLocator struct {
	senders map[string]port.Sender
}

func (l *SenderLocator) Get(channel string) (port.Sender, error) {
	sender, ok := l.senders[channel]
	if !ok {
		return nil, errors.New("sender not found")
	}

	return sender, nil
}
