from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
q='} else if k == len(cands)-1 || due.IsZero() || at.Before(due) {'
assert s.count(q)==1
s=s.replace(q,'} else if !ma3335Earliest.Load() && k == len(cands)-1 || due.IsZero() || at.Before(due) {')
q='\t\tep.idle.due = due'
assert s.count(q)==1
s=s.replace(q,'''        if ma3335Persist.Load() && rep.LooseDue!=nil && (due.IsZero() || rep.LooseDue.Before(due)){
            due=*rep.LooseDue
        }
'''+q)
s+='\nvar ma3335Earliest,ma3335Persist atomic.Bool\n'
dst.write_text(s)
