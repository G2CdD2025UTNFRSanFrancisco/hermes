package events

import (
	"context"
	"encoding/json"
)

type Event interface {
	Type() string
}

type Envelope struct {
	Type    string          `json:"type"`
	Topic   string          `json:"topic"`
	TS      int64           `json:"ts"`
	Payload json.RawMessage `json:"payload"`
}

type EventBus interface {
	Publish(ctx context.Context, topic string, ev Event) error
	Subscribe(ctx context.Context, topicPattern string) (<-chan Envelope, func())
}

type DeviceStatusChanged struct {
	ID     string `json:"id"`
	Spot   string `json:"spot_id"`
	Status int    `json:"status"`
}

func (DeviceStatusChanged) Type() string { return "device.status.changed" }

type SpotStatusUpdated struct {
	SpotID string `json:"spot_id"`
	Status string `json:"status"`
}

func (SpotStatusUpdated) Type() string { return "spot.status.updated" }
