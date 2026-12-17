from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def repl(t,a,b):
 if t.count(a)!=1: raise ValueError(a)
 return t.replace(a,b,1)
a=s.index('func (s *Store) casReadH(sum ')
z=s.index('\n// casReadSpan',a)
t=repl(s[a:z], 'casReadH(sum [32]byte, skip map[int32]bool, h *packHandles)', 'casReadLocatedMA4774(sum [32]byte, skip map[int32]bool, h *packHandles, st *packState, first []packLoc)')
t=repl(t,'st := s.packSnap()\n\tvar locs [4]packLoc','var locs [4]packLoc')
t=repl(t,'for _, loc := range st.appendLocs(locs[:0], sum) {','for _, loc := range first {')
t=repl(t,'retried = true','retried = true\n first=st.appendLocs(locs[:0],sum)')
a=s.index('func (s *Store) loadManifestBytesV(id ')
z=s.index('\n// readManifestSHA',a)
m=s[a:z]
m=repl(m,'\n\tvar recErr error','\n if h != nil && h.listManifestLocatorMA4774 { return s.loadManifestLocatedMA4774(id,sha,h) };\n\tvar recErr error')
clone=repl(s[a:z],'loadManifestBytesV(id','loadManifestLocatedMA4774(id')
clone=repl(clone,'if _, ok := s.packLookup(sha); ok {\n\t\tdata, err := s.casReadH(sha, nil, h)','''st:=s.packSnap()
 var local [4]packLoc
 locs:=st.appendLocs(local[:0],sha)
 if len(locs)>0 {
    var data []byte
    var err error
    if st!=s.packSnap(){data,err=s.casReadH(sha,nil,h)}else{data,err=s.casReadLocatedMA4774(sha,nil,h,st,locs)}''')
v=s[:a]+m+s[z:]+t+clone
v=repl(v,"scratch  bool\n\tbuf, out []byte","scratch  bool\n listManifestLocatorMA4774 bool\n\tbuf, out []byte")
a=v.index("func (srv *Server) handleListObjectsV2(")
z=v.index("\n// xmlAppendListKey",a)
listfunc=repl(v[a:z],"h := &packHandles{fds: &srv.store.fds}",'''h := &packHandles{fds: &srv.store.fds}
 if manifestSingleLocatorMA4774 && len(page.contents) >= 128 && slices.ContainsFunc(srv.store.packSnap().levels,func(ix *locIndex)bool{return ix.run!=nil}) {
    h.listManifestLocatorMA4774=true
    selectedListLocatorMA4774.Add(1)
 }''')
Path(sys.argv[2]).write_text(v[:a]+listfunc+v[z:]+"\nvar manifestSingleLocatorMA4774 bool\nvar selectedListLocatorMA4774 atomic.Int64\n")

