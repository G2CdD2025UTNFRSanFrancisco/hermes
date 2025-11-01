package domain

import (
	domain "estacionamiento-backend/internal/domain/device"
	"time"
)

type ClientboundHandshake struct {
	Timestamp time.Time
	NextStage domain.Stage
}

func (c *ClientboundHandshake) UID() byte {
	return ClientboundHandshakeUID
}

func (c *ClientboundHandshake) Encode() (frame Frame, err error) {
	writer := NewFrameWriter().UID(c.UID())
	if err := writer.WriteInt64(c.Timestamp.UnixNano()); err != nil {
		return nil, err
	}
	if err := writer.WriteByte(byte(c.NextStage)); err != nil {
		return nil, err
	}
	frame, err = writer.Write()
	if err != nil {
		return nil, err
	}
	return frame, nil
}

func (c *ClientboundHandshake) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	timestamp, err := reader.ReadInt64()
	nextStage, err := reader.ReadByte()
	if err != nil {
		return err
	}
	c.Timestamp = time.Unix(0, timestamp)
	c.NextStage = domain.Stage(nextStage)
	return nil
}

type AuthenticationResult byte

const (
	SUCCESS AuthenticationResult = iota
	FAILURE
)

type ClientboundAuthenticationResponse struct {
	Result AuthenticationResult
}

func (c *ClientboundAuthenticationResponse) UID() byte {
	return ClientboundAuthenticationResponseUID
}

func (c *ClientboundAuthenticationResponse) Encode() (frame Frame, err error) {
	writer := NewFrameWriter().UID(c.UID())
	if err := writer.WriteByte(byte(c.Result)); err != nil {
		return nil, err
	}
	frame, err = writer.Write()
	if err != nil {
		return nil, err
	}
	return frame, nil
}

func (c *ClientboundAuthenticationResponse) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	result, err := reader.ReadByte()
	if err != nil {
		return err
	}
	c.Result = AuthenticationResult(result)
	return nil
}

type ClientboundHeartbeatAck struct {
	Timestamp time.Time
}

func (c *ClientboundHeartbeatAck) UID() byte {
	return ClientboundHeartbeatAckUID
}

func (c *ClientboundHeartbeatAck) Encode() (Frame, error) {
	writer := NewFrameWriter().UID(c.UID())
	if err := writer.WriteInt64(c.Timestamp.UnixNano()); err != nil {
		return nil, err
	}
	return writer.Write()
}

func (c *ClientboundHeartbeatAck) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	timestamp, err := reader.ReadInt64()
	if err != nil {
		return err
	}
	c.Timestamp = time.Unix(0, timestamp)
	return nil
}
