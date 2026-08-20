package stream

import "testing"

func TestRoundTripExactFrames(t *testing.T) {
	frames := []Frame{{Sequence: 0, Payload: []byte("ab")}, {Sequence: 1, Final: true, Payload: []byte("cd")}}
	assembler := &Assembler{}
	for _, frame := range frames {
		decoded, err := Decode(Encode(frame))
		if err != nil {
			t.Fatal(err)
		}
		if err := assembler.Add(decoded); err != nil {
			t.Fatal(err)
		}
	}
	if !assembler.Complete() || string(assembler.Bytes()) != "abcd" {
		t.Fatalf("frames=%+v bytes=%q", assembler.Frames(), assembler.Bytes())
	}
}
