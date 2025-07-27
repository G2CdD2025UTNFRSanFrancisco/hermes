package protocol

import (
	"fmt"
	"net"
)

const (
	ServerboundHandshakeUID              byte = 0x00
	ServerboundAuthenticationRequestUID       = 0x01
	ServerboundHeartbeatUID                   = 0x02
	ServerboundSlotStatusUpdateUID            = 0x03
	ServerboundErrorReportUID                 = 0x04
	ClientboundHandshakeUID                   = 0x81
	ClientboundAuthenticationResponseUID      = 0x82
	ClientboundHeartbeatAckUID                = 0x83
	ClientboundSyncRequestUID                 = 0x84
)

const Version = 1

type Packet interface {
	UID() byte
	Encode() (frame Frame, err error)
	Decode(frame Frame) error
}

type PacketHandlerFunc[T Packet] func(addr *net.UDPAddr, packet T)
type FrameHandlerFunc func(addr *net.UDPAddr, frame Frame) error

type Dispatcher struct {
	handlers map[byte]FrameHandlerFunc
}

func NewDispatcher() *Dispatcher {
	return &Dispatcher{
		handlers: make(map[byte]FrameHandlerFunc),
	}
}

func RegisterHandler[T Packet](dispatcher *Dispatcher, uid byte, factory func() T, handler PacketHandlerFunc[T]) {
	dispatcher.handlers[uid] = func(addr *net.UDPAddr, frame Frame) error {
		packet := factory()
		if err := packet.Decode(frame); err != nil {
			return fmt.Errorf("failed to decode packet: %w", err)
		}
		handler(addr, packet)
		return nil
	}
}

func (d *Dispatcher) Dispatch(addr *net.UDPAddr, frame Frame) error {
	if err := frame.Validate(); err != nil {
		return fmt.Errorf("failed to dispatch frame, %w", err)
	}
	uid := frame.UID()
	handler, ok := d.handlers[uid]
	if !ok {
		return fmt.Errorf("failed to dispatch frame, no handlers registered for uid: %d", uid)
	}
	return handler(addr, frame)
}
