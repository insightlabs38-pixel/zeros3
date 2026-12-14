from pathlib import Path
import sys

a,b=map(Path,sys.argv[1:])
src=a.read_text()
s=src.replace("ma3277Order[J any](jobs []J, key func(J) ([32]byte, *authRecord), selective bool)", "ma3283Order[J any](jobs []J, key func(J) ([32]byte, *authRecord))")
assert "func ma3283Order" in s
i=s.index("\tn := len(jobs)")
j=s.index("\n\ttype edge struct",i)
s=s[:i]+'''\tn := len(jobs)
    if n<8192 || n>math.MaxInt32/4 {return bodyProofOrder(jobs,key)}
    maxSelective:=min(4096,n/8)
    at:=make(map[[32]byte]int32)
    selective:=true
Selector:
    for _,j:=range jobs{
        if _,rec:=key(j); rec!=nil {
            for _,b:=range rec.Bases {
                prior:=at[b.SHA]
                if prior==0 && len(at)==maxSelective {
                    selective=false
                    break Selector
                }
                // Negative holds the number of declarations until the
                // first actual record carrying that digest is found.
                at[b.SHA]=prior-1
            }
        }
    }
    liveEstimate:=0
    if selective {
        if len(at)==0 {
            out:=make([]int,n)
            for i:=range out {out[i]=i}
            return out
        }
        for i,j:=range jobs{
            sha,_:=key(j)
            if count:=at[sha];count<0{
                liveEstimate+=int(-count)
                at[sha]=int32(i+1)
            }
        }
    }else{
        at=make(map[[32]byte]int32,n)
        for i,j:=range jobs{
            sha,_:=key(j)
            if at[sha]==0 {at[sha]=int32(i+1)}
        }
    }'''+s[j:]
key="edges := []edge{{}} // zero is end of list"
assert s.count(key)==1
s=s.replace(key,"edges := make([]edge, 1, 1+min(n,liveEstimate)) // zero is end of list")
s=src+"\n"+s
b.write_text(s)
