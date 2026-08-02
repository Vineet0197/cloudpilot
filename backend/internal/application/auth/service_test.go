package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/Vineet0197/cloudpilot/internal/adapters/persistence/memory"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
)

func TestRegisterAndLogin(t *testing.T) {
	store := memory.NewStore()
	service, err := NewService(Dependencies{Repository: store.Users(), IDs: ids.UUIDGenerator{}})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	registered, err := service.Register(context.Background(), inbound.RegisterUserCommand{
		Name:       "Operator One",
		Email:      "operator@example.com",
		Password:   "password123",
		ServiceIDs: []string{"shopstack"},
	})
	if err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if registered.APIKey == "" || len(registered.ServiceIDs) != 1 {
		t.Fatalf("registered user missing api key or service ids: %#v", registered)
	}

	loggedIn, err := service.Login(context.Background(), inbound.LoginCommand{
		Email:    "operator@example.com",
		Password: "password123",
	})
	if err != nil {
		t.Fatalf("Login returned error: %v", err)
	}
	if loggedIn.APIKey != registered.APIKey {
		t.Fatalf("Login APIKey = %q, want %q", loggedIn.APIKey, registered.APIKey)
	}
}

func TestRegisterRejectsDuplicateEmail(t *testing.T) {
	store := memory.NewStore()
	service, err := NewService(Dependencies{Repository: store.Users(), IDs: ids.UUIDGenerator{}})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}

	cmd := inbound.RegisterUserCommand{Name: "Operator One", Email: "operator@example.com", Password: "password123"}
	if _, err := service.Register(context.Background(), cmd); err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if _, err := service.Register(context.Background(), cmd); !errors.Is(err, ErrUserAlreadyExists) {
		t.Fatalf("Register duplicate err = %v, want ErrUserAlreadyExists", err)
	}
}

func TestLoginRejectsInvalidPassword(t *testing.T) {
	store := memory.NewStore()
	service, err := NewService(Dependencies{Repository: store.Users(), IDs: ids.UUIDGenerator{}})
	if err != nil {
		t.Fatalf("NewService returned error: %v", err)
	}
	if _, err := service.Register(context.Background(), inbound.RegisterUserCommand{Name: "Operator One", Email: "operator@example.com", Password: "password123"}); err != nil {
		t.Fatalf("Register returned error: %v", err)
	}
	if _, err := service.Login(context.Background(), inbound.LoginCommand{Email: "operator@example.com", Password: "wrongpass"}); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("Login err = %v, want ErrInvalidCredentials", err)
	}
}
