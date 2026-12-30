"""On headroom-turns output generated from DU.
0 uses DS dispatch, 1 serial, 2 DU. Keep all signatures, work, observers,
and counters identical between arms. Track routing before pipeline setup.
"""
from pathlib import Path
import sys
d=Path(sys.argv[1])
s=(d/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
sub('&& labRoute.Load()==2 && !p.canFanOut()', '&& !p.canFanOut()')
sub('(bg || s.offerPipeline())', '(bg || labRoute.Load()!=2 || s.offerPipeline())')
sub('var labRoute atomic.Int32','var labRoute atomic.Int32\nvar routed,denied atomic.Int64')
sub('return want >= 2 && int64(want) <= s.freeWorkers(fg)-s.pipeExtras.Load()', '''allow:=want >= 2 && int64(want) <= s.freeWorkers(fg)-s.pipeExtras.Load()
    routed.Add(1)
    if !allow {denied.Add(1)}
    return allow''')
(d/'zeros3.go').write_text(s)
s=(d/'lab.go').read_text()
sub('tally.opened.Store(0)','routed.Store(0);denied.Store(0);tally.opened.Store(0)')
sub('fmt.Printf("work ','''if l.s.pipeStreams.Load()!=0 {t.Fatal("stream leak")}
    fmt.Printf("work routed=%d denied=%d\\n",routed.Load(),denied.Load())
    fmt.Printf("work ''')
(d/'lab.go').write_text(s)
