"""Read-size hint and map reservation, separately, for canonical rep roots."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
i=s.index("func (s *Store) loadRepRoot(")
j=s.index("// retireRepRoot",i)
v=s[i:j]
a="data, err := io.ReadAll(io.LimitReader(f, repMaxRootSize+1))"
assert v.count(a)==1
v=v.replace(a,"""limited:=io.LimitReader(f,repMaxRootSize+1)
 var data []byte
 if ma1901Mode&1!=0 && info.Mode().IsRegular() && info.Size()>=512 && info.Size()<=1<<20{
  var b bytes.Buffer
  b.Grow(int(info.Size())+bytes.MinRead)
  _,err=b.ReadFrom(limited)
  data=b.Bytes()
 }else{
  data,err=io.ReadAll(limited)
 }""")
s=s[:i]+"var ma1901Mode int\n\n"+v+s[j:]
i=s.index("func unmarshalRepRoot(")
j=s.index("// ---- root storage",i)
v=s[i:j]
a="var prev [32]byte"
assert v.count(a)==1
v=v.replace(a,"""if ma1901Mode&2!=0 && nd>=8{
  r.Descs=make(map[[32]byte]*repDesc,min(nd,4096))
 }
 var prev [32]byte""")
p.write_text(s[:i]+v+s[j:])
