package memory

import (
	"context"
	"strings"

	userdomain "github.com/Vineet0197/cloudpilot/internal/domain/user"
	"github.com/Vineet0197/cloudpilot/internal/ports/outbound"
)

type UserRepository struct {
	store *Store
}

var _ outbound.UserRepository = (*UserRepository)(nil)

func (r *UserRepository) Save(_ context.Context, item *userdomain.User) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	r.store.users[item.ID()] = item.Snapshot()
	return nil
}

func (r *UserRepository) FindByEmail(_ context.Context, email string) (*userdomain.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	email = strings.ToLower(strings.TrimSpace(email))
	for _, snapshot := range r.store.users {
		if snapshot.Email == email {
			return userdomain.Rehydrate(snapshot)
		}
	}
	return nil, ErrNotFound
}

func (r *UserRepository) FindByAPIKey(_ context.Context, apiKey string) (*userdomain.User, error) {
	r.store.mu.RLock()
	defer r.store.mu.RUnlock()
	apiKey = strings.TrimSpace(apiKey)
	for _, snapshot := range r.store.users {
		if snapshot.APIKey == apiKey {
			return userdomain.Rehydrate(snapshot)
		}
	}
	return nil, ErrNotFound
}

func (r *UserRepository) AddServiceID(_ context.Context, userID userdomain.ID, serviceID string) error {
	r.store.mu.Lock()
	defer r.store.mu.Unlock()
	snapshot, ok := r.store.users[userID]
	if !ok {
		return ErrNotFound
	}
	for _, existing := range snapshot.ServiceIDs {
		if existing == serviceID {
			return nil
		}
	}
	snapshot.ServiceIDs = append(snapshot.ServiceIDs, serviceID)
	r.store.users[userID] = snapshot
	return nil
}
