import sys
from pathlib import Path
p,q,t=map(Path,sys.argv[1:])
s=p.read_text()
a=s.index('func (srv *Server) handleListObjectsV2(')
z=s.index('// xmlAppendListKey',a)
before=s[a:z]
t.write_text('package main\nimport ("net/http"; "encoding/xml")\n'+before.replace('handleListObjectsV2(', 'ma4300StockList(',1).replace('srv.store.manifestCreatedAt(obj.entry, h)','srv.store.ma4300StockCreatedAt(obj.entry, h)'))
m='h := &packHandles{fds: &srv.store.fds}'
assert before.count(m)==1
now=before.replace(m, 'h := &packHandles{fds: &srv.store.fds, scratch:true}\n\treleaseScratch:=func(){h.buf,h.out=nil,nil}')
m='''		if merr != nil {
			writeS3Error'''
assert now.count(m)==1
now=now.replace(m,'''		if merr != nil {
			releaseScratch()
			writeS3Error''')
m='\twriteXMLBody(w, http.StatusOK'
assert now.count(m)==1
s=s[:a]+now.replace(m,'\treleaseScratch()\n'+m)+s[z:]
m='''man, err := s.readVerifiedManifestAs(obj.manifestUUID, obj.manifestSHA256, h, false, false)
	h.close()
	return man.CreatedAt, err'''
assert s.count(m)==1
s=s.replace(m,m.replace('\n\treturn', '\n\tif h != nil && cap(h.buf)+cap(h.out)>256<<10 {h.buf,h.out=nil,nil}\n\treturn'))
old=t.read_text().replace('"encoding/xml")','"encoding/xml"; "time")')
old+='''
func (s *Store) ma4300StockCreatedAt(obj *objectEntry, h *packHandles) (time.Time, error) {
    if sm := s.mcache.peek(obj.manifestSHA256, obj.manifestUUID); sm != nil {return sm.man.CreatedAt, nil}
    '''+m+'''
}
'''
t.write_text(old)
q.write_text(s)
