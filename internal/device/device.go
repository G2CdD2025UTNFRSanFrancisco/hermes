package device

import (
	"context"
	"estacionamiento-backend/internal/log"
	"estacionamiento-backend/internal/protocol"
	"fmt"
	"golang.org/x/crypto/bcrypt"
	"net"
	"time"
)

type Manager interface {
	Add(c *Device)
	Remove(c *Device)
	Get(addr *net.UDPAddr) *Device
	GetAll() []*Device
	HandlePacket(addr *net.UDPAddr, frame protocol.Frame) error
	Broadcast(packet protocol.Packet) int
	Send(addr *net.UDPAddr, packet protocol.Packet) error
}

type Repository interface {
	FetchByUID(context.Context, *Device, string) error
	Create(context.Context, *Device) error
	Save(context.Context, *Device) error
}

type Stage byte

const (
	HANDSHAKE Stage = iota
	AUTHENTICATION
	READY
)

const TimestampLayout = "02/01/2006 15:04:05"

type Status byte

const (
	FREE Status = iota
	OCCUPIED
	OFFLINE
	UNKNOWN
)

func (s Status) Valid() bool {
	return s == FREE || s == OCCUPIED || s == OFFLINE || s == UNKNOWN
}

func (s Status) IsServerbound() bool {
	return s == OFFLINE || s == UNKNOWN
}

type Device struct {
	uid       string
	addr      *net.UDPAddr
	stage     Stage
	status    Status
	col       int
	row       int
	createdAt time.Time
	lastSeen  time.Time
	secret    string
}

func NewDevice(addr *net.UDPAddr) *Device {
	return &Device{
		addr:   addr,
		stage:  HANDSHAKE,
		status: UNKNOWN,
	}
}

func (c *Device) String() string {
	return fmt.Sprintf("%s[%d] - [%s] last connection: %s", c.addr, c.stage, c.createdAt.Format(TimestampLayout), c.lastSeen.Format(TimestampLayout))
}

func (c *Device) SetUID(uid string) {
	c.uid = uid
}
func (c *Device) SetCol(col int) {
	c.col = col
}
func (c *Device) SetRow(row int) {
	c.row = row
}
func (c *Device) SetLastSeen(t time.Time) {
	c.lastSeen = t
}
func (c *Device) SetCreatedAt(t time.Time) {
	c.createdAt = t
}
func (c *Device) SetStage(s Stage) {
	c.stage = s
}
func (c *Device) SetSecret(secret string) {
	c.secret = secret
}
func (c *Device) SetStatus(s Status) {
	c.status = s
}

func (c *Device) UID() string {
	return c.uid
}
func (c *Device) Addr() *net.UDPAddr {
	return c.addr
}
func (c *Device) Stage() Stage {
	return c.stage
}
func (c *Device) CreatedAt() time.Time {
	return c.createdAt
}
func (c *Device) LastSeen() time.Time {
	return c.lastSeen
}
func (c *Device) Col() int {
	return c.col
}
func (c *Device) Row() int {
	return c.row
}
func (c *Device) Status() Status {
	return c.status
}

func (c *Device) Handshake(timestamp time.Time) (time.Time, error) {
	now := time.Now()
	if c.Stage() != HANDSHAKE {
		return now, fmt.Errorf("handshake out-stage")
	}
	c.SetStage(AUTHENTICATION)
	log.Logger.Info("Device handshake",
		"addr", c.addr.String(),
		"uid", c.uid,
		"timestamp", timestamp.Format(TimestampLayout),
		"ping_ms", now.Unix()-timestamp.Unix(),
	)
	return now, nil
}

func (c *Device) Authenticate(uid string, token string) error {
	if c.Stage() != AUTHENTICATION {
		return fmt.Errorf("invalid stage")
	}
	c.uid = uid
	if c.secret == "" {
		return fmt.Errorf("connection has not been populate yet")
	}
	if token == "" {
		return fmt.Errorf("invalid token")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(c.secret), []byte(token)); err != nil {
		return nil
	}
	c.SetLastSeen(time.Now())
	c.SetStage(READY)
	return nil
}

func (c *Device) UpdateStatus(status Status) bool {
	if c.Stage() != READY {
		return false
	}
	if c.Status() == status {
		return false
	}
	if status.IsServerbound() {
		return false
	}
	log.Logger.Info("Updating device's status", "uid", c.uid, "from", c.Status(), "to", status)
	c.SetStatus(status)
	c.SetLastSeen(time.Now())
	return true
}

func (c *Device) Heartbeat(status Status) bool {
	if c.Stage() != READY {
		return false
	}
	c.SetLastSeen(time.Now())
	update := c.Status() != status && !status.IsServerbound()
	if update {
		c.SetStatus(status)
	}
	return update
}
