from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index("func repCLDecodeFrom(")
j=s.index("var bodySource",i) if "var bodySource" in s[i:i+25000] else s.index("bodySource :=",i)
k=s.index("bodies = append(bodies, bi)",j)+len("bodies = append(bodies, bi)")
p=s[i:k]
def put(x,y):
    global p
    assert p.count(x)==1,x
    p=p.replace(x,y)
put("var ls []repCLlent",'''var ls []repCLlent
    if ma4078Mode&1!=0{
        n:=len(c.Blobs)+1
        for _,s:=range slots{
            if s.Sp==repCLSpLayout||s.Self>=0&&s.Sp==repCLSpRow{n++}
        }
        ls=make([]repCLlent,0,n)
    }''')
put("var extra []int",'''var extra []int
    bodyCount:=0''')
put("lv[i] = v",'''lv[i] = v
        if ma4078Mode&2!=0 && ls[i].kind==0 && slots[ls[i].slot].Lay==repCLLRVA && v>>1!=1{
            bodyCount++
        }''')
put("bodies = append(bodies, bi)",'''if ma4078Mode&2!=0 && len(bodies)==cap(bodies){
        // Only reserve ahead of accepted geometry by a bounded factor,
        // never reserve the whole count merely because the layout says so.
        n:=min(1<<18, bodyCount,max(64,2*len(bodies)))
        if n>len(bodies){
            next:=make([]repCLBodyInfo,len(bodies),n)
            copy(next,bodies)
            bodies=next
        }
    }
    bodies = append(bodies, bi)''')
b.write_text(s[:i]+p+s[k:])
