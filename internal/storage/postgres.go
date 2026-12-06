package storage

import (
	"context"
	"errors"

	"rtk-hack-in-home/internal/domain"
	"rtk-hack-in-home/internal/httpapi"
	"rtk-hack-in-home/internal/session"
)

// ErrNotConnected means the Postgres adapter is prepared but not dialed.
var ErrNotConnected = errors.New("хранилище не подключено")

// PostgresStore is the same application port as the memory session.
// It records a DSN and does not open a database connection.
type PostgresStore struct {
	dsn string
}

// NewPostgres keeps the connection string for a future driver.
// It does not call sql.Open and does not touch the network.
func NewPostgres(dsn string) *PostgresStore {
	return &PostgresStore{dsn: dsn}
}

var _ httpapi.Service = (*PostgresStore)(nil)

func (s *PostgresStore) Import(ctx context.Context, _ []byte) (domain.State, error) {
	return domain.State{}, s.disconnected(ctx)
}

func (s *PostgresStore) State(ctx context.Context) (domain.State, bool, error) {
	return domain.State{}, false, s.disconnected(ctx)
}

func (s *PostgresStore) Cancel(ctx context.Context, _ string) (domain.State, error) {
	return domain.State{}, s.disconnected(ctx)
}

func (s *PostgresStore) Export(ctx context.Context) (domain.State, error) {
	return domain.State{}, s.disconnected(ctx)
}

func (s *PostgresStore) Clear(ctx context.Context) error {
	return s.disconnected(ctx)
}

func (s *PostgresStore) History(ctx context.Context) ([]session.Operation, error) {
	return nil, s.disconnected(ctx)
}

func (s *PostgresStore) disconnected(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return ErrNotConnected
}
