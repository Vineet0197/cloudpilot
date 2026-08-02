package outbound

import (
	"context"

	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
)

type UserRepository interface {
	Save(ctx context.Context, user *userdomain.User) error
	FindByEmail(ctx context.Context, email string) (*userdomain.User, error)
	FindByAPIKey(ctx context.Context, apiKey string) (*userdomain.User, error)
	AddServiceID(ctx context.Context, userID userdomain.ID, serviceID string) error
}
