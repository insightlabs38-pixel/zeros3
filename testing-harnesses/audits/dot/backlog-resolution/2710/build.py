from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a='''	// DF82: the record change log, taken before any record is read (a later change is in the next log).
	dirty, over := s.authTakeDirty()'''
b='''	// A very large ordinary namespace rewrite can be cheaper to rebuild
	// before reading any journal or snapshot deltas. The dirty log repeats
	// keys, so use an actual distinct-key lower bound, never its raw length.
	// Existing full-scan fallback proves every current root as before.
	if scan == nil && graphPreferEarlyRebuild(g,c) {
		return res, "large namespace rewrite"
	}
	// DF82: the record change log, taken before any record is read (a later change is in the next log).
	dirty, over := s.authTakeDirty()'''
assert s.count(a)==1;s=s.replace(a,b)
where='func (s *Store) graphMark(ep *maintEpoch, mk *maintMark, rep *MaintReport, scan *reachabilityResult)'
code='''// graphPreferEarlyRebuild is intentionally conservative. A logged current
// key is not necessarily a new version, and history changes may retain it.
// Require high actual distinct-key coverage relative to the old unique live
// manifest count and leave catalog/snapshot, typed, authority, representation
// and placement graphs on their existing paths. This is a cost choice only.
func graphPreferEarlyRebuild(g *liveGraph,c *nsCapture) bool {
	if g==nil||c==nil||g.tiers!=nil||len(g.snaps)!=0||g.sroots!=0||len(g.vroots)!=0||
		len(g.bodies)!=0||len(g.reps)!=0 {
		return false
	}
	need:=max(int64(1024),(2*int64(g.mans.live)+2)/3)
	if int64(len(c.dirtyObj))<need {return false}
	seen:=make(map[string]struct{})
	for _,key:=range c.dirtyObj{
		seen[key]=struct{}{}
		if int64(len(seen))>=need{return true}
	}
	return false
}

'''
assert s.count(where)==1;s=s.replace(where,code+where);p.write_text(s)
