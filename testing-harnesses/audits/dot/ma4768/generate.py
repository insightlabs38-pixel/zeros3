from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def repl(t,a,b):
 if t.count(a)!=1: raise ValueError(a)
 return t.replace(a,b,1)
a=s.index('func (s *Store) casReadH(sum ')
z=s.index('\n// casReadSpan',a)
t=repl(s[a:z], 'casReadH(sum [32]byte, skip map[int32]bool, h *packHandles)', 'casReadLocatedMA4768(sum [32]byte, skip map[int32]bool, h *packHandles, st *packState, first []packLoc)')
t=repl(t,'st := s.packSnap()\n\tvar locs [4]packLoc','var locs [4]packLoc')
t=repl(t,'for _, loc := range st.appendLocs(locs[:0], sum) {','for _, loc := range first {')
t=repl(t,'retried = true','retried = true\n first=st.appendLocs(locs[:0],sum)')
a=s.index('func (s *Store) loadManifestBytesV(id ')
z=s.index('\n// readManifestSHA',a)
m=s[a:z]
m=repl(m,'\n\tvar recErr error','\n if manifestSingleLocatorMA4768 { return s.loadManifestLocatedMA4768(id,sha,h) };\n\tvar recErr error')
clone=repl(s[a:z],'loadManifestBytesV(id','loadManifestLocatedMA4768(id')
clone=repl(clone,'if _, ok := s.packLookup(sha); ok {\n\t\tdata, err := s.casReadH(sha, nil, h)','''st:=s.packSnap()
 var local [4]packLoc
 locs:=st.appendLocs(local[:0],sha)
 if len(locs)>0 {
    var data []byte
    var err error
    if st!=s.packSnap(){data,err=s.casReadH(sha,nil,h)}else{data,err=s.casReadLocatedMA4768(sha,nil,h,st,locs)}''')
Path(sys.argv[2]).write_text(s[:a]+m+s[z:]+t+clone+"\nvar manifestSingleLocatorMA4768 bool\n")
