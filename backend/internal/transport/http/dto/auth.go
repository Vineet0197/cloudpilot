package dto

import (
	"time"

	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
)

type RegisterUserRequest struct {
	Name       string   `json:"name"`
	Email      string   `json:"email"`
	Password   string   `json:"password"`
	ServiceIDs []string `json:"service_ids"`
}

func (r RegisterUserRequest) ToCommand() inbound.RegisterUserCommand {
	return inbound.RegisterUserCommand{
		Name:       r.Name,
		Email:      r.Email,
		Password:   r.Password,
		ServiceIDs: r.ServiceIDs,
	}
}

type LoginRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (r LoginRequest) ToCommand() inbound.LoginCommand {
	return inbound.LoginCommand{
		Email:    r.Email,
		Password: r.Password,
	}
}

type AuthResponse struct {
	ID         userdomain.ID   `json:"id"`
	Name       string          `json:"name"`
	Email      string          `json:"email"`
	Role       userdomain.Role `json:"role"`
	APIKey     string          `json:"api_key"`
	ServiceIDs []string        `json:"service_ids"`
	CreatedAt  time.Time       `json:"created_at"`
}

func NewAuthResponse(user *inbound.AuthenticatedUser) AuthResponse {
	return AuthResponse{
		ID:         user.ID,
		Name:       user.Name,
		Email:      user.Email,
		Role:       user.Role,
		APIKey:     user.APIKey,
		ServiceIDs: user.ServiceIDs,
		CreatedAt:  user.CreatedAt,
	}
}
