"""Count foreground pipeline admissions and possible projections for all
arms. Optional barrier between batches of completed client reads. A slow
server close can span this boundary. Do not wait on unrelated handlers."""
from pathlib import Path
import sys
d=Path(sys.argv[1])
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
s=(d/'zeros3.go').read_text()
sub('var labPolicy atomic.Int32','''var pipeStarts, drains, withPeer atomic.Int64
var labPolicy atomic.Int32''')
sub('p.plan.watchRun()', 'pipeStarts.Add(1); p.plan.watchRun()')
sub('if labPolicy.Load() == 1 && !prefix && packed && count > 1 && len(p.queue) == 0 && pl.hasPeer() && p.rng.start == 0 && p.rng.end == p.m.man.TotalLength-1 && remoteBodyCount.Load() == 0 {','''ready:=false
if !prefix && packed && count > 1 && len(p.queue)==0 && p.rng.start==0 && p.rng.end==p.m.man.TotalLength-1 && remoteBodyCount.Load()==0 {
    drains.Add(1)
    ready=pl.hasPeer()
    if ready {withPeer.Add(1)}
}
if ready && labPolicy.Load()==1 {''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('&pipelinePair}', '&pipelinePair,&pipeStarts,&drains,&withPeer}')
sub('for j := 0; j < c; j++ {','''var gates []sync.WaitGroup
if os.Getenv("ASTRA_WAVES")!="" {
    if !fixed || n%c!=0 {t.Fatal("need complete foreground waves")}
    gates=make([]sync.WaitGroup,n/c)
    for i:=range gates {gates[i].Add(c)}
}
for j := 0; j < c; j++ {''')
sub('for i := j; i < n; i += c {','''nextGate:=0
defer func(){for ;nextGate<len(gates);nextGate++ {gates[nextGate].Done()}}()
for i := j; i < n; i += c {
    if gates!=nil {
        g:=&gates[nextGate]
        nextGate++
        g.Done()
        g.Wait()
    }''')
sub('work expanded=%d','work pipes=%d drains=%d peers=%d expanded=%d')
sub('", expandedLab.Load(),','", pipeStarts.Load(),drains.Load(),withPeer.Load(), expandedLab.Load(),')
(d/'lab.go').write_text(s)
