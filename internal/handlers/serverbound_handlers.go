package handlers

import (
	"context"
	"estacionamiento-backend/internal/device"
	"estacionamiento-backend/internal/network"
	"estacionamiento-backend/internal/parking"
	"estacionamiento-backend/internal/protocol"
	"log"
	"net"
	"time"
)

type ServerboundPacketsHandler struct {
	server     *network.Server
	repository device.Repository
}

func NewServerboundPacketsHandler(server *network.Server, repository device.Repository) *ServerboundPacketsHandler {
	return &ServerboundPacketsHandler{
		server:     server,
		repository: repository,
	}
}

func (h *ServerboundPacketsHandler) HandleHandshake(addr *net.UDPAddr, handshake *protocol.ServerboundHandshake) {
	conn := h.server.Devices().Get(addr)
	now, err := conn.Handshake(handshake.Timestamp)
	if err != nil {
		log.Printf("handshake error: %v", err)
		return
	}
	if err := h.server.Devices().Send(addr, &protocol.ClientboundHandshake{
		Timestamp: now,
	}); err != nil {
		log.Println("failed to send handshake to", addr.String())
	}
}

func (h *ServerboundPacketsHandler) HandleServerboundAuthenticationRequest(addr *net.UDPAddr, request *protocol.ServerboundAuthenticationRequest) {
	conn := h.server.Devices().Get(addr)
	response := protocol.ClientboundAuthenticationResponse{}
	if err := h.repository.FetchByUID(context.Background(), conn, request.ClientUID); err != nil {
		response.Result = protocol.FAILURE
	}
	if err := conn.Authenticate(request.ClientUID, request.Token); err != nil {
		response.Result = protocol.FAILURE
	} else {
		response.Result = protocol.SUCCESS
	}
	if err := h.server.Devices().Send(addr, &response); err != nil {
		log.Println("failed to send packet to", addr.String())
	}
	log.Printf("Hi %s! Connecting from %s since %s", conn.UID(), addr.String(), conn.CreatedAt().Format(time.RFC3339))
	if err := h.repository.Save(context.Background(), conn); err != nil {
		log.Fatalln("failed to save connection:", err)
	}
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
	log.Printf("Switching %s status from %d to %d", conn.UID(), conn.Status(), status)
	conn.SetStatus(status)
	h.server.StatusHandler().HandleUpdate(parking.NewStatusUpdate(conn.UID(), status, conn.Col(), conn.Row()))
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
}
