from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
k="func bodyProofOrder[J any](jobs []J, key func(J) ([32]byte, *authRecord)) []int {"
assert s.count(k)==1
r="var ma3272FlatOrder atomic.Bool\n\n"
s=s.replace(k,r+k+'''
    if ma3272FlatOrder.Load(){
        flat:=true
        for _,job:=range jobs{
            _,rec:=key(job)
            if rec!=nil && len(rec.Bases)>0{flat=false;break}
        }
        if flat{
            order:=make([]int,len(jobs))
            for i:=range order{order[i]=i}
            return order
        }
    }''')
b.write_text(s)
