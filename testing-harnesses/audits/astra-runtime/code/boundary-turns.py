"""Four treatments of the same response boundary. 0 BJ policy, 1 CQ,
2 CQ + stop before overshoot, 3 stop before overshoot alone. Account
for actual backing allocations separately from bytes traversed."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='forward windows moved output oversize reused stage partial direct lower wire earlier'.split()
a='type literalView struct {'
edit(a,'var edgeMode atomic.Int32\nvar edgeWork struct{'+','.join(names)+' atomic.Int64}\n'+a)
a='if x.responseEnd == 0 || x.top != d {'
edit(a,'if m:=edgeMode.Load();m==0||m==3{return false};'+a)
a='r.viewHeld = view.held'
edit(a,a+'\nedgeWork.forward.Add(int64(len(view.data)))')
a='if t := f.tpos + f.span; t-off <= 2*want {'
edit(a,a+'''
    // End at a verified frame boundary before the growth target.
    // Do not split an operation, change a small prefix, or require
    // two windows when the actual remaining demand already fits.
    if edgeMode.Load()>=2 && x.responseEnd>off+authLongWindow &&
        x.top==b && t-off>authLongWindow && f.tpos-off>=authLongFree{
        edgeWork.earlier.Add(1)
        return f.tpos
    }''')
a='func (p *authScratch) borrow(n, limit int64) []byte {'
i=s.index(a)
j=s.index('\n}',i)
part=s[i:j].replace(a,a+'\n output:=n!=limit').replace('clear(b)','if output{edgeWork.reused.Add(int64(len(b)))};clear(b)')
part=part.replace('return make([]byte, n)','''if output{
    edgeWork.output.Add(n)
    if n>authLongWindow{edgeWork.oversize.Add(n)}
}else{edgeWork.stage.Add(n)}
return make([]byte,n)''')
edit(s[i:j],part)
a='if size := int64(len(b)); size > n && !r.coverWindows(size, peer) {'
edit(a,a+'\nedgeWork.output.Add(n)')
a='func (r *authObjReader) fill(buf []byte, off int64) error {'
edit(a,a+'\nedgeWork.windows.Add(1);edgeWork.moved.Add(int64(len(buf)))')
a='p := make([]byte, parts[k].size)'
edit(a,'edgeWork.partial.Add(int64(parts[k].size));'+a)
a='p = x.pool.get(n)\n\t\tdefault:'
edit(a,a+'\nedgeWork.direct.Add(n)')
a='i, f := int(u.frame), d.hdr.frames[u.frame]'
edit(a,a+'\nedgeWork.lower.Add(f.span);edgeWork.wire.Add(int64(f.plen))')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
edit('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
edit('ts := httptest.NewServer(srv)', '''var handling sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    handling.Add(1);defer handling.Done()
    srv.ServeHTTP(w,r)
}))''')
# Williams order. Each treatment follows each other once per four
# blocks. Repeat with blocks reversed. First four cases warm the store.
edit('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
    for turn,mode:=range "0123"+"0132"+"1203"+"2310"+"3021"+"3021"+"2310"+"1203"+"0132"{
        edgeMode.Store(int32(mode-'0'))
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+';'.join('edgeWork.'+n+'.Store(0)' for n in names))
edit('bg.Wait()', '''bg.Wait()
    handling.Wait()
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0{t.Fatal("unsettled reservations")}
    fmt.Printf("work '''+' '.join(n+'=%d' for n in names)+'''\\n",'''+','.join('edgeWork.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n')
