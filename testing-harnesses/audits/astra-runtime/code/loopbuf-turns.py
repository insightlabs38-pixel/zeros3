"""0 CF 1 EP 2 EU. Live capacity covers worker-owned decoded arenas
including the initial synchronous batch, excludes serial demand and
pooled idle buffers. Full ring price from acquisition through last use.
Separate successful records from network delivery and reserved space."""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)

keys='pipeline inline demandB submitted taskBytes launched overlap materialized consumed expanded raw withheld pressure leads progressB pauses stalledNS rings ringTasks joint wrapped ringB legacyB ringHeld denied maxLive live'.split()
sub('type pipeReader struct {','var pairMode atomic.Int32\nvar obsPair struct{'+','.join(keys)+' atomic.Int64}\ntype pipeReader struct {')
sub('func (p *pipeReader) assignRing(t *pipeTask) bool {','''func trackBuffers(n int64){
    now:=obsPair.live.Add(n)
    for old:=obsPair.maxLive.Load();now>old;old=obsPair.maxLive.Load(){
        if obsPair.maxLive.CompareAndSwap(old,now){break}
    }
}
func (p *pipeReader) assignRing(t *pipeTask) bool {
    if pairMode.Load()!=2{return true}''')
sub('p.ring, _ = pipeRings.Get().(*pipeRing)','''trackBuffers(int64(len(pipeRing{})))
    obsPair.rings.Add(1)
    obsPair.ringHeld.Add(int64(len(pipeRing{})))
    p.ring,_=pipeRings.Get().(*pipeRing)''')
sub('p.ringUsers++','if p.ringUsers!=0{obsPair.joint.Add(1)};obsPair.ringTasks.Add(1);p.ringUsers++')
sub('pipeRings.Put(p.ring)','trackBuffers(-int64(len(p.ring)));pipeRings.Put(p.ring)')
sub('if !p.assignRing(t) {','if !p.assignRing(t){obsPair.denied.Add(1)')
sub('type packRunReader struct {','type packRunReader struct {\n observedPipe bool')
sub('t.pr = pr','pr.observedPipe=true;t.pr=pr')
sub('arena = r.scratch(inflate)','''arena=r.scratch(inflate)
    if r.observedPipe&&cap(r.arena)>0{
        obsPair.legacyB.Add(int64(cap(r.arena)));trackBuffers(int64(cap(r.arena)))
    }''')
sub('t.pr.close()','if t.pr.observedPipe&&cap(t.pr.arena)>0{trackBuffers(-int64(cap(t.pr.arena)))};t.pr.close()')
sub('dst = ring.record(begin+at, int(l.logical))','''dst=ring.record(begin+at,int(l.logical))
    obsPair.ringB.Add(int64(len(dst)))
    if (begin+at)%packRunMaxLogical+int64(len(dst))>packRunMaxLogical{obsPair.wrapped.Add(1)}''')
sub('eligible := packed && p.creditRun(pl.locs)','eligible := pairMode.Load()!=0 && packed && p.creditRun(pl.locs)')
sub('if p.cur == nil && len(p.queue) > 0 {','if pairMode.Load()!=0 && p.cur == nil && len(p.queue) > 0 {')
sub('if can && p.cur != nil','if pairMode.Load()!=0 && can && p.cur != nil')
sub('lead.grant(pos - p.rng.start)','lead.grant(pos-p.rng.start);obsPair.leads.Add(1)')
sub('} else if !can || pos-p.rng.start < pending+size {','''} else if !can || pos-p.rng.start < pending+size {
        if !can{obsPair.pressure.Add(1)}else{obsPair.withheld.Add(1)}''')
sub('case <-l.wake:', 'case <-l.wake:;obsPair.pauses.Add(1);obsPair.stalledNS.Add(time.Since(begin).Nanoseconds())')
sub('if l.limit.Load() > start {\n\t\t\treturn true\n\t\t}', 'if l.limit.Load()>start{return true};begin:=time.Now()')
sub('at += int64(l.logical)','at+=int64(l.logical);if lead!=nil{obsPair.progressB.Add(int64(l.logical))}')
sub('p := s.newPipeReader(sm, rng) // close returns the count','obsPair.pipeline.Add(1); p := s.newPipeReader(sm, rng)')
sub('p.jobs <- t','if p.cur!=nil{obsPair.overlap.Add(1)};obsPair.submitted.Add(1);obsPair.taskBytes.Add(t.bytes);p.jobs <- t')
sub('p.workers++','p.workers++;obsPair.launched.Add(1)')
sub('t.demand = m','t.demand=m;obsPair.inline.Add(1)')
sub('p.plan.bad = m.bad','p.plan.bad=m.bad;obsPair.demandB.Add(int64(len(b)))')
sub('t.data, t.errs = pr.readLimited(t.sums, t.locs, t.lead, t.ring, t.begin)','''t.data,t.errs=pr.readLimited(t.sums,t.locs,t.lead,t.ring,t.begin)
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
    if obsPair.live.Load()!=0 || l.s.pipeStreams.Load()!=0 || len(blockDecodeHelpers)!=0 || authLongHeld.Load()!=0{t.Fatal("outstanding loans")}
    for i:=range l.s.runInterest {
        if l.s.runInterest[i].Load()!=0 {t.Fatal("outstanding interest",i)}
    }
    fmt.Printf("work '''+' '.join(k+'=%d' for k in keys)+'''\\n",'''+','.join('obsPair.'+k+'.Load()' for k in keys)+')')
(out/'lab.go').write_text(s.rstrip()+'\n}\n')
