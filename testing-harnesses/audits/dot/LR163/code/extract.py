import pathlib,sys
s=pathlib.Path(sys.argv[1]).read_text()
def between(a,b):return s[s.index(a):s.index(b,s.index(a))].rstrip()+"\n"
types=between("type dirSyncRound struct","type dirSyncMap struct")
fn=between("func (e *dirSyncEntry) sync(","// syncDirShared")
if len(sys.argv)>3:
 edit="\te.mu.Lock()\n\te.cur = nil // close the join window: later callers form the next round\n\te.mu.Unlock()\n"
 assert fn.count(edit)==1
 fn=fn.replace(edit,"").replace("\tr.err = do()\n","\tr.err = do()\n"+edit)
pathlib.Path(sys.argv[2]).write_text('package main\nimport("sync";"fmt")\n'+types+fn)
