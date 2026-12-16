from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4212","MA4226")
def put(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
put('[]string{"cdc", "stock", "window16"}','[]string{"stock","fresh","reuse","fresh16","reuse16"}')
put('mode == "window16"','mode == "fresh16" || mode == "reuse16"')
put('ma4172Piece.Store(sz)','''ma4226Mode.Store(0)
    if mode=="fresh" || mode=="fresh16"{ma4226Mode.Store(1)}
    if mode=="reuse" || mode=="reuse16"{ma4226Mode.Store(2)}
    defer ma4226Mode.Store(0)
    ma4226High.Store(0)
    ma4172Piece.Store(sz)''')
a=s.index('var root *ncNumcoreObject')
j=s.index('hitDelta :=',a)
s=s[:a]+'''var calls,rawCalls int
    var baseBytes,input int64
    for _,e:=range tape.list {
       if e.target{calls++;input+=e.n}else{rawCalls++;baseBytes+=e.n}
    }
    if zn&&calls==0{t.Fatal("missing numeric range read")}
    if ma4226High.Load()>1<<20{t.Fatal("window cache above experiment cap",ma4226High.Load())}
    if !zn&&(calls!=0||rawCalls!=0){t.Fatal("nonnumeric control pulled a typed base")}
    if zn {t.Logf("MA4226 cache family=%s mode=%s width=%d raw_base=%d raw_calls=%d input=%d decode_calls=%d high_cache=%d",family,mode,width,baseBytes,rawCalls,input,calls,ma4226High.Load())}
    '''+s[j:]
# Keep input manifest structures and signed fixture workload unchanged.
b.write_text(s+'''
var ma4226Mode atomic.Int32
var ma4226High atomic.Int64
func ma4226Observe(n int64){
   for old:=ma4226High.Load();n>old;old=ma4226High.Load(){
       if ma4226High.CompareAndSwap(old,n){return}
   }
}
''')
