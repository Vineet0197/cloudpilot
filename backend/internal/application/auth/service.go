package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"

	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
	"github.com/Vineet0197/cloudpilot/internal/ports/inbound"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
	"github.com/Vineet0197/cloudpilot/internal/shared/ids"
	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

var (
	ErrInvalidCommand     = errors.New("invalid auth command")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUserAlreadyExists  = errors.New("user already exists")
)

type Service struct {
	repository outbound.UserRepository
	ids        ids.Generator
}

type Dependencies struct {
	Repository outbound.UserRepository
	IDs        ids.Generator
}

func NewService(deps Dependencies) (*Service, error) {
	if deps.Repository == nil {
		return nil, fmt.Errorf("%w: user repository is required", ErrInvalidCommand)
	}
	if deps.IDs == nil {
		return nil, fmt.Errorf("%w: id generator is required", ErrInvalidCommand)
	}
	return &Service{repository: deps.Repository, ids: deps.IDs}, nil
}

func (s *Service) Register(ctx context.Context, cmd inbound.RegisterUserCommand) (*inbound.AuthenticatedUser, error) {
	name := validation.CleanString(cmd.Name)
	email := strings.ToLower(validation.CleanString(cmd.Email))
	password := validation.CleanString(cmd.Password)
	serviceIDs := validation.UniqueStrings(cmd.ServiceIDs)
	if name == "" {
		return nil, fmt.Errorf("%w: name is required", ErrInvalidCommand)
	}
	if !validEmail(email) {
		return nil, fmt.Errorf("%w: valid email is required", ErrInvalidCommand)
	}
	if len(password) < 8 {
		return nil, fmt.Errorf("%w: password must be at least 8 characters", ErrInvalidCommand)
	}
	if _, err := s.repository.FindByEmail(ctx, email); err == nil {
		return nil, ErrUserAlreadyExists
	} else if !errors.Is(err, sharederrors.ErrNotFound) {
		return nil, err
	}

	apiKey, err := secureToken("cp")
	if err != nil {
		return nil, err
	}
	hash, err := hashPassword(password)
	if err != nil {
		return nil, err
	}
	item, err := userdomain.New(userdomain.NewParams{
		ID:           userdomain.ID(s.ids.NewID("usr")),
		Name:         name,
		Email:        email,
		Role:         userdomain.RoleOperator,
		PasswordHash: hash,
		APIKey:       apiKey,
		ServiceIDs:   serviceIDs,
		CreatedAt:    time.Now().UTC(),
	})
	if err != nil {
		return nil, err
	}
	if err := s.repository.Save(ctx, item); err != nil {
		return nil, err
	}
	return authenticated(item), nil
}

func (s *Service) Login(ctx context.Context, cmd inbound.LoginCommand) (*inbound.AuthenticatedUser, error) {
	email := strings.ToLower(validation.CleanString(cmd.Email))
	password := validation.CleanString(cmd.Password)
	if !validEmail(email) || password == "" {
		return nil, ErrInvalidCredentials
	}
	item, err := s.repository.FindByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sharederrors.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	if !verifyPassword(password, item.PasswordHash()) {
		return nil, ErrInvalidCredentials
	}
	return authenticated(item), nil
}

func (s *Service) AuthenticateAPIKey(ctx context.Context, apiKey string) (*inbound.Principal, error) {
	apiKey = validation.CleanString(apiKey)
	if apiKey == "" {
		return nil, ErrInvalidCredentials
	}
	item, err := s.repository.FindByAPIKey(ctx, apiKey)
	if err != nil {
		if errors.Is(err, sharederrors.ErrNotFound) {
			return nil, ErrInvalidCredentials
		}
		return nil, err
	}
	return &inbound.Principal{
		ID:         item.ID(),
		Name:       item.Name(),
		Email:      item.Email(),
		Role:       item.Role(),
		ServiceIDs: item.ServiceIDs(),
	}, nil
}

func authenticated(item *userdomain.User) *inbound.AuthenticatedUser {
	return &inbound.AuthenticatedUser{
		ID:         item.ID(),
		Name:       item.Name(),
		Email:      item.Email(),
		Role:       item.Role(),
		APIKey:     item.APIKey(),
		ServiceIDs: item.ServiceIDs(),
		CreatedAt:  item.CreatedAt(),
	}
}

func validEmail(value string) bool {
	return strings.Contains(value, "@") && strings.Contains(value, ".")
}

func hashPassword(password string) (string, error) {
	salt, err := secureRandom(16)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256([]byte(base64.RawURLEncoding.EncodeToString(salt) + ":" + password))
	return base64.RawURLEncoding.EncodeToString(salt) + ":" + base64.RawURLEncoding.EncodeToString(sum[:]), nil
}

func verifyPassword(password string, encoded string) bool {
	parts := strings.Split(encoded, ":")
	if len(parts) != 2 {
		return false
	}
	salt := parts[0]
	sum := sha256.Sum256([]byte(salt + ":" + password))
	want := base64.RawURLEncoding.EncodeToString(sum[:])
	return subtle.ConstantTimeCompare([]byte(want), []byte(parts[1])) == 1
}

func secureToken(prefix string) (string, error) {
	bytes, err := secureRandom(32)
	if err != nil {
		return "", err
	}
	return prefix + "_" + base64.RawURLEncoding.EncodeToString(bytes), nil
}

func secureRandom(size int) ([]byte, error) {
	bytes := make([]byte, size)
	if _, err := rand.Read(bytes); err != nil {
		return nil, err
	}
	return bytes, nil
}
