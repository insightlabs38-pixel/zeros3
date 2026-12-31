"""Modes 0 CF pipeline, 1 forced serial, 2 reverse page.
Started counts claims by the helper, forward is demand wins on the same page.
Observe launches, successful arrivals, unused results, and consumer wait.
Include all validation work, not just the foreground reads."""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)

keys='routed pipeline submitted taskBytes started taken discarded produced used expanded raw waitNS pages forward reserved'.split()
sub('type pipeReader struct {','var pairMode atomic.Int32\nvar obsPair struct{'+','.join(keys)+' atomic.Int64}\ntype pipeReader struct {')
sub('if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 {','if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 || pairMode.Load()==1 {')
sub('if !bg && s.pairLocal(sm, rng) {','if !bg && pairMode.Load()==2 && s.pairLocal(sm,rng) { obsPair.routed.Add(1)')
sub('p := s.newPipeReader(sm, rng) // close returns the count','obsPair.pipeline.Add(1); p := s.newPipeReader(sm, rng)')
sub('p.jobs <- t','obsPair.submitted.Add(1);obsPair.taskBytes.Add(t.bytes);p.jobs <- t')
sub('type crossingPart struct {','type crossingPart struct { assisted bool')
sub('p.stop.Store(false)','obsPair.pages.Add(1);obsPair.reserved.Add(int64(cap(p.buf)));p.stop.Store(false)')
sub('func (p *recordPartner) record(k int)', 'func (p *recordPartner) record(k int, helper bool)')
sub('part.once.Do(func() {','''part.once.Do(func() {
    part.assisted=helper
    if helper {obsPair.started.Add(1)}else{obsPair.forward.Add(1)}''')
sub('if &b[0] != &dst[0] {\n\t\t\tcopy(dst, b)', '''if helper{obsPair.produced.Add(int64(len(dst)))}
    if &b[0]!=&dst[0]{copy(dst,b)''')
sub('p.record(j)', 'p.record(j,true)')
sub('return p.record(k)','''t:=time.Now()
    b,e:=p.record(k,false)
    if p.parts[k-p.first].assisted{
        obsPair.waitNS.Add(int64(time.Since(t)))
        obsPair.taken.Add(1)
        obsPair.used.Add(int64(len(b)))
    }
    return b,e''')
sub('clear(p.parts[:p.end-p.first])','''if p.next>=0{
    for i:=p.next;i<p.end;i++{if p.parts[i-p.first].assisted{obsPair.discarded.Add(1)}}
    }
    clear(p.parts[:p.end-p.first])''')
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
