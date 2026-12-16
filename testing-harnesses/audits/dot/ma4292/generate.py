import sys
from pathlib import Path
p,q=map(Path,sys.argv[1:])
s=p.read_text()
def one(a,b):
    global s
    assert s.count(a)==1,(a,s.count(a))
    s=s.replace(a,b)
one('type packHandles struct {','type packHandles struct {\n\tma4292Page bool // factor: retain bounded descriptor refs during page assembly')
x='''func (h *packHandles) open(st *packState, pack int32) (*packFile, error) {
	if h.fds != nil {'''
one(x,x+'''
		if h.ma4292Page && h.st != st {
			h.close()
			h.st = st
		}
''')
one('d, err := h.fds.get(st.packs[pack].path)','ma4292Borrows.Add(1)\n\t\td, err := h.fds.get(st.packs[pack].path)')
one('''man, err := s.readVerifiedManifestAs(obj.manifestUUID, obj.manifestSHA256, h, false, false)
	h.close()
	return man.CreatedAt, err''','''man, err := s.readVerifiedManifestAs(obj.manifestUUID, obj.manifestSHA256, h, false, false)
	if h==nil || !h.ma4292Page {
		h.close()
	}
	if h!=nil && cap(h.buf)+cap(h.out)>256<<10 {
		h.buf,h.out=nil,nil
	}
	return man.CreatedAt, err''')
a=s.index('func (srv *Server) handleListObjectsV2(')
z=s.index('// xmlAppendListKey',a)
old=s[a:z]
x='h := &packHandles{fds: &srv.store.fds}'
assert old.count(x)==1
old=old.replace(x,'''mode:=ma4292Mode.Load()
	h := &packHandles{fds: &srv.store.fds, ma4292Page:mode&1!=0, scratch:mode&2!=0}
	release:=func(){h.close();h.buf,h.out=nil,nil}
	defer release()''')
x='''		if merr != nil {
			writeS3Error'''
assert old.count(x)==1
old=old.replace(x,'''		if merr != nil {
			release()
			writeS3Error''')
x='''	writeXMLBody(w, http.StatusOK'''
assert old.count(x)==1
old=old.replace(x,'''	release()
	writeXMLBody(w, http.StatusOK''')
s=s[:a]+old+s[z:]
q.write_text(s)
