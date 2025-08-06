package domain

import (
	"net"
	"time"
)

type Client interface {
	UID() string
	Addr() *net.UDPAddr
	Stage() Stage
	CreatedAt() time.Time
	LastSeen() time.Time
	Col() int
	Row() int
	Status() Status

	Handshake(time.Time) (time.Time, error)
	Authenticate(uid string, token string) error
	UpdateStatus(status Status) bool
	Heartbeat(status Status) bool

	SetUID(uid string)
	SetSecret(secret string)
	SetStage(stage Stage)
	SetStatus(status Status)
	SetLastSeen(t time.Time)
	SetCreatedAt(t time.Time)
	SetCol(col int)
	SetRow(row int)
	String() string
}
