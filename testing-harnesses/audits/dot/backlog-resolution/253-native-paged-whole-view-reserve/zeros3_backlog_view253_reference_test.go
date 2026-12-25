package main

import (
	"encoding/binary"
	"fmt"
)

func (s *Store) listView253Measured(sm *servedManifest, from, to int64) (*servedManifest, error) {
	if sm.list == nil {
		return sm, nil
	}
	v := &servedManifest{man: sm.man, sha: sm.sha, base: sm.base, sums: sm.sums, ends: sm.ends}
	if from >= sm.base {
		return v, nil
	}
	v.base, v.sums, v.ends = -1, nil, nil
	// Whole-list materialization knows the number of rows before walking.
	// Keep larger trees on the incremental allocation path.
	if from == 0 && to >= sm.base && sm.list.rows <= 1<<16 {
		n := int(sm.list.rows)
		if to > sm.base {
			n += len(sm.ends)
		}
		v.sums, v.ends = make([]byte, 0, n*32), make([]int64, 0, n)
	}
	err := listWalk(sm.list, 0, from, to, s.listNodeServed, func(r *listRef, _, rows []byte, at int64, err error) {
		if err != nil || r.level != 0 {
			return
		}
		for ; len(rows) > 0 && at < to; rows = rows[manifestBinChunk:] {
			end := at + int64(binary.LittleEndian.Uint32(rows[32:]))
			if end > from {
				if v.base < 0 {
					v.base = at
				}
				v.sums, v.ends = append(v.sums, rows[:32]...), append(v.ends, end)
			}
			at = end
		}
	})
	if err != nil {
		return nil, manifestUnavailable(fmt.Errorf("manifest %s: %w", sm.man.ManifestUUID, err))
	}
	if to > sm.base {
		v.sums, v.ends = append(v.sums, sm.sums...), append(v.ends, sm.ends...)
	}
	return v, nil
}
