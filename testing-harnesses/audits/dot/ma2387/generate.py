from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('type rgWinEnt struct');z=s.index('// windowedOpts encodes',a);q=s[a:z]
def sub(x,y):
 global q
 assert q.count(x)==1,(x,q.count(x))
 q=q.replace(x,y)
sub('type rgWinEnt struct {','''type ma2387Count struct {
 noReuse, reuse int
 noReuseBytes, reuseBytes int64
}
var ma2387Trace struct{
 sync.Mutex
 count [3]ma2387Count
}
func ma2387Drop(e *rgWinEnt) {
 ma2387Trace.Lock()
 defer ma2387Trace.Unlock()
 k:=rgWinRank(e.k.kind)
 n:=&ma2387Trace.count[k]
 if e.ma2387Hits==0{n.noReuse++;n.noReuseBytes+=e.cost}else{n.reuse++;n.reuseBytes+=e.cost}
}
type rgWinEnt struct {
 ma2387Hits int''')
sub('if e := p.m[k]; e != nil {\n\t\te.refs++','if e := p.m[k]; e != nil {\n        e.ma2387Hits++\n\t\te.refs++')
sub('delete(p.m, v.k)\n\tp.used -= v.cost','ma2387Drop(v)\n\tdelete(p.m, v.k)\n\tp.used -= v.cost')
sub('delete(p.m, k)\n\tp.used -= e.cost\n\te.gone = true\n\treturn e.src, e.ends','e.ma2387Hits++\n\tma2387Drop(e)\n\tdelete(p.m, k)\n\tp.used -= e.cost\n\te.gone = true\n\treturn e.src, e.ends')
sub('if e.refs == 0 {\n\t\t\tdelete(p.m, k)','if e.refs == 0 {\n            ma2387Drop(e)\n\t\t\tdelete(p.m, k)')
p.write_text(s[:a]+q+s[z:])
