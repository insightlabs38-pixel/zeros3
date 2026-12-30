"""Same binary, physical layout and signed inputs. CF dispatch / force
one worker / DS. Count late transitions separately from admission skips.
Engine probes are common to all arms. Work totals include side clients."""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
keys='opened claimed launched submitted taskBytes immediate drained declines expanded raw'.split()
sub('type pipeReader struct {','''var labRoute atomic.Int32
var tally struct{'''+','.join(keys)+''' atomic.Int64}
type pipeReader struct {''')
sub('if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 {','if rng.end-rng.start+1 < pipeMinRange || pipeWorkers < 2 || labRoute.Load()==1 {')
sub('p := s.newPipeReader(sm, rng) // close returns the count','tally.opened.Add(1); p := s.newPipeReader(sm, rng)')
sub('p.extra = want','tally.claimed.Add(1); p.extra = want')
sub('&& !p.canFanOut() {','&& labRoute.Load()==2 && !p.canFanOut() { tally.declines.Add(1)')
sub('p.jobs <- t','tally.submitted.Add(1);tally.taskBytes.Add(t.bytes);p.jobs <- t')
sub('p.workers++','p.workers++;tally.launched.Add(1)')
sub('p.serial = true\n','p.serial = true\n if p.workers>0 {tally.drained.Add(1)}else{tally.immediate.Add(1)}\n')
sub('if r.decoded += int(l.logical);','if l.codec!=packCodecRaw{tally.expanded.Add(int64(l.logical))}else{tally.raw.Add(int64(l.logical))}; if r.decoded += int(l.logical);')
(out/'zeros3.go').write_text(s)
s=(out/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _, spec := range strings.Fields(os.Getenv("CASES")) {
    for turn,mode:=range "012012120201210102021"{
        labRoute.Store(int32(mode-'0'))
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+';'.join('tally.'+k+'.Store(0)' for k in keys))
sub('active.Wait()', '''active.Wait()
    if l.s.pipeExtras.Load()!=0 {t.Fatal("outstanding workers")}
    for i:=range l.s.runInterest {
        if l.s.runInterest[i].Load()!=0 {t.Fatal("outstanding interest",i)}
    }
    fmt.Printf("work '''+' '.join(k+'=%d' for k in keys)+'''\\n",'''+','.join('tally.'+k+'.Load()' for k in keys)+')')
(out/'lab.go').write_text(s.rstrip()+'\n}\n')
