from pathlib import Path
import subprocess
import sys
from tempfile import TemporaryDirectory

with TemporaryDirectory() as d:
    staged=Path(d)/'wide.go'
    subprocess.run([sys.executable,'ma3114/clean.py',sys.argv[1],str(staged)],check=True)
    code=staged.read_text()
a=code.index('func (s *Store) graphMark(')
h, fn=code[:a],code[a:]
needle='    for _,ck:=range histKeys{\n        var err error'
new='''    sharedHistory := len(dirtyR)==0 && !s.rep.mayHaveRoots.Load() && len(g.reps)==0 && len(g.repZero)==0
    for _,ck:=range histKeys{
        if sharedHistory {
            old, oldOK := nsLayersFind(g.cap.histLayers,ck)
            if oldOK && len(old)>=16 {
                next, nextOK := nsLayersFind(c.histLayers,ck)
                if nextOK && len(next)>=16 && &old[0]==&next[0]{
                    skip:=min(len(old),len(next))
                    d.n+=2*skip
                    for _,entry:=range old[skip:]{d.root(entry.manifestSHA256,entry.manifestUUID,-1)}
                    for _,entry:=range next[skip:]{d.root(entry.manifestSHA256,entry.manifestUUID,1)}
                    continue
                }
            }
        }
        var err error'''
assert fn.count(needle)==1
Path(sys.argv[2]).write_text(h+fn.replace(needle,new,1))
