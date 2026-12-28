from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''	// manTier is a live manifest's tier after this mark.
	manTier := func(sha [32]byte) tier {'''
b='''	// For a large ordinary namespace replacement, the delta would read all
	// removed closures as well as new ones. A normal complete rebuild reads
	// the new live roots instead. Never change the explicit audit path, and
	// leave authority/representation, typed-root and placement graphs alone.
	if scan == nil && g.tiers == nil && len(g.bodies) == 0 && len(g.reps) == 0 &&
		len(dirty) == 0 && len(dirtyR) == 0 && res.VolumeRootCount == 0 && res.FileTreeRootCount == 0 &&
		graphPreferReplacementRebuild(g.mans.live, changes) {
		return res, "large manifest replacement"
	}
	// manTier is a live manifest's tier after this mark.
	manTier := func(sha [32]byte) tier {'''
assert s.count(a)==1;s=s.replace(a,b)
a='func (s *Store) graphMark(ep *maintEpoch, mk *maintMark, rep *MaintReport, scan *reachabilityResult)'
helper='''// graphPreferReplacementRebuild compares exact zero-crossing changes, not
// raw dirty-key logs (which can repeat and omit the number of retained roots).
// Use a conservative crossover: at least 1024 closures would disappear,
// and their number is at least half the next live unique manifest count.
// Both choices use the same full native live-set contract.
func graphPreferReplacementRebuild(old int, changes []graphChange) bool {
	if len(changes) < 1024 {
		return false
	}
	add, remove := 0, 0
	for _, ch := range changes {
		if ch.retier {
			continue
		}
		if ch.add {
			add++
		} else {
			remove++
		}
	}
	next := int64(old) + int64(add) - int64(remove)
	return remove >= 1024 && next >= 0 && int64(remove)*2 >= next
}

'''
assert s.count(a)==1;s=s.replace(a,helper+a)
p.write_text(s)
