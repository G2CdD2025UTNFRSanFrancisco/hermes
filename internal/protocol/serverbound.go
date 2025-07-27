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

type ServerboundHeartbeatRequest struct {
	Timestamp time.Time
}

func (s *ServerboundHeartbeatRequest) UID() byte {
	return ServerboundHeartbeatUID
}

func (s *ServerboundHeartbeatRequest) Encode() (Frame, error) {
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

func (s *ServerboundHeartbeatRequest) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	nano, err := reader.ReadUint64()
	if err != nil {
		return err
	}
	s.Timestamp = time.Unix(0, int64(nano))
	return nil
}

/*
type ServerboundParkingSlotStatusUpdate struct {
	Status parking.Status
}

func (s *ServerboundParkingSlotStatusUpdate) Encode() (Frame, error) {
	writer := NewFrameWriter().UID(s.UID())
	if err := writer.WriteByte(byte(s.Status)); err != nil {
		return nil, err
	}
	frame, err := writer.Write()
	if err != nil {
		return nil, err
	}
	return frame, nil
}

func (s *ServerboundParkingSlotStatusUpdate) Decode(frame Frame) error {
	reader := NewFrameReader(frame)
	status, err := reader.ReadByte()
	if err != nil {
		return err
	}
	s.Status = parking.Status(status)
	return nil
}

func (s *ServerboundParkingSlotStatusUpdate) UID() byte {
	return ServerboundSlotStatusUpdateUID
}*/
