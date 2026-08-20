package stream

import (
	"encoding/binary"
	"testing"
)

func TestStreamRejectsInvalidFrames(t *testing.T) {
	frames := []Frame{{Sequence: 1, Final: true, Payload: []byte("b")}, {Sequence: 0, Payload: []byte("a")}}
	if err := Validate(frames); err == nil {
		t.Fatal("expected sequence rejection")
	}
	assembler := &Assembler{}
	if err := assembler.Add(frames[0]); err == nil {
		t.Fatal("expected out-of-order rejection")
	}
	oversized := make([]byte, 13+MaxFrameLength+1)
	binary.BigEndian.PutUint64(oversized[:8], 0)
	binary.BigEndian.PutUint32(oversized[9:], uint32(MaxFrameLength+1))
	if _, err := Decode(oversized); err == nil {
		t.Fatal("expected oversized rejection")
	}
}
