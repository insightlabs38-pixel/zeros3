from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("4136","4156")
def put(x,y):
    global s
    assert s.count(x)==1,x
    s=s.replace(x,y)
put("func TestMA4156RealHistory(t *testing.T) {","""func TestMA4156Cold(t *testing.T){
    t.Setenv("ZEROS3_CHUNK_CACHE_MIB","0")
    ma4156RealHistory(t,false)
}
func TestMA4156Warm(t *testing.T){
    t.Setenv("ZEROS3_CHUNK_CACHE_MIB","32")
    ma4156RealHistory(t,true)
}
func ma4156RealHistory(t *testing.T,warm bool) {""")
put("l.s.SetAuthorityCache(0)","""l.s.SetAuthorityCache(0)
                    l.s.SetWindowCache(0)
                    if l.s.ccache.enabled()!=warm{t.Fatal("wrong verified chunk cache policy")}
                    if l.s.ccache.stats().Budget!=0&&!warm{t.Fatal("cold verified chunk store not disabled")}""")
put("var acc ma4156Reads","var acc ma4156Reads\n                            startHits:=l.s.ccache.stats().Hits")
put('if acc.packBytes.Load()+acc.looseBytes.Load()==0{t.Fatal("read path was not observed")}',
    '''hitDelta:=l.s.ccache.stats().Hits-startHits
                            if acc.packBytes.Load()+acc.looseBytes.Load()==0&&(!warm||hitDelta<=0){
                                t.Fatal("unobserved request class despite exact response",family,mode,i,width,warm,hitDelta)
                            }''')
put("MA4156 load family=%s mode=%s","MA4156 load family=%s mode=%s warm=%v")
put("loose_calls=%d", "loose_calls=%d cache_hits=%d")
put("family,mode,i,form,depth,zn,width,trials,","family,mode,warm,i,form,depth,zn,width,trials,")
put("acc.looseBytes.Load(),acc.looseCalls.Load())","acc.looseBytes.Load(),acc.looseCalls.Load(),hitDelta)")
b.write_text(s)
