"""0 stage normally, 1 suppress existing blocks without promoting the
individual 4 KiB entries, 2 DB. All use the same checks for real reads.
Keep ordinary extent touches in both suppression arms. Credit returned
and blocks skipped differ from an actual allocation or RSS reduction."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def sub(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
# Generate the ablation from the same checked reader. Only its
# successful LRU promotion changes. It never returns data to a caller.
i=s.index('func (c *winCache) checkedSpan(')
b=s[i:s.index('\n}',i)+2]
assert b.count('sh.touch(el)')==1
sub(b,b+'\n'+b.replace('checkedSpan','probeResident').replace('sh.touch(el)','if dbMode.Load()==2{sh.touch(el)}'))
names='eligible staged refunded grouped regular collections requested complete'.split()
a='func (a *spanCursor) resident(c *winCache, tag [32]byte, i int64) bool {'
sub(a,'var dbMode atomic.Int32\nvar dbWork struct{'+','.join(names)+' atomic.Int64}\n'+a+'''
    dbWork.eligible.Add(spanSize)
    if dbMode.Load()==0{return false}''')
sub('''if a.extent(c, tag, i) != nil {
		return true''','''if a.extent(c,tag,i)!=nil{
        dbWork.grouped.Add(spanSize)
        return true''')
sub('b, _ := c.checkedSpan(spanKey(tag, i), false)','''b,_:=c.probeResident(spanKey(tag,i),false)
    if len(b)==spanSize{dbWork.regular.Add(spanSize)}''')
sub('r.held -= refund','r.held -= refund;dbWork.refunded.Add(refund)')
sub('dst = make([]byte, 0, size)\n\t\t\t\t}', '''dst=make([]byte,0,size)
    if r.interior&&size==spanSize{dbWork.staged.Add(size)}
    }''')
sub('''r.again, r.held = true, n
		if r.rng.start >= 0''','''r.again,r.held=true,n
        dbWork.collections.Add(1)
        dbWork.requested.Add(n)
        if r.rng.start >= 0''')
sub('if hit := c.covered(sm.sha, rng); hit != nil {','if hit := c.covered(sm.sha, rng); hit != nil {dbWork.complete.Add(1)')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
sub('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
sub('ts := httptest.NewServer(srv)', '''var handling sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    handling.Add(1);defer handling.Done()
    srv.ServeHTTP(w,r)
}))''')
sub('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
    for turn,mode:=range "012012120201210102021"{
        dbMode.Store(int32(mode-'0'))
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+';'.join('dbWork.'+n+'.Store(0)' for n in names))
sub('bg.Wait()', '''bg.Wait()
    handling.Wait()
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 || l.s.win.Load().collecting.Load()!=0{t.Fatal("unsettled reservations")}
    fmt.Printf("work '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('dbWork.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n')
