from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func openLocRun(')
k='br := newSectionReader(f, locRunHeader+int64(count)*locRunRow, size, 1<<20)'
assert s.count(k)==1
ns='''limit:=1<<20
	if n:=int(ma2883Limit.Load()); n>0&&r.count>=65536{limit=n}
	br := newSectionReader(ma2883RunReader{f}, locRunHeader+int64(count)*locRunRow, size, limit)'''
s=s.replace(k,ns,1)
d='''var ma2883Limit atomic.Uint32
var ma2883Reads atomic.Uint64

type ma2883RunReader struct{f *os.File}
func (v ma2883RunReader)ReadAt(p []byte,off int64)(int,error){
	ma2883Reads.Add(1)
	return v.f.ReadAt(p,off)
}

'''
Path(sys.argv[2]).write_text(s[:a]+d+s[a:])
