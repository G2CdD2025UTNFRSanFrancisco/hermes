package device

import (
	"context"
	"errors"
	"estacionamiento-backend/internal/domain/device"
	"estacionamiento-backend/internal/log"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"time"
)

type RepositoryImpl struct {
	db *pgxpool.Pool
}

func (r RepositoryImpl) FetchByUID(ctx context.Context, device domain.Client, uid string) error {
	dbRow := r.db.QueryRow(ctx, "SELECT col, row, secret, created_at, last_seen_at FROM devices WHERE uid=$1", uid)
	device.SetUID(uid)
	var lastSeenAt, createdAt time.Time
	var secret string
	var col, row int
	if err := dbRow.Scan(&col, &row, &secret, &createdAt, &lastSeenAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("device not found: %w", err)
		}
		return err
	}
	device.SetLastSeen(lastSeenAt)
	device.SetCreatedAt(createdAt)
	device.SetSecret(secret)
	device.SetCol(col)
	device.SetRow(row)
	log.Logger.Info(device.String())
	return nil
}

func (r RepositoryImpl) Create(ctx context.Context, device domain.Client) error {
	_, err := r.db.Exec(ctx, "INSERT INTO devices(uid, created_at, last_seen_at) VALUES ($1, $2, $3)", device.UID(), device.CreatedAt(), device.LastSeen())
	return err
}

func (r RepositoryImpl) Save(ctx context.Context, device domain.Client) error {
	_, err := r.db.Exec(ctx, "UPDATE devices SET last_seen_at=$1 WHERE  uid=$2", device.LastSeen(), device.UID())
	return err
}

func NewRepositoryImpl(db *pgxpool.Pool) domain.DeviceRepository {
	return &RepositoryImpl{db: db}
}
