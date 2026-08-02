package postgres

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

func (r *UserRepository) Save(ctx context.Context, item *userdomain.User) error {
	snapshot := item.Snapshot()
	data, err := marshalJSON(snapshot)
	if err != nil {
		return err
	}
	_, err = r.store.db.ExecContext(ctx, `
INSERT INTO cloudpilot_users (id, email, api_key, snapshot, created_at)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE SET
  email = EXCLUDED.email,
  api_key = EXCLUDED.api_key,
  snapshot = EXCLUDED.snapshot`,
		snapshot.ID, snapshot.Email, snapshot.APIKey, data, snapshot.CreatedAt)
	return err
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*userdomain.User, error) {
	return r.findOne(ctx, `SELECT snapshot FROM cloudpilot_users WHERE email = $1`, strings.ToLower(strings.TrimSpace(email)))
}

func (r *UserRepository) FindByAPIKey(ctx context.Context, apiKey string) (*userdomain.User, error) {
	return r.findOne(ctx, `SELECT snapshot FROM cloudpilot_users WHERE api_key = $1`, strings.TrimSpace(apiKey))
}

func (r *UserRepository) AddServiceID(ctx context.Context, userID userdomain.ID, serviceID string) error {
	user, err := r.findOne(ctx, `SELECT snapshot FROM cloudpilot_users WHERE id = $1`, userID)
	if err != nil {
		return err
	}
	snapshot := user.Snapshot()
	for _, existing := range snapshot.ServiceIDs {
		if existing == serviceID {
			return nil
		}
	}
	snapshot.ServiceIDs = append(snapshot.ServiceIDs, serviceID)
	updated, err := userdomain.Rehydrate(snapshot)
	if err != nil {
		return err
	}
	return r.Save(ctx, updated)
}

func (r *UserRepository) findOne(ctx context.Context, query string, args ...any) (*userdomain.User, error) {
	var data []byte
	err := r.store.db.QueryRowContext(ctx, query, args...).Scan(&data)
	if err != nil {
		return nil, mapNotFound(err)
	}
	var snapshot userdomain.Snapshot
	if err := unmarshalJSON(data, &snapshot); err != nil {
		return nil, err
	}
	return userdomain.Rehydrate(snapshot)
}
