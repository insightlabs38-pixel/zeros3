from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4204","MA4222")
def put(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
put('[]int32{0, -8, -32, -64}', '[]int32{0,-8,-64,-80}')
put('if expectExternal >= 0 && int64(external)', '''if width==-80{
    wantParts=(footerLen-(16<<10)+(64<<10)-1)/(64<<10)+2
    expectExternal=wantParts-1
}
if expectExternal >= 0 && int64(external)''')
put('{"footer-body", footer, footerLen - 8},','''{"client-prefix",footer,footerLen-(16<<10)},
{"footer-body", footer, footerLen - 8},''')
put('got != 11 {','got != 12 {')
put('regular, blocks, files := ma4118Footprint(t, d)','''for _, budget:=range []int64{0,repReadCacheBytes}{
    for _,window:=range []int64{8,16<<10}{
        c:=newRepReadCache(budget)
        l.s.rep.rc.Store(c)
        positions:=[]byteRange{{int64(len(raw))-window,int64(len(raw))-1},{footer,int64(len(raw))-window-1}}
        reads:=[2]int64{}
        routes:=l.s.rep.rangeReads.Load()
        func(){
          var part int
          repSourceObserver=func(st repReadStats,_ repCodecTrace){reads[part]+=st.StoredBytes}
          defer func(){repSourceObserver=nil}()
          for j,span:=range positions{
            part=j
            _,_,got,e:=l.s.GetObjectRange("b",f.File,span)
            mustOK(t,e)
            if !bytes.Equal(got,raw[span.start:span.end+1]){t.Fatal("paired client range differs",span)}
          }
        }()
        if l.s.rep.rangeReads.Load()-routes!=2{t.Fatal("paired ranges lost native routing")}
        t.Logf("MA4222 pair fixture=%s width=%d parsed_cache=%d first=%d part1=%d part2=%d sum=%d parsed_hits=%d",f.File,width,budget,window,reads[0],reads[1],reads[0]+reads[1],c.hits.Load())
    }
}
regular, blocks, files := ma4118Footprint(t, d)''')
# The upstream byteRange uses private fields; checked by the run's compile phase.
b.write_text(s)
