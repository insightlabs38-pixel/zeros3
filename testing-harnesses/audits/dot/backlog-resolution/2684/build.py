from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
def rep(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
rep('markMemo atomic.Pointer[markMemo]\n\tmarkPass', 'markMemo atomic.Pointer[markMemo]\n\tmarkMemoFence sync.Mutex // serializes prune invalidation with memo publication\n\tmarkMemoPrune atomic.Uint64\n\tmarkPass')
rep('rot    int\n\treused atomic.Int64','rot    int\n\tpruneStamp uint64\n\treused atomic.Int64')
rep('u := &markMemoUse{rot: rot, slice: byte(s.markPass % uint64(rot))}', 'u := &markMemoUse{rot: rot, slice: byte(s.markPass % uint64(rot)), pruneStamp: s.markMemoPrune.Load()}')
rep('''	rr.ManifestsReused = int(u.reused.Load())
	if rr.OK() {
		s.markMemo.Store(u.next)
	} else {
		s.markMemo.Store(nil)
	}''','''	rr.ManifestsReused = int(u.reused.Load())
	s.markMemoFence.Lock()
	defer s.markMemoFence.Unlock()
	if !rr.OK() {
		s.markMemo.Store(nil)
	} else if u.pruneStamp == s.markMemoPrune.Load() {
		s.markMemo.Store(u.next)
	}
	// If a prune ran since the mark's captured roots, leave the already
	// filtered previous memo in place. Do not re-publish retired closures
	// from the mark's older view; the next scan collects fresh verdicts.''')
rep('''func (s *Store) markMemoForget(versions []historyPruneVersion) {
	for {''','''func (s *Store) markMemoForget(versions []historyPruneVersion) {
	if len(versions) == 0 {
		return
	}
	s.markMemoFence.Lock()
	defer s.markMemoFence.Unlock()
	s.markMemoPrune.Add(1)
	for {''')
rep('''	// The mark, captured at T0.
	objs''','''	// The mark, captured at T0.
	memoPruneStamp uint64 // a prune after capture must not republish old closures
	objs''')
rep('''	ep.objs, ep.hist, ep.release = objs, hist, func() { relObjs(); relHist() }
	ep.cap''','''	ep.objs, ep.hist, ep.release = objs, hist, func() { relObjs(); relHist() }
	ep.memoPruneStamp = s.markMemoPrune.Load()
	ep.cap''')
rep('''		memo := s.markMemoFor(opt)
		rr, err := s.reachabilityScanOpts''','''		memo := s.markMemoFor(opt)
		if memo != nil {
			memo.pruneStamp = ep.memoPruneStamp
		}
		rr, err := s.reachabilityScanOpts''')
p.write_text(s)
