package valueobject

type ChannelType string

const (
	ChannelTypeEmail    ChannelType = "email"
	ChannelTypePhone    ChannelType = "phone"
	ChannelTypeWebhook  ChannelType = "webhook"
	ChannelTypeTelegram ChannelType = "telegram"
)

func (t ChannelType) String() string {
	return string(t)
}
