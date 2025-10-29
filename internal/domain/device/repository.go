package domain

import "context"

type DeviceRepository interface {
	FetchByUID(context.Context, Device, string) error
	Create(context.Context, Device) error
	Save(context.Context, Device) error
}

type DeviceStatusHistoryRepository interface {
	Save(context.Context, DeviceStatusHistory) error
	FetchByDevice(context.Context, string, int, int) ([]DeviceStatusHistory, error)
	FetchLastByDevice(context.Context, DeviceStatusHistory, string) error
}
