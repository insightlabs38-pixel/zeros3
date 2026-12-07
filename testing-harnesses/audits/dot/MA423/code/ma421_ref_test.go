package main

import (
	"encoding/binary"
	"fmt"
	"slices"
)

func ma421NormalizeOld(b []byte, im *exeImage) (*exeTables, error) {
	t := &exeTables{regions: im.regions, except: map[int64]bool{}, units: make(map[uint32]uint64, len(im.units)), hashes: im.units, unitOff: int64(len(b))}
	byVA := make(map[uint64]uint32, len(im.units))
	for _, u := range im.units {
		t.units[u.hash] = u.va
		byVA[u.va] = u.hash
	}
	for _, r := range im.regions {
		if !r.code {
			t.restart = append(t.restart, nil)
			if err := t.normPtrs(b[r.off:r.off+r.size], r, byVA); err != nil {
				return nil, err
			}
			continue
		}
		reg := slices.Clone(b[r.off : r.off+r.size]) // candidates are tested on original bytes, as the decoder sees them
		out := b[r.off : r.off+r.size]
		var spans [][2]int64 // rewritten instructions, region indexes [candidate, slot end)
		for i := int64(0); i < r.size; {
			slot, bias, ok := exeCandidate(reg, 0, i, r.size)
			if !ok {
				i++
				continue
			}
			raw := binary.LittleEndian.Uint32(reg[slot:])
			target := r.va + uint64(slot) + 4 + uint64(bias) + uint64(int64(int32(raw)))
			if h, ok := byVA[target]; ok {
				binary.LittleEndian.PutUint32(out[slot:], h)
				spans = append(spans, [2]int64{i, slot + 4})
				i = slot + 4
				continue
			}
			if _, clash := t.units[raw]; clash {
				if len(t.except) >= exeMaxExceptions {
					return nil, fmt.Errorf("%w: too many exceptions", errExe)
				}
				t.except[r.off+slot] = true
			}
			i++
		}
		t.restart = append(t.restart, exeRestarts(spans, r.size))
	}
	return t, nil
}
