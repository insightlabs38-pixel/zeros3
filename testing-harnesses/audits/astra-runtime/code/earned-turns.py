"""0 original schedule, 1 forced serial, 2 consumer credits.
Batch materialized and consumed are whole packed record bytes, including
the initial synchronous task but excluding single-record CDC demand.
Overlap counts worker submissions during a live demand task. It says
nothing about simultaneous execution or actual CPU utilization."""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)

keys='pipeline inline demandB submitted taskBytes launched overlap materialized consumed expanded raw withheld pressure'.split()
sub('type pipeReader struct {','var pairMode atomic.Int32\nvar obsPair struct{'+','.join(keys)+' atomic.Int64}\ntype pipeReader struct {')
sub('if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 {','if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 || pairMode.Load()==1 {')
sub('eligible := packed && p.creditRun(pl.locs)','eligible := pairMode.Load()==2 && packed && p.creditRun(pl.locs)')
sub('if !p.canAdvance() || pos-p.rng.start < pending+size {','''can:=p.canAdvance()
    if !can||pos-p.rng.start<pending+size{
        if !can{obsPair.pressure.Add(1)}else{obsPair.withheld.Add(1)}''')
sub('p := s.newPipeReader(sm, rng) // close returns the count','obsPair.pipeline.Add(1); p := s.newPipeReader(sm, rng)')
sub('p.jobs <- t','if p.cur!=nil{obsPair.overlap.Add(1)};obsPair.submitted.Add(1);obsPair.taskBytes.Add(t.bytes);p.jobs <- t')
sub('p.workers++','p.workers++;obsPair.launched.Add(1)')
sub('t.demand = m','t.demand=m;obsPair.inline.Add(1)')
sub('p.plan.bad = m.bad','p.plan.bad=m.bad;obsPair.demandB.Add(int64(len(b)))')
sub('t.data, t.errs = pr.read(t.sums, t.locs)','''t.data,t.errs=pr.read(t.sums,t.locs)
    for i,b:=range t.data{if t.errs[i]==nil{obsPair.materialized.Add(int64(len(b)))}}''')
sub('data, err = p.cur.data[k], p.cur.errs[k]','''data,err=p.cur.data[k],p.cur.errs[k]
    if err==nil && p.cur.locs!=nil{obsPair.consumed.Add(int64(len(data)))}''')
sub('if r.decoded += int(l.logical);','if l.codec!=packCodecRaw{obsPair.expanded.Add(int64(l.logical))}else{obsPair.raw.Add(int64(l.logical))}; if r.decoded += int(l.logical);')
(out/'zeros3.go').write_text(s)
s=(out/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _, spec := range strings.Fields(os.Getenv("CASES")) {
    for turn,mode:=range "012012120201210102021"{
        pairMode.Store(int32(mode-'0'))
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+';'.join('obsPair.'+k+'.Store(0)' for k in keys))
sub('active.Wait()', '''active.Wait()
    if l.s.pipeStreams.Load()!=0 || len(blockDecodeHelpers)!=0 || authLongHeld.Load()!=0{t.Fatal("outstanding loans")}
    for i:=range l.s.runInterest {
        if l.s.runInterest[i].Load()!=0 {t.Fatal("outstanding interest",i)}
    }
    fmt.Printf("work '''+' '.join(k+'=%d' for k in keys)+'''\\n",'''+','.join('obsPair.'+k+'.Load()' for k in keys)+')')
(out/'lab.go').write_text(s.rstrip()+'\n}\n')
