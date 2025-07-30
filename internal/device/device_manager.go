package device

import (
	"estacionamiento-backend/internal/logs"
	"estacionamiento-backend/internal/protocol"
	"maps"
	"net"
	"slices"
	"time"
)

type ManagerImpl struct {
	devices    map[string]*Device
	sender     protocol.FrameSender
	dispatcher *protocol.Dispatcher
}

func (m *ManagerImpl) Send(addr *net.UDPAddr, packet protocol.Packet) error {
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

func (m *ManagerImpl) GetAll() []*Device {
	return slices.Collect(maps.Values(m.devices))
}

func (m *ManagerImpl) Get(addr *net.UDPAddr) *Device {
	conn, ok := m.devices[addr.String()]
	if ok {
		return conn
	}
	return nil
}

func (m *ManagerImpl) Add(c *Device) {
	m.devices[c.Addr().String()] = c
}

func (m *ManagerImpl) Remove(c *Device) {
	delete(m.devices, c.Addr().String())
}

func (m *ManagerImpl) Broadcast(packet protocol.Packet) int {
	clients := 0
	for _, conn := range m.devices {
		if err := m.Send(conn.Addr(), packet); err != nil {
			continue
		}
		clients++
	}
	return clients
}

func (m *ManagerImpl) HandlePacket(addr *net.UDPAddr, frame protocol.Frame) error {
	conn, ok := m.devices[addr.String()]
	if !ok {
		conn = NewDevice(addr)
		m.devices[addr.String()] = conn
	}
	conn.SetLastSeen(time.Now())
	logs.Logger.Debug("New message received", "addr", addr.String(), "device", conn.UID())
	logs.Logger.Debug("Frame received", "frame", frame.String())
	if err := m.dispatcher.Dispatch(addr, frame); err != nil {
		logs.Logger.Error("Failed to dispatch packet", "error", err)
	}
	return nil
}

func NewDeviceManager(sender protocol.FrameSender, dispatcher *protocol.Dispatcher) Manager {
	return &ManagerImpl{
		devices:    make(map[string]*Device),
		sender:     sender,
		dispatcher: dispatcher,
	}
}
