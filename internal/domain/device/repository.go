package domain

import "context"

type DeviceDTO struct {
	ID     string `json:"id"`
	Spot   string `json:"spot_id"`
	Status string `json:"status"`
}

type DeviceRepository interface {
	FetchByUID(context.Context, Device, string) error
	Save(context.Context, Device) error
	FetchAll(context.Context) ([]DeviceDTO, error)
}
