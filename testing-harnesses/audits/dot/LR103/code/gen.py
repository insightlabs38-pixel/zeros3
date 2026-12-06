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
s=s[:j]+'''
	readMode103 uint32
	expected103 int64'''+s[j:]
i=s.index('func (s *Store) casReadInternal(')
j=s.index('// looseDigest145',i)
f=s[i:j]
old='data, err = os.ReadFile(s.chunkPath(sum))'
assert f.count(old)==1
f=f.replace(old,'''if h!=nil && h.readMode103!=0&&h.data165!=nil {
				data,err=readLooseScratch103(s.chunkPath(sum),h)
			} else {data,err=os.ReadFile(s.chunkPath(sum))}''')
s=s[:i]+f+s[j:]
edit('func looseDigest145(','''var partMode102 atomic.Uint32
var partOpens102,partReads102,partFetches102 atomic.Int64
var looseHits103,looseFallback103 atomic.Int64
func readLooseScratch103(path string,h *packHandles)([]byte,error){
	n:=h.expected103
	if n<1||n>cdcMaxChunkSize{return os.ReadFile(path)}
	f,e:=os.Open(path)
	if e!=nil{return nil,e}
	defer f.Close()
	if h.readMode103==2 {
		fi,e:=f.Stat()
		if e!=nil||!fi.Mode().IsRegular()||fi.Size()!=n {looseFallback103.Add(1);return os.ReadFile(path)}
	}
	// Always allow one byte of lookahead. A different-size, short or
	// extended file does not get a shortened digest check.
	data:=h.data165.buffer(&h.data165.stored,int(n)+1,1)
	got,e:=io.ReadFull(f,data)
	if e==io.EOF||e==io.ErrUnexpectedEOF{looseHits103.Add(1);return data[:got],nil}
	if e!=nil{return nil,e}
	looseFallback103.Add(1)
	return os.ReadFile(path)
}
func looseDigest145(''')
start=s.index('func (m *multipartReader) Read(')
end=s.index('// buildManifestV1FromRefs',start)
f=s[start:end]
f=f.replace('for len(m.cur) == 0 {','partReads102.Add(1)\n for len(m.cur) == 0 {',1)
f=f.replace('data, err := m.s.casReadH(sum, nil, &m.handles)','partFetches102.Add(1)\n m.handles.expected103=ref.Length\n data, err := m.s.casReadH(sum, nil, &m.handles)',1)
s=s[:start]+f+s[end:]
edit('reader.handles.ordinary165 = true','reader.handles.ordinary165 = true\n reader.handles.readMode103=partMode102.Load()')
edit('func openPackMode(path string, cached bool) (*packFile, error) {','func openPackMode(path string, cached bool) (*packFile, error) {\n partOpens102.Add(1)')
sys.stdout.write(s)
