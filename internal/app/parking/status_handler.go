package app

import (
	"context"
	domain "estacionamiento-backend/internal/domain/device"
	"estacionamiento-backend/internal/domain/events"
	"maps"
	"slices"
)

type Status struct {
	ID     string        `json:"id"`
	Spot   string        `json:"spot_id"`
	Status domain.Status `json:"status"`
}

type StatusUpdate struct {
	device string
	spot   string
	status domain.Status
}

func NewStatusUpdate(device string, spot string, status domain.Status) *StatusUpdate {
	return &StatusUpdate{
		device: device,
		status: status,
		spot:   spot,
	}
}

type StatusHandler struct {
	currentStatus map[string]*Status
	eventBus      events.EventBus
	routingKey    string
}

func NewStatusHandler() *StatusHandler {
	handler := &StatusHandler{
		currentStatus: make(map[string]*Status),
		routingKey:    "spot.status.updated",
	}
	return handler
}

func (s *StatusHandler) SetEventBus(bus events.EventBus) {
	s.eventBus = bus
}

func (s *StatusHandler) SetRoutingKey(routingKey string) {
	if routingKey == "" {
		return
	}
	s.routingKey = routingKey
}

func (s *StatusHandler) HandleUpdate(update *StatusUpdate) {
	current, ok := s.currentStatus[update.device]
	if !ok {
		current = &Status{
			ID:   update.device,
			Spot: update.spot,
		}
	}
	current.Status = update.status
	s.currentStatus[update.device] = current

	if s.eventBus != nil {
		_ = s.eventBus.Publish(
			context.Background(),
			s.routingKey,
			events.SpotStatusUpdated{
				SpotID: update.spot,
				Status: mapStatus(update.status),
			},
		)
	}
}

func mapStatus(status domain.Status) string {
	switch status {
	case domain.FREE:
		return "FREE"
	case domain.OCCUPIED:
		return "OCCUPIED"
	case domain.OFFLINE:
		return "OFFLINE"
	default:
		return "OFFLINE"
	}
}

func (s *StatusHandler) GetAllStatus() []*Status {
	return slices.Collect(maps.Values(s.currentStatus))
}
