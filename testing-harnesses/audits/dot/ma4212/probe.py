from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace('MA4196','MA4212')
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
# Keep one cold session. The logical span set is independent of chunk-cache temperature.
i=s.index('func TestMA4212Warm(');j=s.index('func ma4172RealHistory(',i)
s=s[:i]+s[j:]
one('[]string{"cdc", "stock", "window32", "window16"}','[]string{"cdc","stock","window16"}')
one('const key = "evidence/trajectory.safetensors"','''originals:=map[ncNumcoreID]*ncNumcoreLayout{}
    for _,v:=range versions {
        lay,e:=authZN7Layout(bytes.NewReader(v),int64(len(v)))
        mustOK(t,e)
        originals[ncNumcoreID(sha256.Sum256(v))]=lay
    }
    const key = "evidence/trajectory.safetensors"''')
one('var shadowBytes, uniformBytes int64','var shadowBytes, uniformBytes int64\n tape:=&ma4212Tape{}')
one('defer ma4172IO.Store(nil)','''defer ma4172IO.Store(nil)
    if !ma4212Active.CompareAndSwap(nil,tape){t.Fatal("overlapping audit tape")}
    defer ma4212Active.Store(nil)''')
one('hitDelta := l.s.ccache.stats().Hits - startHits','''var root *ncNumcoreObject
    if shadow!=nil{root=shadow.obj}
    base,oldQuote,input,jobs,native:=ma4212Replay(t,tape,root,originals)
    if zn && native==0{t.Fatal("missing native ZN7 reads")}
    if zn {t.Logf("MA4212 base family=%s mode=%s width=%d logical=%d same_offset=%d actual_decode_input=%d dependency_windows=%d native_decode_calls=%d",family,mode,width,base,oldQuote,input,jobs,native)}
    hitDelta := l.s.ccache.stats().Hits - startHits''')
b.write_text(s)
