from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
o='type packHandles struct {'
assert s.count(o)==1
s=s.replace(o,'''type packHandles struct {
	// A private synchronous consumer may loan one reusable record buffer.
	// Any raw payload returned through it expires when the next read starts.
	listRecordScratch *[]byte''')
a=s.index('func (st *packState) readPackedRecord(');b=s.index('// decodePackPayload turns',a)
q=s[a:b]
o='buf := make([]byte, rh+int64(loc.stored))'
assert q.count(o)==1
q=q.replace(o,'''n:=rh+int64(loc.stored)
	var buf []byte
	if s:=h; s!=nil && s.listRecordScratch!=nil && n<=64<<10 {
		p:=s.listRecordScratch
		*p=slices.Grow((*p)[:0],int(n))[:int(n)]
		buf=*p
	}else{
		buf=make([]byte,n)
	}''')
s=s[:a]+q+s[b:]
a=s.index('func (srv *Server) handleListObjectsV2');b=s.index('// xmlAppendListKey',a)
q=s[a:b]
o='h := &packHandles{fds: &srv.store.fds}'
assert q.count(o)==1
q=q.replace(o,o+'''
	var scratch []byte
	if ma1671Scratch && len(page.contents)>=16{h.listRecordScratch=&scratch}''')
s=s[:a]+'var ma1671Scratch bool\n\n'+q+s[b:]
p.write_text(s)
