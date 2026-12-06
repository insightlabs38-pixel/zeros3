#!/usr/bin/env python3
from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[2] if len(sys.argv)>2 else 'paired'
assert mode in ('paired','handle','fill','both')
def repl(a,b):
 global s
 assert s.count(a)==1,a
 s=s.replace(a,b,1)
i=s.index('type multipartReader struct')
j=s.index('\n}',i)
s=s[:j]+'''
	handle packHandles
	mode uint32
	pending error'''+s[j:]
read='func (m *multipartReader) Read(p []byte) (int, error) {'
prefix=('''var partMode102 atomic.Uint32
var partOpens102, partReads102, partFetches102 atomic.Int64
''' if mode=='paired' else '')
wrapper='''func (m *multipartReader) Read(p []byte) (int,error){
	if m.pending!=nil{e:=m.pending;m.pending=nil;return 0,e}
	if m.mode&2==0||len(p)==0{return m.readSingle102(p)}
	n:=0
	for n<len(p){
		got,e:=m.readSingle102(p[n:])
		n+=got
		if e!=nil {
			if n>0{m.pending=e;return n,nil}
			return n,e
		}
	}
	return n,nil
}

func (m *multipartReader) readSingle102(p []byte) (int,error){'''
if mode=='paired':
 wrapper=wrapper.replace('if m.pending!=nil','partReads102.Add(1)\n\tif m.pending!=nil',1)
 wrapper=wrapper.replace('m.pending=e;return n,nil','m.pending=e;return n,nil',1)
repl(read,prefix+wrapper)
i=s.index('func (m *multipartReader) readSingle102(')
j=s.index('\n}',i)
f=s[i:j]
a='''		data, err := m.s.casRead(sum)'''
b='''		var data []byte
		if m.mode&1!=0 {data,err=m.s.casReadH(sum,nil,&m.handle)}else{data,err=m.s.casRead(sum)}'''
if mode=='paired':b='\t\tpartFetches102.Add(1)\n'+b
assert f.count(a)==1
s=s[:i]+f.replace(a,b,1)+s[j:]
md='partMode102.Load()' if mode=='paired' else {'handle':'1','fill':'2','both':'3'}[mode]
repl('var src io.Reader = &multipartReader{s: s, parts: parts}','''reader := &multipartReader{s:s,parts:parts,mode:'''+md+'''}
		if reader.mode&1!=0 {defer reader.handle.close()}
		var src io.Reader = reader''')
if mode=='paired':
 repl('func openPackMode(path string, cached bool) (*packFile, error) {','func openPackMode(path string, cached bool) (*packFile, error) {\n\tpartOpens102.Add(1)')
sys.stdout.write(s)
