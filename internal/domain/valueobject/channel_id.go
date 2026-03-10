package valueobject

import "github.com/google/uuid"

type ChannelID string

func NewChannelID() ChannelID {
	return ChannelID(uuid.NewString())
}

func ParseChannelID(id string) (ChannelID, error) {
	parsedUUID, err := uuid.Parse(id)
	if err != nil {
		return "", err
	}

	return ChannelID(parsedUUID.String()), nil
}

func (id ChannelID) String() string {
	return string(id)
}
