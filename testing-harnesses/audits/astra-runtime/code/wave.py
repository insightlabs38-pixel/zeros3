"""Instrument BH using the competition.py output with BH source.
Use 'wave' for the production decision with counters, 'stage' for the
BC decision, 'base' for AT allocation and dispatch. Lab only."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=(p/'zeros3.go').read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
edit('if compMode=="stage" && len(t.locs)', 'if (compMode=="wave"||compMode=="stage") && len(t.locs)')
edit('func (t *pipeTask) prepareOutput(size int64) bool {','''func (t *pipeTask) prepareOutput(size int64) bool {
 if compMode=="stage" {
  if !reserveBudget(&authLongHeld,size,authLongBudget){return false}
  t.credit=size
  return true
 }''')
edit('authLongHeld.Add(-t.credit)\n\t\tpackPrepared.Add(-1)','authLongHeld.Add(-t.credit)\n if compMode=="wave" {packPrepared.Add(-1)}')
(p/'zeros3.go').write_text(s)
s=(p/'lab.go').read_text()
edit('compMode!="stage"','compMode!="stage" && compMode!="wave"')
edit('if compNow.Load()!=0','if packPrepared.Load()!=0 || compNow.Load()!=0')
(p/'lab.go').write_text(s)
