package app

import (
	"context"
	apppark "estacionamiento-backend/internal/app/parking"
	"estacionamiento-backend/internal/domain/device"
	protocol "estacionamiento-backend/internal/domain/protocol"
	"estacionamiento-backend/internal/log"
	"net"
	"time"
)

type ServerboundPacketsHandler struct {
	deviceManager    domain.DeviceManager
	dispatcher       *protocol.Dispatcher
	deviceRepository domain.DeviceRepository
	statusHandler    *apppark.StatusHandler
}

func NewServerboundPacketsHandler(
	deviceManager domain.DeviceManager,
	statusHandler *apppark.StatusHandler,
	dispatcher *protocol.Dispatcher,
	deviceRepository domain.DeviceRepository,
) *ServerboundPacketsHandler {
	return &ServerboundPacketsHandler{
		deviceManager:    deviceManager,
		statusHandler:    statusHandler,
		dispatcher:       dispatcher,
		deviceRepository: deviceRepository,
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
		log.Logger.Error("Failed to send handshake", "addr", addr.String(), "error", err)
	}
}

func (h *ServerboundPacketsHandler) HandleServerboundAuthenticationRequest(addr *net.UDPAddr, request *protocol.ServerboundAuthenticationRequest) {
	conn := h.deviceManager.Get(addr)
	response := protocol.ClientboundAuthenticationResponse{}
	defer func() {
		if err := h.deviceManager.Send(addr, &response); err != nil {
			log.Logger.Error("Failed to send packet", "addr", addr.String(), "error", err)
		}
		if err := h.deviceRepository.Save(context.Background(), conn); err != nil {
			log.Logger.Error("Failed to save connection state", "addr", addr.String(), "error", err)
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
	response.Result = protocol.SUCCESS
	log.Logger.Info("Client authenticated", "from", addr.String(), "uid", conn.UID(), "created_at", conn.CreatedAt().Format(time.RFC3339), "last_known_status", conn.Status())
	h.statusHandler.HandleUpdate(apppark.NewStatusUpdate(conn.UID(), conn.Spot(), conn.Status()))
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
		log.Logger.Error("Failed to save connection state", "addr", addr.String(), "error", err)
	}
	if err := h.deviceManager.Send(addr, &protocol.ClientboundHeartbeatAck{Timestamp: time.Now()}); err != nil {
		log.Logger.Error("Failed to send HeartbeatAck", "addr", addr.String(), "error", err)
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
		h.statusHandler.HandleUpdate(apppark.NewStatusUpdate(conn.UID(), conn.Spot(), status))
	}
}
