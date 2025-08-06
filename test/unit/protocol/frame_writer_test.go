package protocol

import (
	"encoding/binary"
	protocol2 "estacionamiento-backend/internal/domain/protocol"
	"github.com/stretchr/testify/assert"
	"testing"
)

const (
	UID byte = 0x00
)

func TestFrameWriter_WriteString(t *testing.T) {
	str := "Hello World"
	bytes := []byte(str)
	writer := protocol2.NewFrameWriter().UID(UID)

	if err := writer.WriteString(str); err != nil {
		t.Errorf("Failed to write frame string to writer, error: %s", err)
	}
	frame, err := writer.Write()
	if err != nil {
		t.Errorf("Failed to write frame %v", err)
	}

	assert.Equal(t, frame.UID(), UID)
	assert.Equal(t, frame.Version(), protocol2.Version)
	assert.Equal(t, int(frame.Size()), len(str)+2)
	payload := frame.Payload()
	n := binary.BigEndian.Uint16(payload)
	assert.Equal(t, int(n), len(str))
	assert.Equal(t, bytes, payload[2:])
}

func TestFrameWriter_WriteInt16(t *testing.T) {
	writer := protocol2.NewFrameWriter().UID(UID)
	n := int16(1309)
	bytes := make([]byte, 2)
	binary.BigEndian.PutUint16(bytes, uint16(n))

	if err := writer.WriteInt16(n); err != nil {
		t.Errorf("Failed to write frame int16 to writer, error: %s", err)
	}
	frame, err := writer.Write()
	if err != nil {
		t.Errorf("Failed to write frame %v", err)
	}

	assert.Equal(t, UID, frame.UID())
	assert.Equal(t, protocol2.Version, frame.Version())
	assert.Equal(t, int16(2), frame.Size())
	payload := frame.Payload()
	assert.Equal(t, bytes, payload)
}

func TestFrameWriter_WriteInt64(t *testing.T) {
	writer := protocol2.NewFrameWriter().UID(UID)
	n := int64(13092004)
	bytes := make([]byte, 8)
	binary.BigEndian.PutUint64(bytes, uint64(n))

	if err := writer.WriteInt64(n); err != nil {
		t.Errorf("Failed to write frame int32 to writer, error: %s", err)
	}
	frame, err := writer.Write()
	if err != nil {
		t.Errorf("Failed to write frame %v", err)
	}
	assert.Equal(t, UID, frame.UID())
	assert.Equal(t, protocol2.Version, frame.Version())
	assert.Equal(t, int16(8), frame.Size())
	payload := frame.Payload()
	assert.Equal(t, bytes, payload)
}

func TestFrameWriter_WriteByte(t *testing.T) {
	writer := protocol2.NewFrameWriter().UID(UID)
	n := byte(13)

	if err := writer.WriteByte(n); err != nil {
		t.Errorf("Failed to write frame byte to writer, error: %s", err)
	}
	frame, err := writer.Write()
	if err != nil {
		t.Errorf("Failed to write frame %v", err)
	}
	assert.Equal(t, UID, frame.UID())
	assert.Equal(t, protocol2.Version, frame.Version())
	assert.Equal(t, int16(1), frame.Size())
	payload := frame.Payload()
	assert.Equal(t, []byte{n}, payload)
}
