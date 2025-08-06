package domain

import "net"

type FrameSender interface {
	Send(*net.UDPAddr, Frame) error
}
