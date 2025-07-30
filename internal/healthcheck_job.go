package internal

import (
	"context"
	"estacionamiento-backend/internal/device"
	"estacionamiento-backend/internal/parking"
	"log"
	"sync"
	"time"
)

type HealthChecker struct {
	wg            *sync.WaitGroup
	ctx           context.Context
	ticker        *time.Ticker
	manager       device.Manager
	statusHandler *parking.StatusHandler
}

func NewHealthChecker(ctx context.Context, wg *sync.WaitGroup, manager device.Manager, handler *parking.StatusHandler) *HealthChecker {
	return &HealthChecker{
		ticker:        time.NewTicker(time.Second * 10),
		manager:       manager,
		statusHandler: handler,
		ctx:           ctx,
		wg:            wg,
	}
}

func (h *HealthChecker) Start() {
	defer h.stop()
	h.wg.Add(1)
	for {
		select {
		case <-h.ctx.Done():
			return
		case <-h.ticker.C:
			devices := h.manager.GetAll()
			for _, dvc := range devices {
				// Si un dispositivo no se comunica con el servidor en 30 segundos, sera marcado como OFFLINE.
				if time.Since(dvc.LastSeen()) > time.Second*30 && dvc.Status() != device.OFFLINE {
					log.Printf("Device %s is offline", dvc.String())
					dvc.SetStatus(device.OFFLINE)
					h.statusHandler.HandleUpdate(parking.NewStatusUpdate(
						dvc.UID(),
						dvc.Status(),
						dvc.Col(),
						dvc.Row(),
					))
				}
			}
		}
	}
}

func (h *HealthChecker) stop() {
	h.ticker.Stop()
	h.wg.Done()
}
