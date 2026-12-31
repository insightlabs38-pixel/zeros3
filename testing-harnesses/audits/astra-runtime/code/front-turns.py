"""Hold cache history and client sequence fixed, change only the reader.
Join the native CW and DX definitions without changing cache structure.
0 and 3 both bypass. Order balances positions and within-block neighbors.
Times are cumulative instrumented elapsed ns, never exclusive CPU."""
from pathlib import Path
import sys
out,cw,dx=map(Path,sys.argv[1:])
s=(cw/'zeros3.go').read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
def region(a,b,edits):
    global s
    i=s.index(a)
    j=s.index(b,i)
    body=s[i:j]
    for k,v in edits.items():
        assert k in body,k
        body=body.replace(k,v)
    s=s[:i]+body+s[j:]
cut='// An opt-in authority representation'
d=(dx/'zeros3.go').read_text()
sub(cut,d[d.index('// A direct CDC read authenticates'):d.index(cut)]+cut)
i=s.index('if direct && !bg && authErr == nil')
j=s.index('if rng.start == 0 && rng.end == sm.man.TotalLength-1 {',i)
s=s[:i]+s[i:j].replace('if direct &&','if direct && (frontMode.Load()==1||frontMode.Load()==2) &&')+'''if frontMode.Load()==2 {
    if r:=s.openRecordFront(c,sm,rng);r!=nil{return r}
} else '''+s[j:]
names='decoded material hits checks checked waitNS crcNS hashNS sha copied cloned fallbacks'.split()
sub('type recordFront struct {','var frontMode atomic.Int32\nvar ledger struct{'+','.join(names)+' atomic.Int64}\ntype recordFront struct {')
region('func (c *winCache) checkedSpan(', '// doorOf is', {
 'sh.mu.Lock()':'''t:=time.Now()
    sh.mu.Lock()
    wait:=time.Since(t)
    defer func(){ledger.checks.Add(1);ledger.waitNS.Add(wait.Nanoseconds())}()''',
 'if crc32.Checksum(e.data, castagnoliTable) != e.crc {':'''t=time.Now()
    crc:=crc32.Checksum(e.data,castagnoliTable)
    ns:=time.Since(t).Nanoseconds()
    defer func(n int){ledger.checked.Add(int64(n));ledger.crcNS.Add(ns)}(len(e.data))
    if crc!=e.crc {'''})
region('func frontGet(', 'func (r *recordFront) offer(',{
 'if int64(len(b)) == sm.length(i) && sha256.Sum256(b) == sm.sum(i) {':'''t:=time.Now()
    ok:=int64(len(b))==sm.length(i)&&sha256.Sum256(b)==sm.sum(i)
    ledger.hashNS.Add(time.Since(t).Nanoseconds());ledger.sha.Add(int64(len(b)))
    if ok {'''})
region('func (r *recordFront) next()', 'func (r *recordFront) close()',{
 'r.off += hi - lo':'ledger.material.Add(hi-lo);ledger.hits.Add(1);r.off+=hi-lo',
 'r.stream()':'ledger.fallbacks.Add(1);r.stream()',
 'r.digest.Write(p)':'ledger.copied.Add(int64(len(p)));r.digest.Write(p)'})
region('func (r *packPrefixReader) next()', 'func (r *packPrefixReader) close()',{
 'r.offset += hi - lo':'ledger.material.Add(hi-lo);ledger.hits.Add(1);r.offset+=hi-lo',
 'r.openTail()':'ledger.fallbacks.Add(1);r.openTail()',
 'r.hash.Write(p)':'ledger.copied.Add(int64(len(p)));r.hash.Write(p)'})
region('func (r *packPrefixReader) hashPart(', 'func prefixDoor(',{
 'r.hash.Write(b)':'ledger.copied.Add(int64(len(b)));r.hash.Write(b)',
 'r.hash = h':'r.hash=h;ledger.cloned.Add(servedPart)'})
i=s.index('data := stored',s.index('func decodePackPayloadD('))
s=s[:i]+'ledger.decoded.Add(int64(logical))\n'+s[i:]
(out/'zeros3.go').write_text(s)
s=(out/'lab.go').read_text()
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''
    for order,perm:=range []string{"0132","1203","2310","3021","2310","3021","0132","1203"}{
        for turn,mode:=range perm{
            active.Wait()
            w:=l.s.win.Load()
            if w.collecting.Load()!=0{t.Fatal("collection")}
            l.s.win.Store(newWinCache(w.budget))
            cc:=l.s.ccache
            cc.purge()
            for i:=range cc.shards{
                sh:=&cc.shards[i]
                sh.sightings.Store(0)
                sh.snapLooks.Store(sh.hits.Load()+sh.misses.Load())
                sh.snapHits.Store(sh.hits.Load());sh.snapAdmits.Store(sh.admits.Load())
            }
            if cc.stats().Bytes!=0{t.Fatal("cache contents")}
            frontMode.Store(int32(mode-'0'))
            for step,spec:=range strings.Fields(os.Getenv("CASES")){
                fmt.Printf("order=%d turn=%d mode=%c step=%d spec=%s\\n",order,turn,mode,step,spec)
                '''+'\n'.join('ledger.'+k+'.Store(0)' for k in names))
i=s.rindex('active.Wait()')+len('active.Wait()')
s=s[:i]+'''
    if l.s.win.Load().collecting.Load()!=0 {t.Fatal("outstanding loans")}
    fmt.Printf("cost '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('ledger.'+n+'.Load()' for n in names)+')\n'+s[i:]
(out/'lab.go').write_text(s.rstrip()+'\n}\n}\n')
