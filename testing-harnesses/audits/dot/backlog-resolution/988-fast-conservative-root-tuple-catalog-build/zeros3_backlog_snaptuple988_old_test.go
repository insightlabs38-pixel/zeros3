package main

import (
	"sort"
	"syscall"
	"unsafe"
)

type tupCat988 struct{ rows []snapshotRoot }
type tupTable988 struct {
	cat        *tupCat988
	id, bucket string
	fp         [32]byte
	raw        []snapshotRoot
	ids        []uint32
}

func (t *tupTable988) n() int {
	if t.cat != nil {
		return len(t.ids)
	}
	return len(t.raw)
}
func (t *tupTable988) root(i int) snapshotRoot {
	if t.cat == nil {
		return t.raw[i]
	}
	return t.cat.rows[t.ids[i]]
}
func rootsCost988(rows []snapshotRoot) int64 {
	type strRef struct {
		p *byte
		n int
	}
	seen := map[strRef]bool{}
	n := 64 * int64(cap(rows))
	for _, r := range rows {
		for _, v := range []string{r.key, r.uuid} {
			if len(v) > 0 {
				k := strRef{unsafe.StringData(v), len(v)}
				if !seen[k] {
					seen[k] = true
					n += int64(len(v))
				}
			}
		}
	}
	return n
}
func catCost988(c *tupCat988) int64 {
	if c == nil {
		return 0
	}
	return int64(unsafe.Sizeof(*c)) + rootsCost988(c.rows)
}
func tabCost988(t tupTable988) int64 {
	if t.cat == nil {
		return rootsCost988(t.raw)
	}
	return 4 * int64(cap(t.ids))
}
func promising988(sets []snapshotRootSet) bool {
	// Performance-only sampling guard. Correctness and native source
	// checks are unrelated; false negatives only choose raw representation.
	for i := 1; i < len(sets); i++ {
		if sets[i-1].bucket != sets[i].bucket {
			continue
		}
		a, b := sets[i-1].roots, sets[i].roots
		if len(a) == 0 || len(b) == 0 {
			continue
		}
		matches := 0
		for j := 0; j < min(24, len(b)); j++ {
			row := b[j*len(b)/min(24, len(b))]
			k := sort.Search(len(a), func(k int) bool { return a[k].key >= row.key })
			if k < len(a) && a[k] == row {
				matches++
				if matches >= 3 {
					return true
				}
			}
		}
	}
	return false
}
func compact988(sets []snapshotRootSet, gsize int) (out []tupTable988, groups, skipped int) {
	out = make([]tupTable988, len(sets))
	for at := 0; at < len(sets); at += gsize {
		end := min(len(sets), at+gsize)
		var raw int64
		n := 0
		for i := at; i < end; i++ {
			s := sets[i]
			out[i] = tupTable988{id: s.id, bucket: s.bucket, fp: s.fp, raw: s.roots}
			n += len(s.roots)
			raw += rootsCost988(s.roots)
		}
		if !promising988(sets[at:end]) {
			skipped++
			continue
		}
		c := &tupCat988{}
		rowIDs := map[snapshotRoot]uint32{}
		keys, uuids := map[string]string{}, map[string]string{}
		for i := at; i < end; i++ {
			for _, r := range sets[i].roots {
				if _, ok := rowIDs[r]; ok {
					continue
				}
				if v, ok := keys[r.key]; ok {
					r.key = v
				} else {
					keys[r.key] = r.key
				}
				if v, ok := uuids[r.uuid]; ok {
					r.uuid = v
				} else {
					uuids[r.uuid] = r.uuid
				}
				rowIDs[r] = uint32(len(c.rows))
				c.rows = append(c.rows, r)
			}
		}
		if catCost988(c)+4*int64(n) >= raw {
			continue
		}
		groups++
		for i := at; i < end; i++ {
			t := &out[i]
			t.cat = c
			t.raw = nil
			t.ids = make([]uint32, len(sets[i].roots))
			for j, r := range sets[i].roots {
				t.ids[j] = rowIDs[r]
			}
		}
	}
	return
}
func steps988(sets []snapshotRootSet, packed []tupTable988) []reachStep {
	n := 0
	for _, s := range sets {
		n += len(s.roots)
	}
	out := make([]reachStep, 0, n)
	for i, s := range sets {
		if packed == nil {
			for _, r := range s.roots {
				out = append(out, reachStep{kind: stepManifest, scope: scopeSnapshot, bucket: s.bucket, key: r.key, key2: s.id, uuid: r.uuid, sha: r.sha})
			}
		} else {
			p := &packed[i]
			for j := 0; j < p.n(); j++ {
				r := p.root(j)
				out = append(out, reachStep{kind: stepManifest, scope: scopeSnapshot, bucket: p.bucket, key: r.key, key2: p.id, uuid: r.uuid, sha: r.sha})
			}
		}
	}
	return out
}
func cpu988() int64 {
	var r syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &r)
	return r.Utime.Nano() + r.Stime.Nano()
}
