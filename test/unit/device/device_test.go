package device

import (
	domain "estacionamiento-backend/internal/domain/device"
	"github.com/stretchr/testify/assert"
	"net"
	"testing"
	"time"
)

func TestDevice_Handshake_ValidStage_ChangeToAuthentication(t *testing.T) {
	addr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
	device := domain.NewDevice(addr)

	timestamp := time.Now()
	_, err := device.Handshake(timestamp)
	assert.Nil(t, err, "Handshake failed")
	assert.Equal(t, domain.AUTHENTICATION, device.Stage(), "Handshake failed")
}
func TestDevice_Handshake_InvalidStage_ReturnsError(t *testing.T) {
	addr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
	device := domain.NewDevice(addr)
	device.SetStage(domain.READY)

	timestamp := time.Now()
	_, err := device.Handshake(timestamp)
	assert.NotNil(t, err, "Handshake should have failed")
}

const (
	ClientUID       = "test"
	PasswordHash    = "$2a$12$Qe5b5fgwVvMl3Vff.eO/t.VTIiAJbn.xxtERa4QSoTIXMdjtrR/wG"
	Password        = "password"
	InvalidPassword = "PassWord"
)

func TestDevice_Authenticate_ValidStageAndSecret_ChangeToReady(t *testing.T) {
	addr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
	device := domain.NewDevice(addr)
	device.SetStage(domain.AUTHENTICATION)
	device.SetSecret(PasswordHash)

	err := device.Authenticate(ClientUID, Password)
	assert.Nil(t, err, "Authenticate should not fail")
	assert.Equal(t, domain.READY, device.Stage(), "Stage should be ready")
}
func TestDevice_Authenticate_InvalidStage_ReturnsError(t *testing.T) {
	addr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
	device := domain.NewDevice(addr)
	device.SetStage(domain.READY)

	err := device.Authenticate(ClientUID, Password)
	assert.NotNil(t, err, "Authenticate should fail")
	assert.Equal(t, domain.READY, device.Stage(), "Stage should be ready")
}
func TestDevice_Authenticate_InvalidSecret_ReturnsError(t *testing.T) {
	addr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
	device := domain.NewDevice(addr)
	device.SetStage(domain.AUTHENTICATION)
	device.SetSecret(PasswordHash)

	err := device.Authenticate(ClientUID, InvalidPassword)
	assert.NotNil(t, err, "Authenticate should fail")
	assert.Equal(t, domain.AUTHENTICATION, device.Stage(), "Stage should be authentication")
}
func TestDevice_UpdateStatus_ReadyStageAndNewStatus_UpdatesAndReturnsTrue(t *testing.T) {
	addr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
	device := domain.NewDevice(addr)
	device.SetStage(domain.READY)

	update := device.UpdateStatus(domain.FREE)
	assert.True(t, update, "device.UpdateStatus should return true")
	assert.Equal(t, domain.FREE, device.Status(), "device.Status() should be FREE")
}

func TestDevice_UpdateStatus_SameStatus_ReturnsFalse(t *testing.T) {
	addr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
	device := domain.NewDevice(addr)
	device.SetStage(domain.READY)
	device.SetStatus(domain.OCCUPIED)

	update := device.UpdateStatus(domain.OCCUPIED)
	assert.False(t, update, "device.UpdateStatus should return false")
	assert.Equal(t, domain.OCCUPIED, device.Status(), "device.Status() should be OCCUPIED")
}

func TestDevice_UpdateStatus_ServerboundStatus_ReturnsFalse(t *testing.T) {
	addr := &net.UDPAddr{IP: net.ParseIP("127.0.0.1"), Port: 12345}
	device := domain.NewDevice(addr)
	device.SetStage(domain.READY)

	update := device.UpdateStatus(domain.UNKNOWN)
	assert.False(t, update, "device.UpdateStatus should return false")
	assert.Equal(t, domain.UNKNOWN, device.Status(), "device.Status() should be UNKNOWN")
}
