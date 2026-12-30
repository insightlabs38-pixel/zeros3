"""Compare closed-loop whole foreground streams. Mode 0 leaves CF dispatch
in place, 1 allows overflow peers to keep alignment alive (DL), 2 requires
an interested pipeline for every aligned plan. Count actual successful
expansions and reuse separately. Offer counters are concurrent observations,
not exact match checks. One setup, identical physical layout in every arm."""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
keys='pipes excess starts alone plans orphan bytes expanded'.split()
sub('pipeInterest [64]atomic.Int32','pipeOffering [64]atomic.Int32\n pipeInterest [64]atomic.Int32')
sub('type pipeReader struct {','''var alignMode atomic.Int32
var tally struct{'''+','.join(keys)+''' atomic.Int64}
type pipeReader struct {
    offering *atomic.Int32''')
sub('p.interest = &s.pipeInterest[id]', '''p.offering=&s.pipeOffering[id]
    p.offering.Add(1)
    tally.pipes.Add(1)
    p.interest = &s.pipeInterest[id]''')
assert s.count('p.interest.Add(-1)')==2
s=s.replace('p.interest.Add(-1)','p.offering.Add(-1);p.interest.Add(-1)')
sub('r.overflow = pipeStreamLimit > 0','''if r.interest!=nil && rng.start==0 && rng.end==sm.man.TotalLength-1{tally.excess.Add(1)}
    r.overflow = alignMode.Load()!=0 && pipeStreamLimit > 0''')
sub('p.interest != nil && p.interest.Load() > 1','alignMode.Load()!=0 && p.interest != nil && p.interest.Load() > 1')
sub('if peers.Load() > 0 {','''live:=m.s.pipeOffering[id].Load()>0
    if peers.Load()>0 && (alignMode.Load()!=2 || live) {
        tally.starts.Add(1)
        if !live{tally.alone.Add(1)}''')
sub('if m.aligned.Load() < 2 ||','''live:=m.s.pipeOffering[m.wholeSlot()].Load()>0
    if alignMode.Load()==2 && !live || m.aligned.Load() < 2 ||''')
sub('// Shorten only.', '''tally.plans.Add(1)
    if !live{tally.orphan.Add(1)}
    // Shorten only.''')
sub('if m.advance != nil && i > 0', '''if m.advance!=nil{tally.bytes.Add(m.m.start(i+len(m.locs))-m.m.start(i))}
    if m.advance != nil && i > 0''')
sub('if r.decoded += int(l.logical);','if l.codec!=packCodecRaw{tally.expanded.Add(int64(l.logical))}; if r.decoded += int(l.logical);')
(out/'zeros3.go').write_text(s)
s=(out/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _, spec := range strings.Fields(os.Getenv("CASES")) {
    for turn,mode:=range "012012120201210102021"{
        alignMode.Store(int32(mode-'0'))
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+';'.join('tally.'+k+'.Store(0)' for k in keys))
sub('active.Wait()', '''active.Wait()
    for i:=range l.s.pipeInterest {
        if l.s.pipeInterest[i].Load()!=0 || l.s.pipeOffering[i].Load()!=0 || l.s.runInterest[i].Load()!=0 {t.Fatal("outstanding interest",i)}
    }
    fmt.Printf("work '''+' '.join(k+'=%d' for k in keys)+'''\\n",'''+','.join('tally.'+k+'.Load()' for k in keys)+')')
(out/'lab.go').write_text(s.rstrip()+'\n}\n')
