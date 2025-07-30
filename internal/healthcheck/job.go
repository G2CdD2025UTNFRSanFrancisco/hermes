package healthcheck

import (
	"context"
	"estacionamiento-backend/internal/device"
	"estacionamiento-backend/internal/log"
	"estacionamiento-backend/internal/parking"
	"log/slog"
	"sync"
	"time"
)

type HealthChecker struct {
	wg            *sync.WaitGroup
	ctx           context.Context
	ticker        *time.Ticker
	manager       device.Manager
	statusHandler *parking.StatusHandler
	logger        *slog.Logger
}

func NewHealthChecker(ctx context.Context, wg *sync.WaitGroup, manager device.Manager, handler *parking.StatusHandler) *HealthChecker {
	return &HealthChecker{
		ticker:        time.NewTicker(time.Second * 10),
		manager:       manager,
		statusHandler: handler,
		ctx:           ctx,
		wg:            wg,
		logger:        log.Logger.With("component", "health checker"),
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
					h.logger.Warn("Device heartbeat failed",
						"uid", dvc.UID(),
						"last_seen", dvc.LastSeen().Format("2006-01-02 15:04:05 MST"),
						"time_off", time.Since(dvc.LastSeen()).Round(time.Second).String(),
					)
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
