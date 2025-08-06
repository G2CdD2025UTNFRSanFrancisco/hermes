package domain

import (
	protocol "estacionamiento-backend/internal/domain/protocol"
	"net"
)

type DeviceManager interface {
	Add(c Client)
	Remove(c Client)
	Get(addr *net.UDPAddr) Client
	GetAll() []Client
	HandlePacket(addr *net.UDPAddr, frame protocol.Frame) error
	Broadcast(packet protocol.Packet) int
	Send(addr *net.UDPAddr, packet protocol.Packet) error
}
