package main

func (s *Store) ma1321PlanHistoryRemoval(p journalPruneHistoryPayload) (apply func(), removed int, err error) {
	type change struct {
		ck     string
		kept   []*historyVersionEntry
		lo, hi int // offsets into frame-owned removed digest storage
	}
	var changes []change
	var digests [][32]byte
	pending := map[string][]*historyVersionEntry{} // a frame may name a key twice
	for _, e := range p.Entries {
		drop := make(map[string]bool, len(e.VersionIDs))
		for _, id := range e.VersionIDs {
			drop[id] = true
		}
		ck := nsKey(e.Bucket, e.Key)
		old, ok := pending[ck]
		if !ok {
			if old, err = s.histFindCK(ck); err != nil {
				return nil, 0, err
			}
		}
		kept := make([]*historyVersionEntry, 0, len(old))
		lo := len(digests)
		for _, h := range old {
			if drop[h.versionID] {
				removed++
				digests = append(digests, h.manifestSHA256)
				continue
			}
			kept = append(kept, h)
		}
		if len(kept) != len(old) {
			pending[ck] = kept
			changes = append(changes, change{ck, kept, lo, len(digests)})
		}
	}
	// A digest stays referenced while a kept row or the key's current root names it (a restore re-references
	// a retained row's manifest); a key's rows are its only possible references.
	for i := range changes {
		c := &changes[i]
		live := map[[32]byte]bool{}
		for _, h := range c.kept {
			live[h.manifestSHA256] = true
		}
		if cur, ferr := s.objFindCK(c.ck); ferr != nil {
			live[[32]byte{}] = true // unknown current root: retire nothing by name, purge wholesale
			digests[c.lo] = [32]byte{}
			c.hi = c.lo + 1
		} else if cur != nil {
			live[cur.manifestSHA256] = true
		}
		orig := digests[c.lo:c.hi]
		gone := orig[:0]
		for _, sha := range orig {
			if !live[sha] || sha == ([32]byte{}) {
				gone = append(gone, sha)
			}
		}
		c.hi = c.lo + len(gone)
	}
	return func() {
		for _, c := range changes {
			s.histSetCK(c.ck, c.kept)
			for _, sha := range digests[c.lo:c.hi] {
				s.retired.note(sha)
			}
		}
	}, removed, nil
}
