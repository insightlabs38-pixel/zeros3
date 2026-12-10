from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'ma1138/src/zeros3.go').read_text()
o='func ma1138Prepare(s *Store, r *repRoot) {'
assert s.count(o)==1
s=s.replace(o,o+'\n if !ma1139Sparse.Load(){return}',1)
a=s.index('func ma1138Prepare(');b=s.index('\n}',a)+2;t=s[a:b]
old='call, err := env.open(r.Rep)'
assert t.count(old)==1
s=s[:a]+t.replace(old,'ma1139Probes.Add(1)\n '+old,1)+s[b:]

(p/'src/zeros3.go').write_text(s)
test=(r/'ma1138/src/ma1138_test.go').read_text()
a=test.index('type ma1138Case');b=test.index('func TestMA1138SignedSparseDescriptors')
f=test[a:b].replace('ma1138','ma1139')
body=(p/'bench.go.txt').read_text()
(p/'src/ma1139_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"encoding/binary";"fmt";"runtime";"sync/atomic";"syscall";"testing")\n'+f+body)
