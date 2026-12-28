"""Paired signed diagnostic on CM. Decline interval reads in mode zero,
still record the same index. No changes to the decoder or cache lifetime.
Count full materializations and real partial bytes separately."""
from pathlib import Path
import sys
out,src,lab=map(Path,sys.argv[1:])
s=src.read_text()
def edit(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
names='lowered fullWire fullDecoded savedIndex seekWire sought returned expanded failed'.split()
a='type xdRestart struct {'
edit(a,'var seekEnabled atomic.Bool\nvar seeks struct{'+','.join(names)+' atomic.Int64}\n'+a)
a='pc.restartBytes += cost'
edit(a,a+'\nseeks.savedIndex.Add(cost)')
a='b := a.expand(src, lo, hi)'
edit(a,'''seeks.seekWire.Add(f.plen)
    b := a.expand(src,lo,hi)
    if b==nil {seeks.failed.Add(1)} else {
        seeks.sought.Add(1)
        seeks.returned.Add(hi-lo)
        seeks.expanded.Add(int64(end-start))
    }''')
edit('if done, err := x.seekLiteral(d.(*authDeltaBody), u, frame, exts[0]); done {\n\t\t\t\treturn nil, err\n\t\t\t}', '''if seekEnabled.Load(){
                if done,err:=x.seekLiteral(d.(*authDeltaBody),u,frame,exts[0]);done{return nil,err}
            }''')
a='p, err := xdLowerMarked(&d.hdr, i, buf, func(segs []xdDictSeg) ([]byte, error) { return x.dict(d, segs) }, marks)'
edit(a,a+'''
            if err==nil && f.mode==xdModeDeflate && f.span>2<<20 && len(p.rel)==1 && p.tag[0]==0{
                seeks.lowered.Add(1)
                seeks.fullWire.Add(f.plen)
                seeks.fullDecoded.Add(int64(len(p.data)))
            }''')
(out/'zeros3.go').write_text(s)
s=lab.read_text()
edit('"net/http/httptest"', '"net/http"\n"net/http/httptest"')
edit('ts := httptest.NewServer(srv)', '''var handling sync.WaitGroup
ts:=httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter,r *http.Request){
    handling.Add(1);defer handling.Done()
    srv.ServeHTTP(w,r)
}))''')
edit('for _, spec := range strings.Fields(os.Getenv("CASES")) {','''for _,spec:=range strings.Fields(os.Getenv("CASES")){
    for turn,mode:=range "01011010010110"{
        seekEnabled.Store(mode=='1')
        fmt.Printf("turn=%d mode=%c spec=%s\\n",turn,mode,spec)
        '''+'\n'.join('seeks.'+n+'.Store(0)' for n in names))
edit('bg.Wait()', '''bg.Wait()
    handling.Wait()
    if authLongHeld.Load()!=0 || l.s.pipeStreams.Load()!=0 || authLongBusy.Load()!=0 {t.Fatal("unsettled reservations")}
    pc:=l.s.xdprogs
    pc.mu.Lock()
    restart,all:=pc.restartBytes,pc.bytes
    if restart<0||restart>pc.budget/8||all>pc.budget||all<restart{t.Error("directory accounting")}
    pc.mu.Unlock()
    fmt.Printf("work kept=%d total=%d '''+' '.join(n+'=%d' for n in names)+'''\\n",restart,all,'''+','.join('seeks.'+n+'.Load()' for n in names)+')')
(out/'zeros3_astra_lab_test.go').write_text(s.rstrip()+'\n}\n')
