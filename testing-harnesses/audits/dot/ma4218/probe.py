from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text().replace("MA4208","MA4218")
def put(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
i=s.index('func TestMA4218Warm(');j=s.index('func ma4172RealHistory(',i)
s=s[:i]+s[j:]
put('[]string{"cdc", "stock", "pieces", "layout"}','[]string{"stock","pieces","layout"}')
put('rep, e = l.s.AuthorityOptimize(context.Background(), p)','''p.Pareto=[]float64{0,10,20,40,80,160,320,640,1280,2560,5120}
    var frontier []ma4218Row
    if !ma4218Sink.CompareAndSwap(nil,&frontier){t.Fatal("frontier already live")}
    func(){
        defer ma4218Sink.Store(nil)
        rep,e=l.s.AuthorityOptimize(context.Background(),p)
    }()
    ma4218Report(t,frontier,p,family,mode)''')
b.write_text(s)
