from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
for method in ("put","add"):
    i=s.index("func (t *digestTable) "+method+"(")
    j=s.index("\n}\n",i)+3
    old=s[i:j]
    args=f"t.{method}BeforeMA4920(sum,length)"
    if method=="put":
        dispatch="if !digestLazyMA4920.Load(){"+args+";return}"
    else:
        dispatch="if !digestLazyMA4920.Load(){return "+args+"}"
    shared=old[:old.index("\n")+1]+dispatch+"\n"
    new=old[old.index("\tfor h :="):].rstrip()
    new=new.replace("		if p == 0 {","""		if p == 0 {
            if 2*(len(t.keys)+1)>len(t.slots){
                t.grow()
                break
            }""",1)
    assert new.count("t.grow()")==1
    m=old.replace(method+"(",method+"BeforeMA4920(",1)
    m+="\n"+shared+"for {\n"+new+"\n}\n"
    s=s[:i]+m+s[j:]
anchor="func (t *digestTable) grow() {\n"
assert s.count(anchor)==1
s=s.replace(anchor,"var digestLazyMA4920 atomic.Bool\nvar digestGrowsMA4920 atomic.Int64\n\n"+anchor+"\tdigestGrowsMA4920.Add(1)\n")
q.write_text(s)
