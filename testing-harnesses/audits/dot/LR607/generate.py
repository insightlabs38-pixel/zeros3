"""Test-only dictionary screen sizing after identical exact coverage checks."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("type ctxCover struct {")
z=s.index("// complete reports whether every context byte",a)
v=s[a:z]
def sub(old,new,n=1):
 global v
 assert v.count(old)==n,(n,v.count(old),old)
 v=v.replace(old,new)
sub("seen []atomic.Uint64","seen []atomic.Uint64\n probe atomic.Uint64\n filterShift uint")
sub("var ma1836CoverMode int","var ma1836CoverMode int\nvar lr607BitsPerWindow int")
sub("c := &ctxCover{",'''filterLog:=ctxCoverFilterLog
 if lr607BitsPerWindow>0 {
  // Cap at the incumbent. A small floor avoids pathological occupancy
  // for short contexts; this screen must not authorize a match.
  filterLog=min(int(filterLog),max(10,bits.Len(uint((len(ctx)-w+1)*lr607BitsPerWindow-1))))
 }
 c := &ctxCover{filterShift:uint(64-filterLog),''')
sub("make([]uint64, 1<<ctxCoverFilterLog/64)","make([]uint64, 1<<filterLog/64)")
sub("h >> (64 - ctxCoverFilterLog)","h >> c.filterShift",3)
sub("var found []int32","var found []int32\n var probes uint64")
sub("for _, p := range c.pos[h] {","for _, p := range c.pos[h] {",2)
pos=v.index("for _, p := range c.pos[h] {")
v=v[:pos]+"probes++\n"+v[pos:]
sub("c.mu.Lock()","c.probe.Add(probes)\n c.mu.Lock()")
p.write_text(s[:a]+v+s[z:])
