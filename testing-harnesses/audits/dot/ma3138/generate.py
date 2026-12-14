from pathlib import Path
import sys
p=Path(sys.argv[1]).read_text()
needle='func (g *rgGraph) warmPass('
a=p.index(needle)
helper='''
var ma3138Enabled bool
var ma3138Admitted,ma3138Rejected,ma3138Raw atomic.Int64

func ma3138TryBudget(used *atomic.Int64, n, limit int64) bool {
    if !ma3138Enabled { return used.Add(n)<=limit }
    for {
        before:=used.Load()
        if n>limit-before { return false }
        if used.CompareAndSwap(before,before+n) { return true }
    }
}

'''
p=p[:a]+helper+p[a:]
x='''		if triBytes.Add(n) > rgPredictBytes {
			tri[i], triP[i] = nil, nil
		}'''
y='''        if !ma3138TryBudget(&triBytes,n,rgPredictBytes){
            tri[i],triP[i]=nil,nil
            if n>0{ma3138Rejected.Add(1)}
        }else{
            ma3138Admitted.Add(n)
            for _,ops:=range tri[i]{
                ma3138Raw.Add(int64(cap(ops))*56)
            }
        }'''
assert p.count(x)==1
Path(sys.argv[2]).write_text(p.replace(x,y,1))
