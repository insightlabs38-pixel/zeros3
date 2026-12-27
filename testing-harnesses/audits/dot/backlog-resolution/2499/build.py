import pathlib,hashlib,difflib
p=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-base235/zeros3.go');b=base.read_bytes();assert hashlib.sha256(b).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69';s=b.decode();a=s
beg=s.index('\tif err := s.ownReady(); err != nil {',s.index('func (s *Store) recoveryState()'));end=s.index('\ttp, err := loadTierPolicy(s.root)',beg)
s=s[:beg]+'''\tset.Owners, err = s.recoveryOwners()
	if err != nil {
		return nil, err
	}
'''+s[end:]
anchor='func recoveryTierPolicy(p tierPolicy) (string, error) {'
assert s.count(anchor)==1
s=s.replace(anchor,'''// recoveryOwners captures only the owner settings a recovery plan records.
// Owners(false) also enumerates every unowned root and returns damaged owner
// records as a separate report field. A plan must not silently omit them.
func (s *Store) recoveryOwners() ([]RecoveryOwner, error) {
	w := &s.owners
	for attempt := 0; attempt < protMetaAttempts; attempt++ {
		if err := s.ownReady(); err != nil {
			return nil, err
		}
		w.idx.RLock()
		if !w.loaded || w.events.Load() != w.mine.Load() {
			w.idx.RUnlock()
			continue
		}
		if len(w.bad) != 0 {
			id := slices.Sorted(maps.Keys(w.bad))[0]
			err := w.bad[id]
			w.idx.RUnlock()
			return nil, fmt.Errorf("recovery: owner %s: %w", id, err)
		}
		var out []RecoveryOwner
		for _, o := range w.byID {
			r := RecoveryOwner{ID: o.rec.ID, Name: o.rec.Name, State: s.ownState(o)}
			for k := range o.rows {
				if k.kind == "bucket" {
					r.Buckets = append(r.Buckets, k.id)
				}
			}
			out = append(out, r)
		}
		// A direct root publication may advance events before its index
		// update; retry rather than certify an already superseded inventory.
		stable := w.events.Load() == w.mine.Load()
		w.idx.RUnlock()
		if !stable {
			continue
		}
		for i := range out {
			slices.Sort(out[i].Buckets)
		}
		slices.SortFunc(out, func(a, b RecoveryOwner) int { return strings.Compare(a.ID, b.ID) })
		return out, nil
	}
	return nil, errors.New("recovery: owner inventory changed while it was read")
}

'''+anchor)
(p/'native.patch').write_text(''.join(difflib.unified_diff(a.splitlines(True),s.splitlines(True),'a/zeros3.go','b/zeros3.go')))
