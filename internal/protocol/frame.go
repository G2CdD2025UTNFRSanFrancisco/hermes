package protocol

import (
	"encoding/binary"
	"errors"
	"fmt"
)

const (
	HeaderSize     = 4
	MaxFrameSize   = 1024
	MaxPayloadSize = MaxFrameSize - HeaderSize
)

var InvalidFrame = errors.New("invalid frame")

type Frame []byte

func (f *Frame) Validate() error {
	if f == nil {
		return fmt.Errorf("received nil, %w", InvalidFrame)
	}
	if len(*f) < HeaderSize {
		return fmt.Errorf("header too short, %w", InvalidFrame)
	}
	payloadSize := f.Size()
	if payloadSize > MaxFrameSize-HeaderSize {
		return fmt.Errorf("payload too large, %w", InvalidFrame)
	}
	if len(*f) < HeaderSize+int(payloadSize) {
		return fmt.Errorf("truncated frame: expected %d bytes, got %d. %w", payloadSize, len(*f)-HeaderSize, InvalidFrame)
	}
	return nil
}

func (f *Frame) UID() byte {
	return (*f)[0]
}

func (f *Frame) Version() byte {
	return (*f)[1]
}

func (f *Frame) Size() int16 {
	return int16(binary.BigEndian.Uint16((*f)[2:]))
}

func (f *Frame) Payload() []byte {
	return (*f)[HeaderSize:]
}

func (f *Frame) String() string {
	return fmt.Sprintf("{%d, %d, %d}{%v}", f.UID(), f.Version(), f.Size(), f.Payload())
}

type FrameReader struct {
	offset uint
	frame  Frame
}

func NewFrameReader(frame Frame) *FrameReader {
	return &FrameReader{frame: frame, offset: 0}
}

func (f *FrameReader) ReadString() (string, error) {
	payload := f.frame.Payload()
	if int(f.offset)+2 > len(payload) {
		return "", fmt.Errorf("truncated string length")
	}
	length := binary.BigEndian.Uint16(payload[f.offset:])
	if int(length) > len(payload)-2 {
		return "", fmt.Errorf("invalid string, expected at least %d bytes, got %d", length, len(payload)-2)
	}
	start := f.offset + 2
	end := start + uint(length)
	str := string(payload[start:end])
	f.offset = end
	return str, nil
}

func (f *FrameReader) ReadInt16() (int16, error) {
	payload := f.frame.Payload()
	if int(f.offset)+2 > len(payload) {
		return 0, fmt.Errorf("truncated uint16")
	}
	n := binary.BigEndian.Uint16(payload[f.offset:])
	f.offset += 2
	return int16(n), nil
}

func (f *FrameReader) ReadByte() (byte, error) {
	payload := f.frame.Payload()
	if int(f.offset) >= len(payload) {
		return 0, fmt.Errorf("truncated byte")
	}
	b := payload[f.offset]
	f.offset += 1
	return b, nil
}

func (f *FrameReader) ReadInt64() (int64, error) {
	payload := f.frame.Payload()
	if int(f.offset)+8 > len(payload) {
		return 0, fmt.Errorf("truncated uint64")
	}
	n := binary.BigEndian.Uint64(payload[f.offset:])
	f.offset += 8
	return int64(n), nil
}

type FrameWriter struct {
	uid     byte
	payload []byte
	frame   Frame
}

func NewFrameWriter() *FrameWriter {
	return &FrameWriter{}
}

func (fw *FrameWriter) UID(uid byte) *FrameWriter {
	fw.uid = uid
	return fw
}

func (fw *FrameWriter) WriteString(s string) error {
	if len(fw.payload)+2+len(s) > MaxPayloadSize {
		return fmt.Errorf("max frame size exceeded")
	}
	length := make([]byte, 2)
	binary.BigEndian.PutUint16(length, uint16(len(s)))
	fw.payload = append(fw.payload, length...)
	fw.payload = append(fw.payload, []byte(s)...)
	return nil
}

func (fw *FrameWriter) WriteInt16(n int16) error {
	if len(fw.payload)+2 > MaxPayloadSize {
		return fmt.Errorf("max frame size exceeded")
	}
	var buf [2]byte
	binary.BigEndian.PutUint16(buf[:], uint16(n))
	fw.payload = append(fw.payload, buf[:]...)
	return nil
}

func (fw *FrameWriter) WriteByte(b byte) error {
	if len(fw.payload) >= MaxPayloadSize {
		return fmt.Errorf("max frame size exceeded")
	}
	fw.payload = append(fw.payload, b)
	return nil
}

func (fw *FrameWriter) WriteInt64(n int64) error {
	if len(fw.payload)+8 > MaxPayloadSize {
		return fmt.Errorf("max frame size exceeded")
	}
	var buf [8]byte
	binary.BigEndian.PutUint64(buf[:], uint64(n))
	fw.payload = append(fw.payload, buf[:]...)
	return nil
}

func (fw *FrameWriter) writeHeader() {
	fw.frame[0] = fw.uid
	fw.frame[1] = Version
	binary.BigEndian.PutUint16(fw.frame[2:], uint16(len(fw.payload)))
}

func (fw *FrameWriter) Write() (Frame, error) {
	if len(fw.payload) > MaxPayloadSize {
		return nil, fmt.Errorf("max frame size exceeded")
	}
	fw.frame = make(Frame, HeaderSize+len(fw.payload))
	fw.writeHeader()
	copy(fw.frame[HeaderSize:], fw.payload)
	return fw.frame, nil
}
