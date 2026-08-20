package journal

import "example.com/exportstream/internal/model"

type Batch struct {
	log        *Log
	operations []model.Operation
}

func (l *Log) Begin() *Batch                   { return &Batch{log: l} }
func (b *Batch) Add(operation model.Operation) { b.operations = append(b.operations, operation) }
func (b *Batch) Commit() ([]model.Operation, error) {
	result := make([]model.Operation, 0, len(b.operations))
	for _, operation := range b.operations {
		applied, err := b.log.Append(operation)
		if err != nil {
			return nil, err
		}
		result = append(result, applied)
	}
	return result, nil
}
