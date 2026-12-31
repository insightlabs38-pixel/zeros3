"""Same-binary service feedback. 0 bypass, 1 retained replay, 2 adaptive.
Cost counters for reads and time refer only to accepted observations.
Avoid counts bypass starts, stale includes discarded in-flight results.
"""
from pathlib import Path
import sys
out,src=map(Path,sys.argv[1:])
s=(src/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
names='decoded compressed private cloned prefix tail staged displaced active resumed saved direct directNS hit hitNS unseeded slower avoid demote recover peer stale'.split()
sub('type packPrefixReader struct {','var budgetMode atomic.Int32\nvar meter struct{'+','.join(names)+' atomic.Int64}\ntype packPrefixReader struct {')
sub('if direct && !bg && authErr == nil','if direct && budgetMode.Load()!=0 && !bg && authErr == nil')
sub('if s.fg.n.Load() > 0 {\n\t\tr.peer =','if budgetMode.Load()==2 && s.fg.n.Load()>0 {\n\t\tr.peer =')
sub('if r.startSurvey(v == h) {','if r.startSurvey(v == h) {meter.avoid.Add(1)')
sub('if r.peer {\n\t\t\tlane = 1','if r.peer {meter.peer.Add(1);lane=1')
sub('p.peer != r.peer {\n\t\treturn','p.peer != r.peer {meter.stale.Add(1);return')
sub('if p.direct == 0 {\n\t\t\tp.direct = r.elapsed','meter.direct.Add(1);meter.directNS.Add(int64(r.elapsed));if p.direct == 0 {p.direct=r.elapsed')
sub('if p.direct == 0 {\n\t\treturn','meter.hit.Add(1);meter.hitNS.Add(int64(r.elapsed));if p.direct==0 {meter.unseeded.Add(1);return')
sub('p.slower++','meter.slower.Add(1);p.slower++')
sub('p.pause = p.backoff','meter.demote.Add(1);p.pause=p.backoff')
sub('if p.pause == 0 {','if p.pause == 0 {meter.recover.Add(1)')
sub('slot.seen = idx + 1', 'meter.resumed.Add(servedPart);slot.seen=idx+1')
sub('e.progress = r.snapshot', 'meter.saved.Add(cost);e.progress=r.snapshot')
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
