package receipt

import "example.com/exportstream/internal/model"

type Aggregate struct {
	SnapshotID model.SnapshotID
	Total      int
	Accepted   int
	Rejected   int
}

func BuildAggregate(id model.SnapshotID, receipts []Receipt) Aggregate {
	aggregate := Aggregate{SnapshotID: id, Total: len(receipts)}
	for _, receipt := range receipts {
		if receipt.Accepted {
			aggregate.Accepted++
		} else {
			aggregate.Rejected++
		}
	}
	return aggregate
}
func (a Aggregate) Complete() bool { return a.Total > 0 && a.Accepted == a.Total }
