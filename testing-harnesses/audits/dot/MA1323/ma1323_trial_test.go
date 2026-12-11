package main

func (s *Store) ma1323PlanHistoryRemoval(p journalPruneHistoryPayload) (apply func(), removed int, err error) {
	type change struct {
		ck   string
		kept []*historyVersionEntry
		gone [][32]byte // manifest digests of the removed rows (DF50 precise purge)
	}
	var changes []change
	pending := map[string][]*historyVersionEntry{} // a frame may name a key twice
	for _, e := range p.Entries {
		drop := make(map[string]bool, len(e.VersionIDs))
		for _, id := range e.VersionIDs {
			drop[id] = true
		}
		ck := nsKey(e.Bucket, e.Key)
		old, ok := pending[ck]
		var kept []*historyVersionEntry
		var gone [][32]byte
		if ok {
			kept, gone = ma1323SplitRows(old, drop)
		} else {
			kept, gone, err = s.ma1323FindAndSplit(ck, drop)
			if err != nil {
				return nil, 0, err
			}
		}
		if len(gone) != 0 {
			removed += len(gone)
			pending[ck] = kept
			changes = append(changes, change{ck, kept, gone})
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
			c.gone = [][32]byte{{}}
		} else if cur != nil {
			live[cur.manifestSHA256] = true
		}
		gone := c.gone[:0]
		for _, sha := range c.gone {
			if !live[sha] || sha == ([32]byte{}) {
				gone = append(gone, sha)
			}
		}
		c.gone = gone
	}
	return func() {
		for _, c := range changes {
			s.histSetCK(c.ck, c.kept)
			for _, sha := range c.gone {
				s.retired.note(sha)
			}
		}
	}, removed, nil
}

func ma1323SplitRows(old []*historyVersionEntry, drop map[string]bool) ([]*historyVersionEntry, [][32]byte) {
	kept := make([]*historyVersionEntry, 0, len(old))
	var gone [][32]byte
	for _, h := range old {
		if drop[h.versionID] {
			gone = append(gone, h.manifestSHA256)
		} else {
			kept = append(kept, h)
		}
	}
	return kept, gone
}

func (s *Store) ma1323FindAndSplit(ck string, drop map[string]bool) ([]*historyVersionEntry, [][32]byte, error) {
	ns := &s.ns
	if ns.damaged != nil {
		return nil, nil, ns.damaged
	}
	if l, ok := ns.histMut.find(ck); ok {
		k, g := ma1323SplitRows(l, drop)
		return k, g, nil
	}
	if ns.histFrozen != nil {
		if l, ok := ns.histFrozen.find(ck); ok {
			k, g := ma1323SplitRows(l, drop)
			return k, g, nil
		}
	}
	payload, ok, e := ns.hist.get(ck)
	if e != nil || !ok {
		return nil, nil, ns.fail(e)
	}
	cursor, e := newNSHistoryCursor(payload, ns.hist.g.strs)
	if e != nil {
		return nil, nil, ns.fail(e)
	}
	// Missing selected IDs only make the survivor slice grow. Read
	// and validate every original row, including rows not retained.
	kept := make([]*historyVersionEntry, 0, max(0, cursor.total-len(drop)))
	var gone [][32]byte
	for cursor.left != 0 {
		var w nsHistoryWire
		if e := cursor.next(&w); e != nil {
			return nil, nil, ns.fail(e)
		}
		// Compare the same decoded text as historyVersionEntry.versionID.
		// No canonicalization of the caller's ID aliases is introduced.
		id := w.id
		var tmp [36]byte
		if w.binaryID() {
			id = nsAppendUUID(tmp[:0], id)
		}
		if drop[string(id)] {
			var sha [32]byte
			copy(sha[:], w.digest)
			gone = append(gone, sha)
		} else {
			kept = append(kept, w.reify())
		}
	}
	return kept, gone, nil
}
