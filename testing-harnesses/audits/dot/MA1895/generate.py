"""DF79 exact tombstone input sizing and output slice reservation, independently."""
from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
a=s.index("func readAuthSimilarityTombstones(")
b=s.index("func reuseAuthSimilarityCatalog(",a)
v=s[a:b]
old="data, err := io.ReadAll(io.LimitReader(f, int64(size)+1))"
assert v.count(old)==1
v=v.replace(old,"""limited:=io.LimitReader(f,int64(size)+1)
 var data []byte
 sized:=false
 if ma1895Mode&1!=0 && size>=1024{
  if fi,e:=f.Stat();e==nil && fi.Mode().IsRegular() && fi.Size()==int64(size){
   var b bytes.Buffer
   b.Grow(size+bytes.MinRead)
   _,err=b.ReadFrom(limited)
   data=b.Bytes()
   sized=true
  }
 }
 if !sized{data,err=io.ReadAll(limited)}""")
old="var prev uint32"
assert v.count(old)==1
v=v.replace(old,"""if ma1895Mode&2!=0 && report.Tombstones>=8{
  report.retired=slices.Grow(report.retired,int(report.Tombstones))
 }
 var prev uint32""")
p.write_text(s[:a]+"var ma1895Mode int\n\n"+v+s[b:])
