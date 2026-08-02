package user

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/Vineet0197/cloudpilot/internal/shared/validation"
)

var ErrInvalidUser = errors.New("invalid user")

type ID string
type Role string

const (
	RoleOperator Role = "operator"
	RoleAdmin    Role = "admin"
)

type User struct {
	id           ID
	name         string
	email        string
	role         Role
	passwordHash string
	apiKey       string
	serviceIDs   []string
	createdAt    time.Time
}

type NewParams struct {
	ID           ID
	Name         string
	Email        string
	Role         Role
	PasswordHash string
	APIKey       string
	ServiceIDs   []string
	CreatedAt    time.Time
}

type Snapshot struct {
	ID           ID
	Name         string
	Email        string
	Role         Role
	PasswordHash string
	APIKey       string
	ServiceIDs   []string
	CreatedAt    time.Time
}

func New(params NewParams) (*User, error) {
	role := params.Role
	if role == "" {
		role = RoleOperator
	}
	createdAt := params.CreatedAt
	if createdAt.IsZero() {
		createdAt = time.Now().UTC()
	}
	item := &User{
		id:           ID(validation.CleanString(string(params.ID))),
		name:         validation.CleanString(params.Name),
		email:        strings.ToLower(validation.CleanString(params.Email)),
		role:         role,
		passwordHash: validation.CleanString(params.PasswordHash),
		apiKey:       validation.CleanString(params.APIKey),
		serviceIDs:   validation.UniqueStrings(params.ServiceIDs),
		createdAt:    createdAt,
	}
	if err := item.Validate(); err != nil {
		return nil, err
	}
	return item, nil
}

func Rehydrate(snapshot Snapshot) (*User, error) {
	return New(NewParams(snapshot))
}

func (u *User) Validate() error {
	if validation.IsBlank(string(u.id)) {
		return fmt.Errorf("%w: id is required", ErrInvalidUser)
	}
	if u.name == "" {
		return fmt.Errorf("%w: name is required", ErrInvalidUser)
	}
	if u.email == "" || !strings.Contains(u.email, "@") {
		return fmt.Errorf("%w: valid email is required", ErrInvalidUser)
	}
	if !u.role.IsValid() {
		return fmt.Errorf("%w: role %q", ErrInvalidUser, u.role)
	}
	if u.passwordHash == "" {
		return fmt.Errorf("%w: password hash is required", ErrInvalidUser)
	}
	if u.apiKey == "" {
		return fmt.Errorf("%w: api key is required", ErrInvalidUser)
	}
	return nil
}

func (r Role) IsValid() bool {
	switch r {
	case RoleOperator, RoleAdmin:
		return true
	default:
		return false
	}
}

func (u *User) Snapshot() Snapshot {
	return Snapshot{
		ID:           u.id,
		Name:         u.name,
		Email:        u.email,
		Role:         u.role,
		PasswordHash: u.passwordHash,
		APIKey:       u.apiKey,
		ServiceIDs:   append([]string(nil), u.serviceIDs...),
		CreatedAt:    u.createdAt,
	}
}

func (u *User) ID() ID               { return u.id }
func (u *User) Name() string         { return u.name }
func (u *User) Email() string        { return u.email }
func (u *User) Role() Role           { return u.role }
func (u *User) PasswordHash() string { return u.passwordHash }
func (u *User) APIKey() string       { return u.apiKey }
func (u *User) ServiceIDs() []string { return append([]string(nil), u.serviceIDs...) }
func (u *User) CreatedAt() time.Time { return u.createdAt }
