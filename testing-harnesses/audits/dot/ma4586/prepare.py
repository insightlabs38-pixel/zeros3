from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
s=s.replace('TestMA4546VerifiedFlight','TestMA4586VerifiedFlight')
s=s.replace('len(want.entries)','len(want.headers)/remoteReadIndexEntry')
s=s.replace('reflect.DeepEqual(got.entries, want.entries)','reflect.DeepEqual(got,want)')
s=s.replace('reflect.DeepEqual(x.entries,want.entries)','reflect.DeepEqual(x,want)')
s=s.replace('c.used -= r.bytes','c.used -= r.residentBytes()').replace('c.used-=r.bytes','c.used-=r.residentBytes()')
s=s.replace('reflect.TypeFor[remoteReadEntry]().Size() * uintptr(cap(want.entries))','reflect.TypeFor[int]().Size() * uintptr(cap(want.starts))')
assert '.entries' not in s
b.write_text(s)
