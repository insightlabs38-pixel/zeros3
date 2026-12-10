from pathlib import Path
p=Path(__file__).resolve().parent
r=p.parent
s=(r/'ma1129/src/zeros3.go').read_text().replace('ma1129','lr426')
(p/'src/zeros3.go').write_text(s)
t=(r/'ma1129/src/ma1129_test.go').read_text().replace('ma1129','lr426')
a=t.index('type fixture struct')
b=t.index(' aux:=',a) if ' aux:=' in t[a:] else t.index('\n\taux :=',a)
prefix=t[t.index('var lr426Mode'):t.index('func TestMA1129')]
setup=t[a:b]
(p/'src/lr426_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"fmt";"os";"runtime";"sync/atomic";"syscall";"testing")\n'+prefix+'''func TestLR426FixedBudget(t *testing.T){
 useLooseLayout(t,"window and recipe cap split")
 l:=newAuthLab(t);defer l.close()
 v:=b8Tree(51,14)
 gzipNames:=[]string{"window-a.tar.gz","window-b.tar.gz","window-c.zip"}
 l.put(gzipNames[0],b8Gzip(t,b8Tar(t,v,1),6))
 l.put(gzipNames[1],b8Gzip(t,b8Tar(t,b8Edit(v,4),2),6))
 l.put(gzipNames[2],b8Zip(t,v))
 l.reclaim()
 b8Optimize(t,l,OptimizePolicy{})
 l.reclaim()
 l.s.rep.hardCodecs.Store(true)
 '''+setup+(p/'bench.go.txt').read_text())
