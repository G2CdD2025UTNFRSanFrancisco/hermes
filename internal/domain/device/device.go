package domain

import (
	"estacionamiento-backend/internal/log"
	"fmt"
	"net"
	"time"

	"golang.org/x/crypto/bcrypt"
)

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

func (s Status) RequiresServerControl() bool {
	return s == OFFLINE || s == UNKNOWN
}

type DeviceStatusHistory struct {
	ID        int
	Status    Status
	DeviceID  string
	UpdatedAt time.Time
}
type DeviceImpl struct {
	uid       string
	spot      string
	addr      *net.UDPAddr
	stage     Stage
	status    Status
	createdAt time.Time
	lastSeen  time.Time
	secret    string
}

func NewDevice(addr *net.UDPAddr) Device {
	return &DeviceImpl{
		addr:   addr,
		stage:  HANDSHAKE,
		status: UNKNOWN,
	}
}

func NewDeviceFromScratch(uid, secret, spot string) Device {
	return &DeviceImpl{
		uid:       uid,
		spot:      spot,
		secret:    secret,
		createdAt: time.Now(),
		lastSeen:  time.Now(),
	}
}

func (c *DeviceImpl) String() string {
	return fmt.Sprintf("%s[%d] - [%s] last connection: %s", c.addr, c.stage, c.createdAt.Format(TimestampLayout), c.lastSeen.Format(TimestampLayout))
}

func (c *DeviceImpl) SetUID(uid string) {
	c.uid = uid
}
func (c *DeviceImpl) SetSpot(spot string) {
	c.spot = spot
}
func (c *DeviceImpl) SetLastSeen(t time.Time) {
	c.lastSeen = t
}
func (c *DeviceImpl) SetCreatedAt(t time.Time) {
	c.createdAt = t
}
func (c *DeviceImpl) SetStage(s Stage) {
	c.stage = s
}
func (c *DeviceImpl) SetSecret(secret string) {
	c.secret = secret
}
func (c *DeviceImpl) SetStatus(s Status) {
	c.status = s
}

func (c *DeviceImpl) Secret() string {
	return c.secret
}
func (c *DeviceImpl) UID() string {
	return c.uid
}
func (c *DeviceImpl) Spot() string {
	return c.spot
}
func (c *DeviceImpl) Addr() *net.UDPAddr {
	return c.addr
}
func (c *DeviceImpl) Stage() Stage {
	return c.stage
}
func (c *DeviceImpl) CreatedAt() time.Time {
	return c.createdAt
}
func (c *DeviceImpl) LastSeen() time.Time {
	return c.lastSeen
}
func (c *DeviceImpl) Status() Status {
	return c.status
}

func (c *DeviceImpl) Handshake(timestamp time.Time) (time.Time, error) {
	now := time.Now()
	if c.Stage() != HANDSHAKE && c.status != OFFLINE {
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

func (c *DeviceImpl) Authenticate(uid string, token string) error {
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
		return fmt.Errorf("invalid secret")
	}
	c.SetLastSeen(time.Now())
	c.SetStage(READY)
	return nil
}

func (c *DeviceImpl) UpdateStatus(status Status) bool {
	if c.Stage() != READY {
		return false
	}
	if c.Status() == status {
		return false
	}
	if status.RequiresServerControl() {
		return false
	}
	log.Logger.Info("Updating device's status", "uid", c.uid, "from", c.Status(), "to", status)
	c.SetStatus(status)
	c.SetLastSeen(time.Now())
	return true
}

func (c *DeviceImpl) Heartbeat(status Status) bool {
	if c.Stage() != READY {
		return false
	}
	c.SetLastSeen(time.Now())
	return c.UpdateStatus(status)
}
