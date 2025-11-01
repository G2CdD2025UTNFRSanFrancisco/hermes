package app

import (
	"context"
	"estacionamiento-backend/internal/app/parking"
	"estacionamiento-backend/internal/domain/device"
	protocol "estacionamiento-backend/internal/domain/protocol"
	"estacionamiento-backend/internal/log"
	"net"
	"time"
)

type ServerboundPacketsHandler struct {
	deviceManager                 domain.DeviceManager
	dispatcher                    *protocol.Dispatcher
	deviceRepository              domain.DeviceRepository
	deviceStatusHistoryRepository domain.DeviceStatusHistoryRepository
	statusHandler                 *app.StatusHandler
}

func NewServerboundPacketsHandler(
	deviceManager domain.DeviceManager,
	statusHandler *app.StatusHandler,
	dispatcher *protocol.Dispatcher,
	deviceRepository domain.DeviceRepository,
	deviceStatusHistoryRepository domain.DeviceStatusHistoryRepository,
) *ServerboundPacketsHandler {
	return &ServerboundPacketsHandler{
		deviceManager:                 deviceManager,
		statusHandler:                 statusHandler,
		dispatcher:                    dispatcher,
		deviceRepository:              deviceRepository,
		deviceStatusHistoryRepository: deviceStatusHistoryRepository,
	}
}

func (h *ServerboundPacketsHandler) HandleHandshake(addr *net.UDPAddr, handshake *protocol.ServerboundHandshake) {
	conn := h.deviceManager.Get(addr)
	now, err := conn.Handshake(handshake.Timestamp)
	nextStage := byte(domain.AUTHENTICATION)
	if err != nil {
		log.Logger.Error("Handshake failed", "error", err)
		nextStage = byte(domain.READY)
	}
	if err := h.deviceManager.Send(addr, &protocol.ClientboundHandshake{
		Timestamp: now,
		NextStage: nextStage,
	}); err != nil {
		log.Logger.Error("Failed to send handshake to", addr.String(), "error", err)
	}
}

func (h *ServerboundPacketsHandler) HandleServerboundAuthenticationRequest(addr *net.UDPAddr, request *protocol.ServerboundAuthenticationRequest) {
	conn := h.deviceManager.Get(addr)
	response := protocol.ClientboundAuthenticationResponse{}
	defer func() {
		if err := h.deviceManager.Send(addr, &response); err != nil {
			log.Logger.Error("Failed to send packet to", addr.String(), "error", err)
		}
		if err := h.deviceRepository.Save(context.Background(), conn); err != nil {
			log.Logger.Error("Failed to save connection state to", addr.String(), "error", err)
		}
	}()

	if err := h.deviceRepository.FetchByUID(context.Background(), conn, request.ClientUID); err != nil {
		response.Result = protocol.FAILURE
		log.Logger.Error("Failed to fetch device from database", "error", err)
		return
	}
	if err := conn.Authenticate(request.ClientUID, request.Token); err != nil {
		response.Result = protocol.FAILURE
		log.Logger.Info("Failed to authenticate client", "from", addr.String(), "uid", conn.UID(), "created_at", conn.CreatedAt().Format(time.RFC3339))
		return
	}
	var history domain.DeviceStatusHistory
	if err := h.deviceStatusHistoryRepository.FetchLastByDevice(context.Background(), history, conn.UID()); err == nil {
		conn.SetStatus(history.Status)
	}
	response.Result = protocol.SUCCESS
	log.Logger.Info("Client authenticated", "from", addr.String(), "uid", conn.UID(), "created_at", conn.CreatedAt().Format(time.RFC3339), "last_known_status", conn.Status())
	h.statusHandler.HandleUpdate(app.NewStatusUpdate(conn.UID(), conn.Status(), conn.Col(), conn.Row()))
}

func (h *ServerboundPacketsHandler) HandleServerboundSlotStatusUpdate(addr *net.UDPAddr, update *protocol.ServerboundSlotStatusUpdate) {
	conn := h.deviceManager.Get(addr)
	if conn.Stage() != domain.READY {
		return
	}
	status := domain.Status(update.Status)
	if !status.Valid() {
		return
	}
	h.updateStatus(conn, status, conn.UpdateStatus)
}

func (h *ServerboundPacketsHandler) HandleServerboundHeartbeat(addr *net.UDPAddr, heartbeat *protocol.ServerboundHeartbeat) {
	conn := h.deviceManager.Get(addr)
	status := domain.Status(heartbeat.Status)
	if !status.Valid() {
		return
	}
	h.updateStatus(conn, status, conn.Heartbeat)
	if err := h.deviceRepository.Save(context.Background(), conn); err != nil {
		log.Logger.Error("Failed to save connection state to", addr.String(), "error", err)
	}
	if err := h.deviceManager.Send(addr, &protocol.ClientboundHeartbeatAck{Timestamp: time.Now()}); err != nil {
		log.Logger.Error("Failed to send HeartbeatAck to", addr.String(), "error", err)
	}
}

func (h *ServerboundPacketsHandler) RegisterHandlers() {
	protocol.RegisterHandler(
		h.dispatcher,
		protocol.ServerboundHandshakeUID,
		func() *protocol.ServerboundHandshake { return &protocol.ServerboundHandshake{} },
		h.HandleHandshake,
	)
	protocol.RegisterHandler(
		h.dispatcher,
		protocol.ServerboundAuthenticationRequestUID,
		func() *protocol.ServerboundAuthenticationRequest {
			return &protocol.ServerboundAuthenticationRequest{}
		},
		h.HandleServerboundAuthenticationRequest,
	)
	protocol.RegisterHandler(
		h.dispatcher,
		protocol.ServerboundSlotStatusUpdateUID,
		func() *protocol.ServerboundSlotStatusUpdate {
			return &protocol.ServerboundSlotStatusUpdate{}
		},
		h.HandleServerboundSlotStatusUpdate,
	)
	protocol.RegisterHandler(
		h.dispatcher,
		protocol.ServerboundHeartbeatUID,
		func() *protocol.ServerboundHeartbeat {
			return &protocol.ServerboundHeartbeat{}
		},
		h.HandleServerboundHeartbeat,
	)
}

func (h *ServerboundPacketsHandler) updateStatus(conn domain.Device, status domain.Status, handle func(domain.Status) bool) {
	update := handle(status)
	if update {
		h.statusHandler.HandleUpdate(app.NewStatusUpdate(conn.UID(), status, conn.Col(), conn.Row()))
		history := domain.DeviceStatusHistory{
			DeviceID:  conn.UID(),
			Status:    status,
			UpdatedAt: time.Now(),
		}
		err := h.deviceStatusHistoryRepository.Save(context.Background(), history)
		if err != nil {
			log.Logger.Error("Failed to save device status history", "error", err)
		}
	}
}
