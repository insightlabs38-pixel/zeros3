#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def edit(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
i=s.index('type packHandles struct {')
j=s.index('\n}',i)
s=s[:j]+'\n\texpected103 int64'+s[j:]
i=s.index('func (s *Store) casReadInternal(')
j=s.index('// looseDigest145',i)
f=s[i:j]
old='data, err = os.ReadFile(s.chunkPath(sum))'
assert f.count(old)==1
f=f.replace(old,'''if h!=nil && h.data165!=nil && h.expected103>0 && h.expected103<=cdcMaxChunkSize {
				data,err=readLooseScratch103(s.chunkPath(sum),h)
			} else {data,err=os.ReadFile(s.chunkPath(sum))}''')
s=s[:i]+f+s[j:]
i=s.index('// looseDigest145')
s=s[:i]+'''// readLooseScratch103 uses an owned buffer and an authoritative length hint
// for capacity only. CAS still checks the digest of every byte returned.
func readLooseScratch103(path string,h *packHandles)([]byte,error){
	n:=h.expected103
	if n<1||n>cdcMaxChunkSize{return os.ReadFile(path)}
	f,e:=os.Open(path)
	if e!=nil{return nil,e}
	defer f.Close()
	data:=h.data165.buffer(&h.data165.stored,int(n)+1,1)
	got,e:=io.ReadFull(f,data)
	if e==io.EOF||e==io.ErrUnexpectedEOF{return data[:got],nil}
	if e!=nil{return nil,e}
	_ = f.Close()
	return os.ReadFile(path)
}

'''+s[i:]
i=s.index('func (m *multipartReader) Read(')
j=s.index('// buildManifestV1FromRefs',i)
f=s[i:j]
x='data, err := m.s.casReadH(sum, nil, &m.handles)'
assert f.count(x)==1
f=f.replace(x,'m.handles.expected103=ref.Length\n\t\t'+x)
sys.stdout.write(s[:i]+f+s[j:])
