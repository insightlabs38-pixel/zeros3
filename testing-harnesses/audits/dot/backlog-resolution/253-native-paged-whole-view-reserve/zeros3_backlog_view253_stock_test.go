package main

import (
	"encoding/binary"
	"fmt"
)

func (s *Store) listView253Stock(sm *servedManifest, from, to int64) (*servedManifest, error) {
	if sm.list == nil {
		return sm, nil
	}
	v := &servedManifest{man: sm.man, sha: sm.sha, base: sm.base, sums: sm.sums, ends: sm.ends}
	if from >= sm.base {
		return v, nil
	}
	v.base, v.sums, v.ends = -1, nil, nil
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
