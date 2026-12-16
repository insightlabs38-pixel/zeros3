from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4224 ","MA4234 ").replace("TestMA4224","TestMA4234").replace("ZEROS3_MA4224_DIR","ZEROS3_MA4234_DIR")
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
i=s.index('p.Pareto = []float64{');j=s.index('\n',i)
s=s[:i]+'''p.ReadWeight=360
    p.Pareto=[]float64{360}'''+s[j:]
one('func ma4172RealHistory(t *testing.T, warm bool) {','''func TestMA4234Warm(t *testing.T) {
    t.Setenv("ZEROS3_CHUNK_CACHE_MIB","32")
    ma4172RealHistory(t,true)
}
func ma4172RealHistory(t *testing.T,warm bool){''')
one('containers := zn7Containers(t, l.s)','''containers := zn7Containers(t, l.s)
    if mode=="base-layout"{
        if containers!=0{t.Fatalf("deterministic weight 360 retained ZN7 under corrected dependency pricing: %d",containers)}
    }else if containers!=1{t.Fatalf("baseline at weight 360 switched away unexpectedly: %d",containers)}''')
b.write_text(s)
