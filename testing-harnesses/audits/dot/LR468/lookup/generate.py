from pathlib import Path
p=Path(__file__).resolve().parent
q=p.parent
s=(p/'src/zeros3.go').read_text()
def cut(a,b):
 i=s.index(a);return s[i:s.index(b,i)]
cas=cut('func (s *Store) casReadH(', '// casReadSpan returns')
a='func (s *Store) casReadH(sum [32]byte, skip map[int32]bool, h *packHandles)'
assert cas.count(a)==1
cas=cas.replace(a,'func (s *Store) ma1355CasReadKnown(sum [32]byte, skip map[int32]bool, h *packHandles, st *packState, known []packLoc)')
a='st := s.packSnap()\n\tvar locs [4]packLoc'
assert cas.count(a)==1
cas=cas.replace(a,'var locs [4]packLoc')
a='for _, loc := range st.appendLocs(locs[:0], sum) {'
assert cas.count(a)==1
cas=cas.replace(a,'''if retried {known=st.appendLocs(locs[:0],sum)}
       for _, loc := range known {''')
load=cut('func (s *Store) loadManifestBytesV(', '// readManifestSHA')
load=load.replace('loadManifestBytesV(', 'ma1355LoadManifest(',1)
load=load.replace('if _, ok := s.packLookup(sha); ok {','st:=s.packSnap()\n var locs [4]packLoc\n if known:=st.appendLocs(locs[:0],sha);len(known)!=0{',1)
load=load.replace('s.casReadH(sha, nil, h)','s.ma1355CasReadKnown(sha,nil,h,st,known)')
verify=cut('func (s *Store) readVerifiedManifestAs(', '// manifestCreatedAt')
verify=verify.replace('readVerifiedManifestAs(', 'ma1355VerifiedManifest(',1).replace('s.loadManifestBytesV(','s.ma1355LoadManifest(')
stamp=cut('func (s *Store) manifestCreatedAt(', '// HeadObject resolves')
stamp=stamp.replace('manifestCreatedAt(', 'ma1355ManifestCreatedAt(',1).replace('s.readVerifiedManifestAs(','s.ma1355VerifiedManifest(')
(p/'src/ma1355_list_trial_linux_test.go').write_text('package main\nimport("crypto/sha256";"encoding/json";"errors";"fmt";"io/fs";"os";"path/filepath";"time")\n'+cas+load+verify+stamp)
t=(q/'ma1353/src/ma1353_list_handles_linux_test.go').read_text()
a=t.index('func ma1353Time(');b=t.index('func TestMA1353',a)
t=t[:a]+t[b:]
t=t.replace('TestMA1353ListManifestHandles','TestMA1355ListOneLookup').replace('ma1353Time(s, obj.entry, h)','s.ma1355ManifestCreatedAt(obj.entry,h)').replace('MA1353 lane=','MA1355 lane=')
(p/'src/ma1355_list_handles_linux_test.go').write_text(t)
