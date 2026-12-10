from pathlib import Path
p=Path(__file__).resolve().parent;r=p.parent
s=(r/'ma1140/src/zeros3.go').read_text()
old=(r/'ma1138/src/zeros3.go').read_text()
a=old.index('func ma1138Prepare(');b=old.index('\n}',a)+2
probe=old[a:b].replace('func ma1138Prepare(','func ma1141Probe(',1)
probe=probe.replace('call, err := env.open(r.Rep)','ma1141Extra.Add(1)\n call, err:=env.open(r.Rep)',1)
tag='func (c *repReadCache) ma1140Promote'
a=s.index(tag)
mark=s.rfind('// Compact only',0,a)
assert mark>=0
s=s[:mark]+probe+'\n\n'+s[mark:]
def add(old,new):
 global s
 assert s.count(old)==1,old
 s=s.replace(old,new,1)
add('cache.putRoot(root, fi.Size(), sig)','if ma1141Mode.Load()==1 && root.ObjSize==man.TotalLength&&hex.EncodeToString(root.ObjSHA[:])==man.ObjectSHA256{ma1141Probe(s,root)}\n cache.putRoot(root, fi.Size(), sig)')
add('if manifestRoot {\n\t\t\ts.repCache().ma1140Promote(root, call.Rep)\n\t\t}', 'if manifestRoot && ma1141Mode.Load()==2 && s.repCache().ma1140Promote(root,call.Rep){ma1141Promotions.Add(1)}')
a=s.index('func (s *Store) repOpenEnvReader(');b=s.index('\n}',a)+2
part=s[a:b]
key='} else {\n\t\tcall, err := env.open(root.Rep)'
assert part.count(key)==1
s=s[:a]+part.replace(key,'} else {\n ma1141Ordinary.Add(1)\n call, err := env.open(root.Rep)',1)+s[b:]
add('if repSourceObserver != nil {\n\t\trepSourceObserver(src.stats, src.codec)','ma1141SourceBytes.Add(src.stats.StoredBytes)\n if repSourceObserver != nil {\n\t\trepSourceObserver(src.stats, src.codec)')
(p/'src/zeros3.go').write_text(s)
test=(r/'ma1138/src/ma1138_test.go').read_text()
a=test.index('type ma1138Case');b=test.index('func TestMA1138SignedSparseDescriptors')
(p/'src/ma1141_test.go').write_text('package main\nimport("bytes";"crypto/sha256";"encoding/binary";"fmt";"os";"runtime";"sync/atomic";"syscall";"testing")\n'+test[a:b].replace('ma1138','ma1141')+(p/'bench.go.txt').read_text())
