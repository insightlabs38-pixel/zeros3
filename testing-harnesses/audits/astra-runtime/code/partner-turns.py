"""Modes 0 CF pipeline, 1 forced serial, 2 adjacent demand pair.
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

keys='routed pipeline submitted taskBytes started taken discarded produced used expanded raw waitNS'.split()
sub('type pipeReader struct {','var pairMode atomic.Int32\nvar obsPair struct{'+','.join(keys)+' atomic.Int64}\ntype pipeReader struct {')
sub('if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 {','if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 || pairMode.Load()==1 {')
sub('if !bg && s.pairLocal(sm, rng) {','if !bg && pairMode.Load()==2 && s.pairLocal(sm,rng) { obsPair.routed.Add(1)')
sub('p := s.newPipeReader(sm, rng) // close returns the count','obsPair.pipeline.Add(1); p := s.newPipeReader(sm, rng)')
sub('p.jobs <- t','obsPair.submitted.Add(1);obsPair.taskBytes.Add(t.bytes);p.jobs <- t')
sub('p.next = k + 1\n','p.next = k + 1;obsPair.started.Add(1)\n')
sub('p.data = dst\n','p.data = dst;obsPair.produced.Add(int64(len(dst)))\n')
sub('p.data, p.err = nil, nil','if p.next>=0{obsPair.discarded.Add(1)};p.data, p.err = nil, nil')
sub('if p.next == k {\n\t\t\t\tp.wg.Wait()','''if p.next == k {
                t:=time.Now();p.wg.Wait()
                obsPair.waitNS.Add(int64(time.Since(t)))
                obsPair.taken.Add(1)
                obsPair.used.Add(int64(len(p.data)))''')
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
