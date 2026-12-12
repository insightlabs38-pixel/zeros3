"""Test-only: private raw input scratch for the two deep object-check scans."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
anchor="func() *packHandles { return &packHandles{} }"
for func,condition in (
 ("func (s *Store) checkChunksProven(","deep && ma1857Mode&1!=0"),
 ("func (s *Store) verifyWholeObjects(","ma1857Mode&2!=0"),
):
 a=s.index(func)
 z=s.index("\nfunc ",a+1)
 v=s[a:z]
 assert v.count(anchor)==1,func
 v=v.replace(anchor,'''func()*packHandles{
   h:=&packHandles{}
   if '''+condition+'''{h.verifyScratch=new([]byte)}
   return h
 }''')
 s=s[:a]+v+s[z:]
p.write_text(s.replace("type packHandles struct {","var ma1857Mode int\n\ntype packHandles struct {",1))
