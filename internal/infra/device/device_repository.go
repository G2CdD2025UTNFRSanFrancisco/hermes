package infra

import (
	"context"
	"errors"
	"estacionamiento-backend/internal/domain/device"
	"estacionamiento-backend/internal/log"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type DeviceRepositoryImpl struct {
	db *pgxpool.Pool
}

func (r DeviceRepositoryImpl) FetchAll(ctx context.Context) (devices []domain.DeviceDTO, err error) {
	dbRows, err := r.db.Query(ctx, "SELECT id, spot_id FROM devices")
	if err != nil {
		return nil, err
	}
	defer dbRows.Close()
	for dbRows.Next() {
		log.Logger.Info("1 device")
		device := domain.DeviceDTO{}
		if err := dbRows.Scan(&device.ID, &device.Spot); err != nil {
			return nil, err
		}
		devices = append(devices, device)
	}

	return devices, nil
}

func (r DeviceRepositoryImpl) FetchByUID(ctx context.Context, device domain.Device, uid string) error {
	dbRow := r.db.QueryRow(ctx, "SELECT spot_id, secret_hash, created_at, last_seen_at FROM devices WHERE id=$1", uid)
	device.SetUID(uid)
	var lastSeenAt, createdAt time.Time
	var spot, secret string
	if err := dbRow.Scan(&spot, &secret, &createdAt, &lastSeenAt); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return fmt.Errorf("device not found: %w", err)
		}
		return err
	}
	device.SetLastSeen(lastSeenAt)
	device.SetCreatedAt(createdAt)
	device.SetSecret(secret)
	device.SetSpot(spot)
	log.Logger.Info(device.String())
	return nil
}

func (r DeviceRepositoryImpl) Save(ctx context.Context, device domain.Device) error {
	_, err := r.db.Exec(ctx, "UPDATE devices SET last_seen_at=$1 WHERE  id=$2", device.LastSeen(), device.UID())
	return err
}

func NewDeviceRepositoryImpl(db *pgxpool.Pool) domain.DeviceRepository {
	return &DeviceRepositoryImpl{db: db}
}
