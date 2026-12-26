from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a[:100],s.count(a))
 s=s.replace(a,b)
sub('''type histPending struct {
	ck   string
	e    *historyVersionEntry
	list []*historyVersionEntry
}''','''type histPending struct {
	ck   string
	e    *historyVersionEntry
	list []*historyVersionEntry
	clockBad bool // decision captured while planning the group
}''')
sub('return &histPending{ck: ck, e: e, list: append(prior, e)}, nil','return &histPending{ck: ck, e: e, list: append(prior, e), clockBad: s.versionClockBadKey(ck)}, nil')
sub('''		// Recheck for transactions that construct the pending row directly,
		// and for a group that applied an intermediate empty history.
		if !s.versionClockBadKey(h.ck) && versionClockBad(h.list[:len(h.list)-1], h.e) {
			s.noteVersionClockBad(h.ck)
		}''','''		// The witness was captured before later speculative group edits
		// could reuse a pointer slice. An intermediate empty history may
		// have cleared the key, so restore a conservative witness here.
		if h.clockBad {
			s.noteVersionClockBad(h.ck)
		}''')
sub('''			prior, err := s.histFindCK(k.ck)
			s.mu.Unlock()''','''			prior, err := s.histFindCK(k.ck)
			clockBad := s.versionClockBadKey(k.ck)
			s.mu.Unlock()''')
sub('it.hist = &histPending{ck: k.ck, e: e, list: append(prior, e)}','it.hist = &histPending{ck: k.ck, e: e, list: append(prior, e), clockBad: clockBad || versionClockBad(prior,e)}')
sub('''type versionChange struct {
	ck      string''','''type versionChange struct {
	clockBad bool // witness captured before later group edits
	ck      string''')
sub('c := &versionChange{ck: nsKey(r.bucket, r.key), rows: rows}','c := &versionChange{ck: nsKey(r.bucket, r.key), rows: rows}\n\tc.clockBad = s.versionClockBadKey(c.ck)')
sub('''		c.rows, c.added = h.list, append(c.added, h.e)
		c.recs''','''		c.rows, c.added = h.list, append(c.added, h.e)
		c.clockBad = c.clockBad || h.clockBad
		c.recs''')
sub('''	for i, e := range c.added {
		if !s.versionClockBadKey(c.ck) && versionClockBad(c.rows[:len(c.rows)-len(c.added)+i], e) {
			s.noteVersionClockBad(c.ck)
		}
	}''','''	if c.clockBad {
		s.noteVersionClockBad(c.ck)
	}''')
p.write_text(s)
