import pathlib,hashlib
p=pathlib.Path(__file__).parent;base=pathlib.Path('/tmp/zs-base235/zeros3.go');s=base.read_text()
assert hashlib.sha256(base.read_bytes()).hexdigest()=='f590bad07f2f365197b3f6417bfb6ac20ada41cc40add27de6f8da1842484f69'
a=s.index("// decodable reports that the set's files alone hold enough columns to rebuild its pack.")
z=s.index('\n// protExposed',a)
s=s[:a]+'''// columnInventory is a structural estimate, not a proof of payload health. The
// common eligible shape needs no metadata read: count unique named ordinals.
// If too few named columns exist, the exact sealed geometry can establish known
// empty data columns. A duplicate from an interrupted move is never a new row.
// known is false when a partial shape cannot be evaluated without ambiguity;
// retention must not turn that uncertainty into permission to drop the set.
func (ps *protSet) columnInventory(p *protPlaces) (eligible, known bool) {
 var named uint32
 for _,f:=range ps.files {
  if f.first<0 || f.first>=ps.k+ps.m {continue}
  if p.all[f.place].local {
   if f.first==ps.k { for i:=ps.k;i<ps.k+ps.m;i++ {named|=1<<i} }
  } else {named|=1<<f.first}
 }
 if bits.OnesCount32(named)>=ps.k {return true,true}
 var geometry *protMeta
 var verified uint32
 uncertain:=false
 for _,f:=range ps.files {
  fd,e:=os.Open(filepath.Join(p.all[f.place].dir,f.name))
  if e!=nil {uncertain=true;continue}
  m,e:=readProtMeta(fd,f.size);fd.Close()
  if e!=nil || hex.EncodeToString(m.id[:])!=ps.id || !ps.is(m.g) || m.first!=f.first || m.all!=p.all[f.place].local ||
    (m.all && (m.first!=ps.k||m.count!=ps.m)) || (!m.all&&m.count!=1) {
   uncertain=true;continue
  }
  if geometry==nil {geometry=m} else if geometry.g!=m.g||!slices.Equal(geometry.cols,m.cols){uncertain=true;continue}
  for j:=m.first;j<m.first+m.count;j++ {verified|=1<<j}
 }
 if geometry==nil {return false,false}
 for j:=0;j<geometry.g.k;j++ {if geometry.g.colBytes(j)==0 {verified|=1<<j}}
 if bits.OnesCount32(verified)>=ps.k {return true,true}
 return false,!uncertain
}
func (ps *protSet) decodable(p *protPlaces) bool {ok,_:=ps.columnInventory(p);return ok}
// possible distinguishes an uncertain structural read from a known insufficient
// set. The absent/remote retention paths preserve uncertainty until proof.
func (ps *protSet) possible(p *protPlaces) bool {ok,known:=ps.columnInventory(p);return ok||!known}
''' +s[z:]
old='''// The remote holds the pack. Columns in domains stay a second source; parity alone serves nothing.
    if !ps.decodable(p) {'''
# use exact indentation independently
x='if !ps.decodable(p) {\n\t\t\t\t\tdrop = append(drop, ps)'
assert s.count(x)==1;s=s.replace(x,'if !ps.possible(p) {\n\t\t\t\t\tdrop = append(drop, ps)')
x='if !keep && ps.decodable(p) {'
assert s.count(x)==1;s=s.replace(x,'if !keep && ps.possible(p) {')
(p/'candidate.go.part').write_text(s)
