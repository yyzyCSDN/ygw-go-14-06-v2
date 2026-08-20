package model

import "time"

type SnapshotID string
type LeaseID string
type OperationID string

type SnapshotState string

const (
	StateStaged    SnapshotState = "staged"
	StatePublished SnapshotState = "published"
	StateVerified  SnapshotState = "verified"
	StateRetained  SnapshotState = "retained"
	StateExpired   SnapshotState = "expired"
)

type Snapshot struct {
	ID        SnapshotID
	BatchID   string
	Chunks    []string
	Metadata  map[string]string
	State     SnapshotState
	CreatedAt time.Time
	Version   int
}

type Operation struct {
	ID         OperationID
	Kind       string
	SnapshotID SnapshotID
	Sequence   uint64
	Payload    map[string]string
	At         time.Time
}

type Lease struct {
	ID        LeaseID
	Owner     string
	Epoch     uint64
	ExpiresAt time.Time
	Released  bool
}

type VerificationReceipt struct {
	SnapshotID SnapshotID
	Digest     string
	VerifiedAt time.Time
	Checks     int
	Version    int
}

func (s Snapshot) Clone() Snapshot {
	copyOf := s
	copyOf.Chunks = append([]string(nil), s.Chunks...)
	copyOf.Metadata = make(map[string]string, len(s.Metadata))
	for key, value := range s.Metadata {
		copyOf.Metadata[key] = value
	}
	return copyOf
}

func (o Operation) Clone() Operation {
	copyOf := o
	copyOf.Payload = make(map[string]string, len(o.Payload))
	for key, value := range o.Payload {
		copyOf.Payload[key] = value
	}
	return copyOf
}
