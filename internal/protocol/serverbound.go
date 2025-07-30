package protocol

import (
	"time"
)

type ServerboundHandshake struct {
	Timestamp time.Time
}

func (s *ServerboundHandshake) UID() byte {
	return ServerboundHandshakeUID
}

func (s *ServerboundHandshake) Encode() (Frame, error) {
	writer := NewFrameWriter().UID(s.UID())
	if err := writer.WriteUint64(uint64(s.Timestamp.UnixNano())); err != nil {
		return nil, err
	}
	frame, err := writer.Write()
	if err != nil {
		return nil, err
	}
	return frame, nil
}

func (s *ServerboundHandshake) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	timestamp, err := reader.ReadUint64()
	if err != nil {
		return err
	}
	s.Timestamp = time.Unix(0, int64(timestamp))
	return nil
}

type ServerboundAuthenticationRequest struct {
	ClientUID string
	Token     string
}

func (s *ServerboundAuthenticationRequest) UID() byte {
	return ServerboundAuthenticationRequestUID
}

func (s *ServerboundAuthenticationRequest) Encode() (frame Frame, err error) {
	writer := NewFrameWriter().UID(s.UID())
	if err := writer.WriteString(s.ClientUID); err != nil {
		return nil, err
	}
	if err := writer.WriteString(s.Token); err != nil {
		return nil, err
	}
	frame, err = writer.Write()
	if err != nil {
		return nil, err
	}
	return frame, nil
}

func (s *ServerboundAuthenticationRequest) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	clientUID, err := reader.ReadString()
	if err != nil {
		return err
	}
	s.ClientUID = clientUID
	token, err := reader.ReadString()
	if err != nil {
		return err
	}
	s.Token = token
	return nil
}

type ServerboundHeartbeat struct {
	Status    byte
	Timestamp time.Time
}

func (s *ServerboundHeartbeat) UID() byte {
	return ServerboundHeartbeatUID
}

func (s *ServerboundHeartbeat) Encode() (Frame, error) {
	writer := NewFrameWriter().UID(s.UID())
	if err := writer.WriteByte(s.Status); err != nil {
		return nil, err
	}
	if err := writer.WriteUint64(uint64(s.Timestamp.UnixNano())); err != nil {
		return nil, err
	}
	frame, err := writer.Write()
	if err != nil {
		return nil, err
	}
	return frame, nil
}

func (s *ServerboundHeartbeat) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	status, err := reader.ReadByte()
	if err != nil {
		return err
	}
	nano, err := reader.ReadUint64()
	if err != nil {
		return err
	}
	s.Status = status
	s.Timestamp = time.Unix(0, int64(nano))
	return nil
}

type ServerboundSlotStatusUpdate struct {
	Status byte
}

func (s *ServerboundSlotStatusUpdate) Encode() (Frame, error) {
	writer := NewFrameWriter().UID(s.UID())
	if err := writer.WriteByte(s.Status); err != nil {
		return nil, err
	}
	frame, err := writer.Write()
	if err != nil {
		return nil, err
	}
	return frame, nil
}

func (s *ServerboundSlotStatusUpdate) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	status, err := reader.ReadByte()
	if err != nil {
		return err
	}
	s.Status = status
	return nil
}

func (s *ServerboundSlotStatusUpdate) UID() byte {
	return ServerboundSlotStatusUpdateUID
}
