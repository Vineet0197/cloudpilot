/***************************************************************
 * Copyright (c) 2026 Vineet Aggarwal
 * All rights reserved.
 * Unauthorized redistribution prohibited.
 **************************************************************/
package postgres

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"

	incidentdomain "github.com/Vineet0197/cloudpilot/internal/domain/incident"
	investigationdomain "github.com/Vineet0197/cloudpilot/internal/domain/investigation"
	workflowdomain "github.com/Vineet0197/cloudpilot/internal/domain/workflow"
	sharederrors "github.com/Vineet0197/cloudpilot/internal/shared/errors"
)

var ErrNotFound = sharederrors.ErrNotFound

type Store struct {
	db          *sql.DB
	mu          sync.RWMutex
	subscribers map[workflowdomain.RunID]map[chan workflowdomain.ProgressEvent]struct{}
}

type Options struct {
	URL             string
	Host            string
	Port            int
	User            string
	Password        string
	Name            string
	SSLMode         string
	MaxOpenConns    int
	MaxIdleConns    int
	ConnMaxLifetime time.Duration
}

func NewStore(ctx context.Context, options Options) (*Store, error) {
	dsn := strings.TrimSpace(options.URL)
	if dsn == "" {
		if strings.TrimSpace(options.Host) == "" || strings.TrimSpace(options.User) == "" || strings.TrimSpace(options.Name) == "" {
			return nil, fmt.Errorf("postgres url or host/user/name config is required")
		}
		if options.Port <= 0 {
			options.Port = 5432
		}
		if strings.TrimSpace(options.SSLMode) == "" {
			options.SSLMode = "disable"
		}
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
			options.Host, options.Port, options.User, options.Password, options.Name, options.SSLMode)
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	if options.MaxOpenConns <= 0 {
		options.MaxOpenConns = 10
	}
	if options.MaxIdleConns <= 0 {
		options.MaxIdleConns = 5
	}
	if options.ConnMaxLifetime <= 0 {
		options.ConnMaxLifetime = 30 * time.Minute
	}
	db.SetMaxOpenConns(options.MaxOpenConns)
	db.SetMaxIdleConns(options.MaxIdleConns)
	db.SetConnMaxLifetime(options.ConnMaxLifetime)
	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, err
	}
	store := &Store{
		db:          db,
		subscribers: map[workflowdomain.RunID]map[chan workflowdomain.ProgressEvent]struct{}{},
	}
	if err := store.Migrate(ctx); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) Migrate(ctx context.Context) error {
	_, err := s.db.ExecContext(ctx, schema)
	return err
}

func (s *Store) Incidents() *IncidentRepository {
	return &IncidentRepository{store: s}
}

func (s *Store) Investigations() *InvestigationRepository {
	return &InvestigationRepository{store: s}
}

func (s *Store) Remediations() *RemediationRepository {
	return &RemediationRepository{store: s}
}

func (s *Store) Users() *UserRepository {
	return &UserRepository{store: s}
}

func (s *Store) WorkflowRuns() *WorkflowRunRepository {
	return &WorkflowRunRepository{store: s}
}

func (s *Store) ProgressEvents() *ProgressEventRepository {
	return &ProgressEventRepository{store: s}
}

func mapNotFound(err error) error {
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	return err
}

func appendLimitOffset(args []any, limit int, offset int) (string, []any) {
	var suffix strings.Builder
	if limit > 0 {
		args = append(args, limit)
		suffix.WriteString(fmt.Sprintf(" LIMIT $%d", len(args)))
	}
	if offset > 0 {
		args = append(args, offset)
		suffix.WriteString(fmt.Sprintf(" OFFSET $%d", len(args)))
	}
	return suffix.String(), args
}

func incidentID(value incidentdomain.ID) string {
	return string(value)
}

func investigationID(value investigationdomain.ID) string {
	return string(value)
}
