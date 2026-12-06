from pathlib import Path
import sys
base,inc,output=sys.argv[1:]
s=Path(base).read_text()
a=s.index('type repIXRefSpool struct {');z=s.index('\n// Port source: zeros3-z3/idxref/window.go',a)
f=s[a:z]
f=f.replace('type repIXRefSpool struct {','''type repIXRefSpool struct {
	lr62Codec uint8
	lr62Prev int64
	lr62Header [32]byte
	lr62Write [64]byte''')
f=f.replace('return &repIXRefSpool{f: f,','return &repIXRefSpool{lr62Codec:lr62Mode,f: f,',1)
a0=f.index('func (s *repIXRefSpool) Append(')
f=f[:a0]+f[a0:].replace('\n\th := s.header[:]','\n\tif s.lr62Codec>=lr62Delta{return s.lr62Append(pos,stream,class,b)}\n\th := s.header[:]',1)
x=f.index('\n\tfor _, p := range [][]byte{h[:], b}')
y=f.index('\n\ts.size += int64(len(b)) + 14',x)
f=f[:x]+'''
	if s.lr62Codec==lr62FixedJoin {
		if e:=s.lr62Join(h,b);e!=nil{return e}
	}else{'''+f[x:y]+'''
	}'''+f[y:]
f=f.replace('\n\ts.readCount = 0','\n\ts.readCount = 0\n\ts.lr62Prev=0',1)
a0=f.index('func (s *repIXRefSpool) Next(')
f=f[:a0]+f[a0:].replace('\n\th := s.header[:]','\n\tif s.lr62Codec>=lr62Delta{return s.lr62Next()}\n\th := s.header[:]',1)
Path(output).write_text(s[:a]+f+'\n'+Path(inc).read_text()+s[z:])
