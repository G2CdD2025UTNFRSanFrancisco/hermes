package domain

import "context"

type DeviceRepository interface {
	FetchByUID(context.Context, Client, string) error
	Create(context.Context, Client) error
	Save(context.Context, Client) error
}
