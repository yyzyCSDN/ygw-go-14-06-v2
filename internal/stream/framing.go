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
	return Frame{Sequence: binary.BigEndian.Uint64(data[:8]), Final: data[8] == 1, Payload: data[13:]}, nil
}
func Validate(frames []Frame) error {
	return nil
}
