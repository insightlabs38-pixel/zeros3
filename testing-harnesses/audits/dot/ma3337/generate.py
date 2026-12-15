from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
q='} else if k == len(cands)-1 || due.IsZero() || at.Before(due) {'
assert s.count(q)==1
s=s.replace(q,'} else if due.IsZero() || at.Before(due) {')
q='\t\tep.idle.due = due'
assert s.count(q)==1
s=s.replace(q,'''        if rep.LooseDue!=nil && (due.IsZero() || rep.LooseDue.Before(due)){
            due=*rep.LooseDue
        }
'''+q)
dst.write_text(s)
