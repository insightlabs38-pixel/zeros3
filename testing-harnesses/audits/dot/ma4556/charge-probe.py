from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
assert s.count('c.used+ri.bytes')==1
assert s.count('c.used -= c.m[v].bytes')==1
s=s.replace('c.used+ri.bytes','c.used+ma4556Charge(ri)').replace('c.used -= c.m[v].bytes','c.used -= ma4556Charge(c.m[v])')
s=s.replace('"path/filepath"','"reflect"\n\t"path/filepath"',1)
s+='''
var ma4556CorrectCharge bool
func ma4556Charge(x *remoteReadIndex) int64 {
 if ma4556CorrectCharge {
  return x.bytes + int64(cap(x.entries)*int(reflect.TypeFor[remoteReadEntry]().Size()))
 }
 return x.bytes
}
'''
b.write_text(s)
