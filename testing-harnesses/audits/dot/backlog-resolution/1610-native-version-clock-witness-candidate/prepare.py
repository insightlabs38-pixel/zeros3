from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a))
 s=s.replace(a,b)
sub('anyVersions                   atomic.Bool      // section 16zs: a bucket keeps versions, or did','anyVersions                   atomic.Bool      // section 16zs: a bucket keeps versions, or did\n\tversionClockUnsafe            map[string]struct{} // sparse clock-anomaly keys, guarded by mu')
sub('func (g *nsGen) decodeHistory(payload []byte) ([]*historyVersionEntry, error) {\n\tr :=', '''func (g *nsGen) decodeHistory(payload []byte) ([]*historyVersionEntry, error) {
	return g.decodeHistoryClock(payload, nil)
}

// An optional clock witness is reconstructed from persisted rows as they are
// decoded. This adds no format or per-row metadata.
func (g *nsGen) decodeHistoryClock(payload []byte, unsafe *bool) ([]*historyVersionEntry, error) {
	r :=''')
sub('''		out = append(out, v)
	}
	if len(r.b) != 0 {
		return nil, errNSCorrupt
	}
	return out, nil
}

// skipRef''','''		if unsafe != nil && !*unsafe && versionClockBad(out, v) {
			*unsafe = true
		}
		out = append(out, v)
	}
	if len(r.b) != 0 {
		return nil, errNSCorrupt
	}
	return out, nil
}

// skipRef''')
sub('''	l, err := s.ns.hist.g.decodeHistory(payload)
	return l, s.ns.fail(err)''','''	unsafe := s.versionClockBadKey(ck)
	l, err := s.ns.hist.g.decodeHistoryClock(payload, &unsafe)
	if err == nil && unsafe {
		s.noteVersionClockBad(ck)
	}
	return l, s.ns.fail(err)''')
sub('''func (s *Store) histSet(bucket, key string, list []*historyVersionEntry) {
	s.histSetCK(nsKey(bucket, key), list)
}''','''func (s *Store) histSet(bucket, key string, list []*historyVersionEntry) {
	ck := nsKey(bucket, key)
	for i, v := range list {
		if versionClockBad(list[:i], v) {
			s.noteVersionClockBad(ck)
			break
		}
	}
	s.histSetCK(ck, list)
}''')
sub('''func (s *Store) histSetCK(ck string, list []*historyVersionEntry) {
	s.ns.histMut.set''','''func (s *Store) histSetCK(ck string, list []*historyVersionEntry) {
	if len(list) == 0 {
		delete(s.versionClockUnsafe, ck)
	}
	s.ns.histMut.set''')
sub('''	// Appending may write past the end of a list readers share; they never read''','''	// A prepared group can consult this row before durability. Mark the
	// exceptional key conservatively, including a group that later aborts.
	if !s.versionClockBadKey(ck) && versionClockBad(prior, e) {
		s.noteVersionClockBad(ck)
	}
	// Appending may write past the end of a list readers share; they never read''')
sub('''		h.e.seq = seq
		s.histSetCK(h.ck, h.list)''','''		h.e.seq = seq
		// Recheck for transactions that construct the pending row directly,
		// and for a group that applied an intermediate empty history.
		if !s.versionClockBadKey(h.ck) && versionClockBad(h.list[:len(h.list)-1], h.e) {
			s.noteVersionClockBad(h.ck)
		}
		s.histSetCK(h.ck, h.list)''')
sub('keepVersionID(prev, prior)','keepVersionID(prev, prior, s.versionClockBadKey(ck))')
sub('''func keepVersionID(p *journalArchivedVersionPayload, rows []*historyVersionEntry) {
	if versionIndex(rows, p.ManifestUUID, false) < 0 {''','''func keepVersionID(p *journalArchivedVersionPayload, rows []*historyVersionEntry, unsafe bool) {
	if versionIndex(rows, p.ManifestUUID, unsafe) < 0 {''')
sub('''		keepVersionID(p, rows)
	}
	return p, nil''','''		keepVersionID(p, rows, s.versionClockBadKey(nsKey(b.name, key)))
	}
	return p, nil''')
sub('keepVersionID(p, c.rows)','keepVersionID(p, c.rows, s.versionClockBadKey(c.ck))')
sub('versionIndex(rows, r.version, !isCur)','versionIndex(rows, r.version, !isCur || s.versionClockBadKey(c.ck))')
sub('''	s.histSetCK(c.ck, c.rows)
	if len(c.gone) > 0 {''','''	for i, e := range c.added {
		if !s.versionClockBadKey(c.ck) && versionClockBad(c.rows[:len(c.rows)-len(c.added)+i], e) {
			s.noteVersionClockBad(c.ck)
		}
	}
	s.histSetCK(c.ck, c.rows)
	if len(c.gone) > 0 {''')
sub('''// versionIndex finds a row by its ID, -1 without one.''','''// versionClockBad detects both assumptions of the hinted search: monotone
// archive milliseconds and a visible version archived no earlier than its
// ID's mint time (including the existing ten millisecond tolerance). Hidden
// rows affect ordering but cannot match a visible manifest ID.
func versionClockBad(prior []*historyVersionEntry, e *historyVersionEntry) bool {
	at := e.archivedAt.UnixMilli()
	return len(prior) > 0 && prior[len(prior)-1].archivedAt.UnixMilli() > at ||
		versionShown(e) && at < versionMinted(e.versionID)-10
}

// Held: mu. No allocation for a history with a valid clock witness.
func (s *Store) versionClockBadKey(ck string) bool {
	_, bad := s.versionClockUnsafe[ck]
	return bad
}

func (s *Store) noteVersionClockBad(ck string) {
	if s.versionClockUnsafe == nil {
		s.versionClockUnsafe = make(map[string]struct{})
	}
	s.versionClockUnsafe[ck] = struct{}{}
}

// versionIndex finds a row by its ID, -1 without one.''')
p.write_text(s)
