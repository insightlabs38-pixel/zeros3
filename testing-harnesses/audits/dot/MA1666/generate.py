from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func (s *Store) manifestCreatedAt');b=s.index('// HeadObject resolves',a)
q=s[a:b].replace('h.close()','if ma1666FD==0 {h.close()}')
assert q!=s[a:b]
s=s[:a]+'var ma1666FD int\n\n'+q+s[b:]
a=s.index('func (srv *Server) handleListObjectsV2');b=s.index('// xmlAppendListKey',a)
q=s[a:b]
o='''	h := &packHandles{fds: &srv.store.fds}
	for _, obj := range page.contents {
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)'''
n='''	h := &packHandles{fds: &srv.store.fds}
	if ma1666FD!=0{defer h.close()}
	for i, obj := range page.contents {
		if ma1666FD>0 && i>0 && i%ma1666FD==0{h.close()}
		createdAt, merr := srv.store.manifestCreatedAt(obj.entry, h)'''
assert q.count(o)==1
s=s[:a]+q.replace(o,n)+s[b:]
a=s.index('func (h *packHandles) open(');b=s.index('// readPackedH',a)
q=s[a:b];o='d, err := h.fds.get(st.packs[pack].path)'
assert q.count(o)==1
s=s[:a]+q.replace(o,'ma1666Borrows++\n\t\t'+o)+s[b:]
s=s.replace('var ma1666FD int','var ma1666FD int\nvar ma1666Borrows uint64')
p.write_text(s)
