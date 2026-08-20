package manifest

import (
	"github.com/google/go-cmp/cmp"
)

func Diff(left, right Document) string { return cmp.Diff(left, right) }
