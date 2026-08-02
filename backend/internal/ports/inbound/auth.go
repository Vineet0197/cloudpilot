package inbound

import (
	"context"
	"time"

	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
)

type AuthUseCase interface {
	Register(ctx context.Context, cmd RegisterUserCommand) (*AuthenticatedUser, error)
	Login(ctx context.Context, cmd LoginCommand) (*AuthenticatedUser, error)
	AuthenticateAPIKey(ctx context.Context, apiKey string) (*Principal, error)
}

type RegisterUserCommand struct {
	Name       string
	Email      string
	Password   string
	ServiceIDs []string
}

type LoginCommand struct {
	Email    string
	Password string
}

type AuthenticatedUser struct {
	ID         userdomain.ID
	Name       string
	Email      string
	Role       userdomain.Role
	APIKey     string
	ServiceIDs []string
	CreatedAt  time.Time
}

type Principal struct {
	ID         userdomain.ID
	Name       string
	Email      string
	Role       userdomain.Role
	ServiceIDs []string
}
