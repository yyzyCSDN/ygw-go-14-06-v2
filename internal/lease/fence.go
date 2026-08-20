package lease

import (
	"example.com/exportstream/internal/model"
	"fmt"
)

func Require(owner string, current model.Lease, expectedEpoch uint64) error {
	if owner == "" || current.Owner != owner || current.Epoch != expectedEpoch || current.Released {
		return fmt.Errorf("%w: owner=%s", model.ErrLeaseConflict, owner)
	}
	return nil
}
