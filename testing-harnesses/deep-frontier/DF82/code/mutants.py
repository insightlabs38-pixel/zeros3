# usage: python3 mutants.py <mutant> <pristine zeros3.go copy> <zeros3.go to overwrite>; then go test -run TestDF82GraphAuthority
import sys
p=sys.argv[3]
s=open(sys.argv[2]).read()
m=sys.argv[1]
muts={
 'M1-no-publish-log': ('	defer s.authInvalidate(rec.SHA)\n','	defer s.authInvalidateMoved()\n'),
 'M2-no-retire-log': ('		defer s.authInvalidate(shas...) // on every exit','		defer s.authInvalidateMoved() // on every exit'),
 'M3-no-flips': ('		body, now := g.mans.aux[g.mans.find(ch.sha)]&1 == 1, ga.present(obj)','		body, now := g.mans.aux[g.mans.find(ch.sha)]&1 == 1, g.mans.aux[g.mans.find(ch.sha)]&1 == 1'),
 'M4-no-base-propagation': ('			a.p(b.SHA).dBase++\n','			_ = b\n'),
 'M5-edges-never-change': ('	same := old != nil && nw != nil && old.sameEdges(nw)','	same := old != nil && nw != nil'),
 'M6-no-zero-on-death': ('		a.zero[sha] = true // counted until now','		a.zero[sha] = false // counted until now'),
 'M7-no-root-publish-log': ('	defer s.repRootChanged(r.ManifestUUID) // logged on every exit from here (DF82)','	defer func() {}()'),
 'M8-no-root-retire-log': ('	defer s.repRootChanged(manifestUUID) // DF82','	defer func() {}()'),
 'M9-root-never-replaced': ('		if old != nil && nw != nil && old.same(nw) {','		if old != nil && nw != nil {'),
 'M10-no-root-orphan': ('			gr.zero[u] = p\n','			gr.zero[u] = p && false\n'),
}
o,n=muts[m]
assert s.count(o)==1,m
open(p,'w').write(s.replace(o,n))
