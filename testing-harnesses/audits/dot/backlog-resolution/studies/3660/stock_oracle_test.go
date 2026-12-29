package main

import "fmt"

func (s *Store) stockVolChanges3660(a, b *VolumeReader, off int64, limit int) (out []VolumeRange, next int64, err error) {
	defer s.beginRead()()
	out = []VolumeRange{}
	if a.root.commit == b.root.commit {
		return out, 0, nil
	}
	geo, end := b.root.geo, max(a.root.Size, b.root.Size)
	if a.root.geo != geo { // a volume keeps its own
		return nil, 0, fmt.Errorf("%w: volumes of different geometry cannot be compared by their maps", errVolumeConflict)
	}

	// Candidates: block ranges below nodes that differ, and the rows of runs that the generations do not share.
	var cand []VolumeRange
	add := func(b0, n uint64) {
		if n > 0 {
			cand = append(cand, VolumeRange{int64(b0), int64(min(n, uint64(1)<<50))})
		}
	}
	var walk func(x, y volRef, base uint64) error
	walk = func(x, y volRef, base uint64) error {
		if x == y {
			return nil
		}
		if x.n > 0 && y.n > 0 && x.level == y.level {
			m, err := s.volNode(x, geo)
			if err != nil {
				return err
			}
			n, err := s.volNode(y, geo)
			if err != nil {
				return err
			}
			if !m.leaf && !n.leaf {
				cs := geo.span(n.level - 1)
				for i, j := 0, 0; i < len(m.kids) || j < len(n.kids); {
					var p, q volRef
					slot := 1 << 30
					if i < len(m.kids) {
						slot = int(m.kids[i].slot)
					}
					if j < len(n.kids) {
						slot = min(slot, int(n.kids[j].slot))
					}
					if i < len(m.kids) && int(m.kids[i].slot) == slot {
						p = m.kids[i].ref
						i++
					}
					if j < len(n.kids) && int(n.kids[j].slot) == slot {
						q = n.kids[j].ref
						j++
					}
					if err := walk(p, q, base+uint64(slot)*cs); err != nil {
						return err
					}
				}
				return nil
			}
		}
		add(base, max(geo.span(int(x.level)), geo.span(int(y.level))))
		return nil
	}
	if err := walk(a.root.tree, b.root.tree, 0); err != nil {
		return nil, 0, err
	}
	same := 0
	for same < min(len(a.root.runs), len(b.root.runs)) && a.root.runs[same] == b.root.runs[same] {
		same++
	}
	for _, v := range []*volView{&a.view, &b.view} {
		for _, run := range v.runs[same:] {
			for _, r := range run {
				add(r.start, r.n)
			}
		}
	}
	cand = imgUnion(cand, nil)

	emit := func(b0, b1 uint64) {
		if lo, hi := max(int64(b0)<<geo.blockLog, off), min(int64(b1)<<geo.blockLog, end); lo < hi {
			out = imgAddRange(out, lo, hi-lo)
		}
	}
	page := func() ([]VolumeRange, int64, error) {
		if lo := max(min(a.root.Size, b.root.Size), off); lo < end { // of two sizes
			out = imgUnion(out, []VolumeRange{{lo, end - lo}})
		}
		if limit > 0 && len(out) > limit {
			return out[:limit], out[limit].Off, nil
		}
		return out, 0, nil
	}
	const window = 1 << 14
	for _, c := range cand {
		p, q := max(uint64(c.Off), uint64(off)>>geo.blockLog), min(uint64(c.Off+c.Len), geo.blocks(end))
		for p < q {
			if limit > 0 && len(out) > limit {
				return page()
			}
			// To the first block that either allocates.
			x, okx, err := a.view.next(p)
			if err != nil {
				return nil, 0, err
			}
			y, oky, err := b.view.next(p)
			if err != nil {
				return nil, 0, err
			}
			if !okx && !oky {
				break
			}
			if !okx || oky && y < x {
				x = y
			}
			if p = max(p, x); p >= q {
				break
			}
			hi := min(p+window, q)
			ra, err := a.view.rows(p, hi)
			if err != nil {
				return nil, 0, err
			}
			rb, err := b.view.rows(p, hi)
			if err != nil {
				return nil, 0, err
			}
			volRowsDiffer(ra, rb, p, hi, emit)
			p = hi
		}
	}
	return page()
}
