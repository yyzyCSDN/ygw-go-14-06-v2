package stream

import "bytes"

type Assembler struct{ frames []Frame }

func (a *Assembler) Add(frame Frame) error {
	a.frames = append(a.frames, frame)
	return nil
}
func (a *Assembler) Complete() bool {
	return len(a.frames) > 0
}
func (a *Assembler) Bytes() []byte {
	var output bytes.Buffer
	for _, frame := range a.frames {
		output.Write(frame.Payload)
	}
	return output.Bytes()
}
func (a *Assembler) Frames() []Frame { return a.frames }
