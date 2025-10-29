package domain

import (
	protocol "estacionamiento-backend/internal/domain/protocol"
	"net"
)

type DeviceManager interface {
	Add(c Device)
	Remove(c Device)
	Get(addr *net.UDPAddr) Device
	GetAll() []Device
	HandlePacket(addr *net.UDPAddr, frame protocol.Frame) error
	Broadcast(packet protocol.Packet) int
	Send(addr *net.UDPAddr, packet protocol.Packet) error
}
