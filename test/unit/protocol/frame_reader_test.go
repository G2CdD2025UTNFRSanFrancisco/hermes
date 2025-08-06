package protocol

import (
	"encoding/binary"
	protocol2 "estacionamiento-backend/internal/domain/protocol"
	"github.com/stretchr/testify/assert"
	"testing"
)

func buildFrame(payload []byte) protocol2.Frame {
	size := make([]byte, 2)
	binary.BigEndian.PutUint16(size, uint16(len(payload)))

	frame := make([]byte, 0, 4+len(payload))
	frame = append(frame, UID)               // ID
	frame = append(frame, protocol2.Version) // Version
	frame = append(frame, size...)           // Size
	frame = append(frame, payload...)        // Payload

	return frame
}

func TestFrameReader_ReadString(t *testing.T) {
	str := "Hello World"
	strBytes := []byte(str)

	payload := make([]byte, 2+len(strBytes)) // 2 bytes de longitud + contenido
	binary.BigEndian.PutUint16(payload[:2], uint16(len(strBytes)))
	copy(payload[2:], strBytes)

	frame := buildFrame(payload)
	reader := protocol2.NewFrameReader(frame)
	s, err := reader.ReadString()

	assert.NoError(t, err)
	assert.Equal(t, str, s)
}

func TestFrameReader_ReadInt64(t *testing.T) {
	number := int64(13092004)
	bytes := make([]byte, 8)
	binary.BigEndian.PutUint64(bytes, uint64(number))
	frame := buildFrame(bytes)
	reader := protocol2.NewFrameReader(frame)

	s, err := reader.ReadInt64()
	assert.NoError(t, err)
	assert.Equal(t, number, s)
}

func TestFrameReader_ReadInt16(t *testing.T) {
	number := int16(1309)
	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, uint16(number))
	frame := buildFrame(bytes)
	reader := protocol2.NewFrameReader(frame)

	s, err := reader.ReadInt16()
	assert.NoError(t, err)
	assert.Equal(t, number, s)
}

func TestFrameReader_ReadByte(t *testing.T) {
	number := byte(13)
	frame := buildFrame([]byte{number})
	reader := protocol2.NewFrameReader(frame)

	s, err := reader.ReadByte()
	assert.NoError(t, err)
	assert.Equal(t, number, s)
}
