from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('func (s *Store) graphMark(')
a=s[:i]
g=s[i:]
x='''	// The namespace: every key set since the previous capture, old roots out, new roots in.
	objKeys, histKeys'''
y='''    // A canceled pair still provides a UUID hint to the representation lane.
    // Keep the existing accounting whenever it can observe that hint.
    historyMode:=ma3105Mode.Load()
    if len(dirtyR)>0 || s.rep.mayHaveRoots.Load() || len(g.reps)>0 || len(g.repZero)>0 {historyMode=0}
	// The namespace: every key set since the previous capture, old roots out, new roots in.
	objKeys, histKeys'''
assert g.count(x)==1
g=g.replace(x,y)
x='''			if n, err = c.history(ck); err == nil {
				for _, e := range o {'''
y='''			if n, err = c.history(ck); err == nil {
                skip:=0
                if historyMode!=0 && len(o)>0 && len(n)>0 {
                    if &o[0]==&n[0] {
                        skip=min(len(o),len(n))
                    }else if historyMode==2 && min(len(o),len(n))>=16{
                        for skip<min(len(o),len(n)) && o[skip]==n[skip]{skip++}
                    }
                    d.n+=2*skip
                    ma3105Skipped.Add(uint64(skip))
                }
				for _, e := range o[skip:] {'''
assert g.count(x)==1
g=g.replace(x,y)
x='''				for _, e := range n {
					d.root(e.manifestSHA256, e.manifestUUID, 1)'''
y='''				for _, e := range n[skip:] {
					d.root(e.manifestSHA256, e.manifestUUID, 1)'''
assert g.count(x)==1
g=g.replace(x,y)
Path(sys.argv[2]).write_text(a+'var ma3105Mode atomic.Uint32\nvar ma3105Skipped atomic.Uint64\n'+g)
