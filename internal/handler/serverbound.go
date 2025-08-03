package handler

import (
	"context"
	"estacionamiento-backend/internal/device"
	"estacionamiento-backend/internal/infra/network/udp"
	"estacionamiento-backend/internal/log"
	"estacionamiento-backend/internal/parking"
	"estacionamiento-backend/internal/protocol"
	"net"
	"time"
)

type ServerboundPacketsHandler struct {
	server     *udp.Server
	repository device.Repository
}

func NewServerboundPacketsHandler(server *udp.Server, repository device.Repository) *ServerboundPacketsHandler {
	return &ServerboundPacketsHandler{
		server:     server,
		repository: repository,
	}
}

func (h *ServerboundPacketsHandler) HandleHandshake(addr *net.UDPAddr, handshake *protocol.ServerboundHandshake) {
	conn := h.server.Devices().Get(addr)
	now, err := conn.Handshake(handshake.Timestamp)
	if err != nil {
		log.Logger.Error("Handshake failed", "error", err)
		return
	}
	if err := h.server.Devices().Send(addr, &protocol.ClientboundHandshake{
		Timestamp: now,
	}); err != nil {
		log.Logger.Error("Failed to send handshake to", addr.String(), "error", err)
	}
}

func (h *ServerboundPacketsHandler) HandleServerboundAuthenticationRequest(addr *net.UDPAddr, request *protocol.ServerboundAuthenticationRequest) {
	conn := h.server.Devices().Get(addr)
	response := protocol.ClientboundAuthenticationResponse{}
	defer func() {
		if err := h.server.Devices().Send(addr, &response); err != nil {
			log.Logger.Error("Failed to send packet to", addr.String(), "error", err)
		}
		if err := h.repository.Save(context.Background(), conn); err != nil {
			log.Logger.Error("Failed to save connection state to", addr.String(), "error", err)
		}
	}()

	if err := h.repository.FetchByUID(context.Background(), conn, request.ClientUID); err != nil {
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
	log.Logger.Info("Client authenticated", "from", addr.String(), "uid", conn.UID(), "created_at", conn.CreatedAt().Format(time.RFC3339))
}

func (h *ServerboundPacketsHandler) HandleServerboundSlotStatusUpdate(addr *net.UDPAddr, update *protocol.ServerboundSlotStatusUpdate) {
	conn := h.server.Devices().Get(addr)
	if conn.Stage() != device.READY {
		return
	}
	status := device.Status(update.Status)
	if !status.Valid() {
		return
	}
	h.updateStatus(conn, status, conn.UpdateStatus)
	// conn.SetStatus(status)
	// h.server.StatusHandler().HandleUpdate(parking.NewStatusUpdate(conn.UID(), status, conn.Col(), conn.Row()))
}

func (h *ServerboundPacketsHandler) HandleServerboundHeartbeat(addr *net.UDPAddr, heartbeat *protocol.ServerboundHeartbeat) {
	conn := h.server.Devices().Get(addr)
	status := device.Status(heartbeat.Status)
	if !status.Valid() {
		return
	}
	/*update := conn.Heartbeat(status)
	if update {
		h.server.StatusHandler().HandleUpdate(parking.NewStatusUpdate(conn.UID(), status, conn.Col(), conn.Row()))
	}*/
	h.updateStatus(conn, status, conn.Heartbeat)
	if err := h.repository.Save(context.Background(), conn); err != nil {
		log.Logger.Error("Failed to save connection state to", addr.String(), "error", err)
	}
}

func (h *ServerboundPacketsHandler) RegisterHandlers() {
	protocol.RegisterHandler(
		h.server.Dispatcher(),
		protocol.ServerboundHandshakeUID,
		func() *protocol.ServerboundHandshake { return &protocol.ServerboundHandshake{} },
		h.HandleHandshake,
	)
	protocol.RegisterHandler(
		h.server.Dispatcher(),
		protocol.ServerboundAuthenticationRequestUID,
		func() *protocol.ServerboundAuthenticationRequest {
			return &protocol.ServerboundAuthenticationRequest{}
		},
		h.HandleServerboundAuthenticationRequest,
	)
	protocol.RegisterHandler(
		h.server.Dispatcher(),
		protocol.ServerboundSlotStatusUpdateUID,
		func() *protocol.ServerboundSlotStatusUpdate {
			return &protocol.ServerboundSlotStatusUpdate{}
		},
		h.HandleServerboundSlotStatusUpdate,
	)
	protocol.RegisterHandler(
		h.server.Dispatcher(),
		protocol.ServerboundHeartbeatUID,
		func() *protocol.ServerboundHeartbeat {
			return &protocol.ServerboundHeartbeat{}
		},
		h.HandleServerboundHeartbeat,
	)
}

func (h *ServerboundPacketsHandler) updateStatus(conn *device.Device, status device.Status, handle func(device.Status) bool) {
	update := handle(status)
	if update {
		h.server.StatusHandler().HandleUpdate(parking.NewStatusUpdate(conn.UID(), status, conn.Col(), conn.Row()))
	}
}
