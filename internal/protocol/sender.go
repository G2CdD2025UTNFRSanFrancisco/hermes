package protocol

import "net"

type FrameSender interface {
	Send(*net.UDPAddr, Frame) error
}
