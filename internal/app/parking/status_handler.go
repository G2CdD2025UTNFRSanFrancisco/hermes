package app

import (
	"estacionamiento-backend/internal/domain/device"
	"maps"
	"slices"
)

type Status struct {
	Col    int           `json:"col"`
	Row    int           `json:"row"`
	Status domain.Status `json:"status"`
}

type StatusUpdate struct {
	device string
	status domain.Status
	col    int
	row    int
}

func NewStatusUpdate(device string, status domain.Status, col int, row int) *StatusUpdate {
	return &StatusUpdate{
		device: device,
		status: status,
		col:    col,
		row:    row,
	}
}

type StatusHandler struct {
	currentStatus map[string]*Status
	updatesChan   chan *Status
}

func NewStatusHandler() *StatusHandler {
	return &StatusHandler{
		currentStatus: make(map[string]*Status),
		updatesChan:   make(chan *Status),
	}
}

func (s *StatusHandler) HandleUpdate(update *StatusUpdate) {
	current, ok := s.currentStatus[update.device]
	if !ok {
		current = &Status{
			Col: update.col,
			Row: update.row,
		}
	}
	current.Status = update.status
	s.currentStatus[update.device] = current
	s.updatesChan <- current
}

func (s *StatusHandler) GetAllStatus() []*Status {
	return slices.Collect(maps.Values(s.currentStatus))
}

func (s *StatusHandler) Chan() chan *Status {
	return s.updatesChan
}
