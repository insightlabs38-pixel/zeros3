package ma718

import (
	"slices"
	"strings"
)

const nsBlockMax = 256

type nsKV[V any] struct {
	k string
	v V
}

// nsOverlay is a sorted set of keyed values in blocks of at most nsBlockMax,
// so an insert moves a block rather than the whole set. Blocks are never empty.
//
// snapshot hands out the blocks without copying them; the overlay then treats
// them as shared and copies on write: the block list once per snapshot, and a
// block the first time it changes after one (bgen[i] < epoch means shared).
type nsOverlay[V any] struct {
	blocks [][]nsKV[V]
	n      int
	m      map[string]V // bulk-load mode (replay): unordered until seal
	bgen   []uint64     // per block: the epoch in which this overlay last copied it
	lgen   uint64       // the epoch in which the block list was last copied
	epoch  uint64       // incremented by every snapshot
}

func newBulkOverlay[V any]() *nsOverlay[V] { return &nsOverlay[V]{m: map[string]V{}} }

// seal turns a bulk-load overlay into sorted blocks.
func (o *nsOverlay[V]) seal() {
	if o.m == nil {
		return
	}
	kv := make([]nsKV[V], 0, len(o.m))
	for k, v := range o.m {
		kv = append(kv, nsKV[V]{k, v})
	}
	slices.SortFunc(kv, func(a, b nsKV[V]) int { return strings.Compare(a.k, b.k) })
	const fill = nsBlockMax * 3 / 4
	o.blocks = nil
	for len(kv) > 0 {
		n := min(fill, len(kv))
		o.blocks = append(o.blocks, slices.Clone(kv[:n]))
		kv = kv[n:]
	}
	o.n, o.m = len(o.m), nil
	o.lgen, o.bgen = o.epoch, make([]uint64, len(o.blocks))
	for i := range o.bgen {
		o.bgen[i] = o.epoch
	}
}

// snapshot returns the current blocks, immutable from now on for the caller.
func (o *nsOverlay[V]) snapshot() [][]nsKV[V] {
	o.seal()
	o.epoch++
	return o.blocks
}
