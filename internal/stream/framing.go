package stream

import (
	"encoding/binary"
	"fmt"
)

type Frame struct {
	Sequence uint64
	Final    bool
	Payload  []byte
}

// MaxFrameLength bounds a single decoded frame so a malformed length header
// cannot force the assembler to allocate an unbounded buffer.
const MaxFrameLength = 1 << 20

func Encode(frame Frame) []byte {
	header := make([]byte, 13)
	binary.BigEndian.PutUint64(header[:8], frame.Sequence)
	if frame.Final {
		header[8] = 1
	}
	binary.BigEndian.PutUint32(header[9:], uint32(len(frame.Payload)))
	return append(header, frame.Payload...)
}
func Decode(data []byte) (Frame, error) {
	if len(data) < 13 {
		return Frame{}, fmt.Errorf("short frame")
	}
	length := int(binary.BigEndian.Uint32(data[9:]))
	if length < 0 || length > MaxFrameLength || len(data) != 13+length {
		return Frame{}, fmt.Errorf("frame length mismatch")
	}
	return Frame{Sequence: binary.BigEndian.Uint64(data[:8]), Final: data[8] == 1, Payload: append([]byte(nil), data[13:]...)}, nil
}
func Validate(frames []Frame) error {
	if len(frames) == 0 {
		return fmt.Errorf("no frames")
	}
	for i, frame := range frames {
		if frame.Sequence != uint64(i) {
			return fmt.Errorf("sequence %d", i)
		}
		if frame.Final != (i == len(frames)-1) {
			return fmt.Errorf("final marker %d", i)
		}
	}
	return nil
}
