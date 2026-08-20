package stream

import "bytes"

type Assembler struct{ frames []Frame }

func (a *Assembler) Add(frame Frame) error {
	next := uint64(len(a.frames))
	if frame.Sequence != next {
		return Validate(append(a.frames, frame))
	}
	a.frames = append(a.frames, Frame{Sequence: frame.Sequence, Final: frame.Final, Payload: append([]byte(nil), frame.Payload...)})
	return nil
}
func (a *Assembler) Complete() bool {
	return Validate(a.frames) == nil && len(a.frames) > 0 && a.frames[len(a.frames)-1].Final
}
func (a *Assembler) Bytes() []byte {
	var output bytes.Buffer
	for _, frame := range a.frames {
		output.Write(frame.Payload)
	}
	return output.Bytes()
}
func (a *Assembler) Frames() []Frame { return append([]Frame(nil), a.frames...) }
