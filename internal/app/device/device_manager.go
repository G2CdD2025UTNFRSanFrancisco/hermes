package app

import (
	"estacionamiento-backend/internal/domain/device"
	protocol "estacionamiento-backend/internal/domain/protocol"
	"estacionamiento-backend/internal/log"
	"maps"
	"net"
	"slices"
	"time"
)

type DeviceManagerImpl struct {
	devices    map[string]domain.Device
	sender     protocol.FrameSender
	dispatcher *protocol.Dispatcher
}

func (m *DeviceManagerImpl) Send(addr *net.UDPAddr, packet protocol.Packet) error {
	frame, err := packet.Encode()
	if err != nil {
		return err
	}
	if err := m.sender.Send(addr, frame); err != nil {
		delete(m.devices, addr.String())
		return err
	}
	return nil
}

func (m *DeviceManagerImpl) GetAll() []domain.Device {
	return slices.Collect(maps.Values(m.devices))
}

func (m *DeviceManagerImpl) Get(addr *net.UDPAddr) domain.Device {
	conn, ok := m.devices[addr.String()]
	if ok {
		return conn
	}
	return nil
}

func (m *DeviceManagerImpl) Add(c domain.Device) {
	m.devices[c.Addr().String()] = c
}

func (m *DeviceManagerImpl) Remove(c domain.Device) {
	delete(m.devices, c.Addr().String())
}

func (m *DeviceManagerImpl) Broadcast(packet protocol.Packet) int {
	clients := 0
	for _, conn := range m.devices {
		if err := m.Send(conn.Addr(), packet); err != nil {
			continue
		}
		clients++
	}
	return clients
}

func (m *DeviceManagerImpl) HandlePacket(addr *net.UDPAddr, frame protocol.Frame) error {
	conn, ok := m.devices[addr.String()]
	if !ok {
		conn = domain.NewDevice(addr)
		m.devices[addr.String()] = conn
	}
	conn.SetLastSeen(time.Now())
	log.Logger.Debug("New message received", "addr", addr.String(), "device", conn.UID())
	log.Logger.Debug("Frame received", "frame", frame.String())
	if err := m.dispatcher.Dispatch(addr, frame); err != nil {
		log.Logger.Error("Failed to dispatch packet", "error", err)
	}
	return nil
}

func NewDeviceManager(sender protocol.FrameSender, dispatcher *protocol.Dispatcher) domain.DeviceManager {
	return &DeviceManagerImpl{
		devices:    make(map[string]domain.Device),
		sender:     sender,
		dispatcher: dispatcher,
	}
}
