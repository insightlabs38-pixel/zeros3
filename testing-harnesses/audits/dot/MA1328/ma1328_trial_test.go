package main

func (s *Store) ma1328PlanHistoryRemoval(p journalPruneHistoryPayload) (apply func(), removed int, err error) {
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
			kept, gone = historySplitPruneRows(old, drop)
		} else {
			kept, gone, err = s.historyFindAndSplitPrune(ck, drop)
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
		if sha, found, ferr := s.ma1328CurrentDigest(c.ck); ferr != nil {
			live[[32]byte{}] = true // unknown current root: retire nothing by name, purge wholesale
			c.gone = [][32]byte{{}}
		} else if found {
			live[sha] = true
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

// Scope: the existing key already belongs to a removal change.
func (s *Store) ma1328CurrentDigest(ck string) ([32]byte, bool, error) {
	ns := &s.ns
	if ns.damaged != nil {
		return [32]byte{}, false, ns.damaged
	}
	if e, ok := ns.objMut.find(ck); ok {
		if e == nil {
			return [32]byte{}, false, nil
		}
		return e.manifestSHA256, true, nil
	}
	if ns.objFrozen != nil {
		if e, ok := ns.objFrozen.find(ck); ok {
			if e == nil {
				return [32]byte{}, false, nil
			}
			return e.manifestSHA256, true, nil
		}
	}
	payload, ok, e := ns.obj.get(ck)
	if e != nil || !ok {
		return [32]byte{}, false, ns.fail(e)
	}
	var uuidScratch [36]byte
	_, sha, e := objectRoot(payload, uuidScratch[:0], ns.obj.g.strs)
	return sha, e == nil, ns.fail(e)
}
