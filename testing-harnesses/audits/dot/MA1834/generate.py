"""Test-only capacity policies for already bounded raw stage windows."""
import sys
from pathlib import Path
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func (s *Store) stageRecordsParallel(")
z=s.index("\nfunc ",a+1)
v=s[a:z]
old="var slabs [2][]byte"
assert v.count(old)==1
v=v.replace(old,'''var slabs [2][]byte
 var planned [2]int
 if ma1834CapMode==2 && len(borrow)>0 && borrow[0]!=nil && tmpl==nil {
  for lo,slot:=0,0;lo<len(batch);slot=1-slot{
   hi:=windowEnd(lo)
   n:=0
   for j:=lo;j<hi;j++{
    if batch[j].size<=0 || batch[j].size>stageWindowBytes { n=0;break }
    n+=int(batch[j].size)+packRecordHeaderSize
   }
   planned[slot]=max(planned[slot],n)
   lo=hi
  }
 }''')
old="slabs[slot] = make([]byte, n)\n\t\t\t\tma1828Bytes.Add(int64(n))"
assert v.count(old)==1
v=v.replace(old,'''capacity:=n
    switch ma1834CapMode {
    case 1:
     const quantum = 256<<10
     capacity=min((n+quantum-1)&^(quantum-1),stageWindowBytes+stageWindowRecords*packRecordHeaderSize)
    case 2:
     capacity=max(n,planned[slot])
    }
    slabs[slot]=make([]byte,n,capacity)
    ma1828Bytes.Add(int64(capacity))''')
p.write_text(s[:a]+"var ma1834CapMode int\n\n"+v+s[z:])
