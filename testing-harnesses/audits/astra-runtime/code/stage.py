"""Count output deferral after compacting real compressed records.
No logging in timed iterations. AP has neither counter."""
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
s=s.replace('before := current()', '''d0,b0:=counter("DeferredRuns"),counter("DeferredBytes")
 before := current()''')
s=s.replace('after := current()', '''after := current()
 fmt.Printf("staged=%s deferredRuns=%d deferredLogical=%d\\n",spec,counter("DeferredRuns")-d0,counter("DeferredBytes")-b0)''')
Path(sys.argv[2]).write_text(s)
