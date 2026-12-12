"""Test-only workspace for the existing serial leg of private raw staging."""
from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
old="slabs [2][]byte"
# gofmt aligns pointer type usage with fields named read and slabs.
if old not in s:
 old="slabs [2][]byte" # strict matching after generated source formatting
assert s.count(old)==1,old
s=s.replace(old,old+"\n serial []byte")
a=s.index("func (s *Store) stagePackWithin(")
z=s.index("\nfunc ",a+1)
v=s[a:z]
old="data, err := read(c.sum)"
assert v.count(old)==1
v=v.replace(old,'''var data []byte
   var err error
   if ma1853Mode && comp==nil && len(borrow)>0&&borrow[0]!=nil && c.size>=16<<10 && c.size<=maxPackedChunkBytes {
    w:=borrow[0]
    if need:=int(c.size)+packRecordHeaderSize;cap(w.serial)<need{
     n:=min(maxPackedChunkBytes+packRecordHeaderSize,(need+32767)&^32767)
     w.serial=make([]byte,n)
     ma1853Reserved.Add(int64(n))
    }
    data,err=w.read(c.sum,w.serial)
    ma1853Borrowed.Add(1)
   }else{
    data,err=read(c.sum)
   }''')
s=s[:a]+"var ma1853Mode bool\n\n"+v+s[z:]
s=s.replace("stageBorrow.slabs = [2][]byte{}","stageBorrow.slabs = [2][]byte{}\n stageBorrow.serial=nil")
p.write_text(s)
