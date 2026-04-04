package domain

import (
	"net"
	"time"
)

type Device interface {
	UID() string
	Spot() string
	Addr() *net.UDPAddr
	Stage() Stage
	CreatedAt() time.Time
	LastSeen() time.Time
	Status() Status
	Secret() string

	Handshake(time.Time) (time.Time, error)
	Authenticate(uid string, token string) error
	UpdateStatus(status Status) bool
	Heartbeat(status Status) bool

	SetUID(uid string)
	SetSpot(spot string)
	SetSecret(secret string)
	SetStage(stage Stage)
	SetStatus(status Status)
	SetLastSeen(t time.Time)
	SetCreatedAt(t time.Time)
	String() string
}
