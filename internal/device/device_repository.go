package device

import (
	"context"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RepositoryImpl struct {
	db *pgxpool.Pool
}

func (r RepositoryImpl) FetchByUID(ctx context.Context, device *Device, uid string) error {
	row := r.db.QueryRow(ctx, "SELECT uid, secret, created_at, last_seen_at FROM devices WHERE uid=$1", uid)
	if err := row.Scan(&device.uid, &device.secret, &device.createdAt, &device.lastSeen); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("device not found: %w", err)
		}
		return err
	}
	return nil
}

func (r RepositoryImpl) Create(ctx context.Context, device *Device) error {
	_, err := r.db.Exec(ctx, "INSERT INTO devices(uid, secret, created_at, last_seen_at) VALUES ($1, $2, $3, $4)", device.uid, device.secret, device.createdAt, device.lastSeen)
	return err
}

func (r RepositoryImpl) Save(ctx context.Context, device *Device) error {
	_, err := r.db.Exec(ctx, "UPDATE devices SET last_seen_at=$1 WHERE  uid=$2", device.lastSeen, device.uid)
	return err
}

func NewRepositoryImpl(db *pgxpool.Pool) Repository {
	return &RepositoryImpl{db: db}
}
