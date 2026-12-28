"""Signed CF-style bypass, CP and CT on one image. Per-run window reset
after handler drain. One complete burst of side work, no truncation.
The only less restrictive mode in CT is CP without coverage tests.
Count logical bytes entering the actual pack decoder separately from
compressed input, reused serial output, whole SHA work and saved chunks."""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
names='decoded compressed private cloned prefix tail staged displaced active'.split()
sub('type packPrefixReader struct {','var budgetMode atomic.Int32\nvar meter struct{'+','.join(names)+' atomic.Int64}\ntype packPrefixReader struct {')
sub('if direct && !bg && authErr == nil','if direct && budgetMode.Load()!=0 && !bg && authErr == nil')
sub('goal := prefixCoverage(sm, limit)','var goal int64; if budgetMode.Load()==2{goal=prefixCoverage(sm,limit)}')
sub('if goal == 0 || c.budget/winShards','if (budgetMode.Load()==2 && goal==0) || c.budget/winShards')
sub('if !c.prefixWitness(sm.sha, goal)','if goal!=0 && !c.prefixWitness(sm.sha, goal)')
sub('if r.limit < goal || !c.prefixSpare(sm.sha, goal)','if r.limit==0 || goal!=0 && (r.limit<goal || !c.prefixSpare(sm.sha,goal))')
i=s.index('func decodePackPayloadD(')
j=s.index('data := stored',i)
s=s[:j]+'''meter.decoded.Add(int64(logical))
    if codec==packCodecDeflate || codec==packCodecStatic || codec==packCodecNum{
        meter.compressed.Add(int64(logical))
    }
    '''+s[j:]
sub('r.hash = h\n','r.hash=h;meter.cloned.Add(servedPart)\n')
sub('r.hashPart(b[lo:hi])','meter.prefix.Add(hi-lo); r.hashPart(b[lo:hi])')
i=s.index('func (r *packPrefixReader) hashPart(')
j=s.index('func prefixDoor(',i)
s=s[:i]+s[i:j].replace('r.hash.Write(b)','meter.private.Add(int64(len(b)));r.hash.Write(b)')+s[j:]
i=s.index('func (r *packPrefixReader) next()')
j=s.index('func (r *packPrefixReader) close()',i)
s=s[:i]+s[i:j].replace('r.hash.Write(p)','meter.tail.Add(int64(len(p)));r.hash.Write(p)')+s[j:]
sub('r.enterChain()','meter.active.Add(1);r.enterChain()')
sub('r.staged.finish(true)','meter.staged.Add(r.staged.held);r.staged.finish(true)')
sub('func (r *packPrefixReader) openTail() {','''func (r *packPrefixReader) openTail() {
    if r.offset>0 && r.hash!=nil{
        // Chunk containing offset is still decoded by the tail.
        meter.displaced.Add(r.sm.start(r.sm.locate(r.offset)))
    }''')
(out/'zeros3.go').write_text(s)
s=(out/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,target:=range strings.Fields(os.Getenv("CASES")){
    for order,perm:=range []string{"012","120","201","210","102","021"}{
        for turn,mode:=range "0"+perm{
            w:=l.s.win.Load()
            if w.collecting.Load()!=0{t.Fatal("unsettled collection")}
            l.s.win.Store(newWinCache(w.budget))
            spec:=target
            if turn==0{spec="exe/0/1/3"}
            budgetMode.Store(int32(mode-'0'))
            fmt.Printf("order=%d turn=%d mode=%c spec=%s\\n",order,turn,mode,spec)
            '''+'\n'.join('meter.'+n+'.Store(0)' for n in names))
# matched.py waits for handlers in both the fixed and finish paths.
i=s.rindex('active.Wait()')+len('active.Wait()')
s=s[:i]+'''
    if l.s.win.Load().collecting.Load()!=0 {t.Fatal("outstanding loans")}
    fmt.Printf("cost '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('meter.'+n+'.Load()' for n in names)+')\n'+s[i:]
(out/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
