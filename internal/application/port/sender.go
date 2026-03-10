package port

import "context"

type Sender interface {
	Send(ctx context.Context, address string, payload map[string]interface{}) error
}
