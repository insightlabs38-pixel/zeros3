from pathlib import Path
import sys
src,trace,out=map(Path,sys.argv[1:])
base,lab=src.read_text(),trace.read_text()
a=base.index('func (s *Store) findHistoryVersion(')
b=base.index('func (s *Store) headReplicaVersion(',a)
x=lab.index('func (s *Store) findHistoryVersion(')
y=lab.index('func (s *Store) headReplicaVersion(',x)
clean=lab[x:y]
for field in ("    if !ma3173PinRead.Load(){return s.ma3173StockFindHistoryVersion(bucket,key,version)}\n",
              "        if ma3173BeforeRead!=nil{ma3173BeforeRead(s)}\n"):
    assert clean.count(field)==1
    clean=clean.replace(field,'')
assert 'ma3173' not in clean
out.write_text(base[:a]+clean+base[b:])
