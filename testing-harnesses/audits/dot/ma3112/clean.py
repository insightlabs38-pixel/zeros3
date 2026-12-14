from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) graphMark(')
a=s[:i]
g=s[i:]
p='''	// The namespace: every key set since the previous capture, old roots out, new roots in.
	objKeys, histKeys'''
q='''    // The representation delta may use an otherwise canceled root as
    // a UUID lookup hint. Keep those pairs on that path.
    sharedHistory := len(dirtyR)==0 && !s.rep.mayHaveRoots.Load() && len(g.reps)==0 && len(g.repZero)==0
	// The namespace: every key set since the previous capture, old roots out, new roots in.
	objKeys, histKeys'''
assert g.count(p)==1
g=g.replace(p,q)
p='''			if n, err = c.history(ck); err == nil {
				for _, e := range o {'''
q='''			if n, err = c.history(ck); err == nil {
                skip:=0
                if sharedHistory && len(o)>=16 && len(n)>=16 && &o[0]==&n[0] {
                    // Both captures hold immutable history prefixes.
                    skip=min(len(o),len(n))
                    d.n+=2*skip // Keep the meaning of the report count.
                }
				for _, e := range o[skip:] {'''
assert g.count(p)==1
g=g.replace(p,q)
p='''				for _, e := range n {
					d.root(e.manifestSHA256, e.manifestUUID, 1)'''
q='''				for _, e := range n[skip:] {
					d.root(e.manifestSHA256, e.manifestUUID, 1)'''
assert g.count(p)==1
Path(sys.argv[2]).write_text(a+g.replace(p,q))
